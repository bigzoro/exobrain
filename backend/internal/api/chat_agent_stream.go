package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"exobrain/backend/internal/action"
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
	openai "github.com/sashabaranov/go-openai"
)

// handleAgentStream 处理流式 Agent 请求
func handleAgentStream(c *gin.Context, cfg *config.Config) {
	var areq agentReq
	if err := c.ShouldBindJSON(&areq); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}
	q := strings.TrimSpace(areq.Query)
	if q == "" {
		c.JSON(400, resp.ERR("query is empty"))
		return
	}

	// 设置 SSE 响应头（优化实时通话支持）
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // 禁用 Nginx 缓冲
	c.Header("Access-Control-Allow-Origin", "*") // 允许跨域（开发环境）
	c.Header("Access-Control-Allow-Credentials", "true")

	// 创建线程
	th, _ := ensureThreadByIDOrCreate(q, areq.ThreadID)
	threadID := th.ID

	// 发送初始消息
	sendSSE(c, "start", map[string]any{
		"thread_id": threadID,
		"query":     q,
	})

	// 解析 Provider / Model
	prof := config.ResolveLLMProfile(cfg, areq.Provider, areq.Model)
	if prof.APIKey == "" {
		sendSSE(c, "error", map[string]any{"message": "missing API key for selected provider"})
		return
	}

	ocfg := openai.DefaultConfig(prof.APIKey)
	if prof.BaseURL != "" {
		ocfg.BaseURL = strings.TrimRight(prof.BaseURL, "/")
	}
	cli := openai.NewClientWithConfig(ocfg)

	// 使用增强的工具和上下文
	tools := getEnhancedTools()
	msgs := buildEnhancedContext(c.Request.Context(), q, threadID, cfg)
	msgs = append(msgs, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: q,
	})

	var toolTrace []map[string]any
	var finalAnswer strings.Builder

	// 最多 3 轮工具调用
	for step := 0; step < 3; step++ {
		chatReq := openai.ChatCompletionRequest{
			Model:       prof.Model,
			Messages:    msgs,
			Tools:       tools,
			ToolChoice:  "auto",
			Temperature: 0.2,
			Stream:      true, // 启用流式输出
		}

		// 为实时通话优化：使用更长的超时时间（180秒），并在整个流式读取过程中保持上下文有效
		ctx, cancel := context.WithTimeout(c.Request.Context(), 180*time.Second)
		defer cancel() // 确保在函数返回时清理资源

		stream, err := cli.CreateChatCompletionStream(ctx, chatReq)
		if err != nil {
			sendSSE(c, "error", map[string]any{"message": fmt.Sprintf("llm request failed: %v", err)})
			return
		}
		defer stream.Close()

		var assistantContent strings.Builder
		var toolCalls []openai.ToolCall
		var hasToolCalls bool

		// 读取流式响应（优化实时通话：更快的响应速度和错误处理）
		for {
			// 检查上下文是否已取消（客户端断开连接等）
			select {
			case <-ctx.Done():
				sendSSE(c, "error", map[string]any{"message": "request cancelled or timeout"})
				return
			default:
			}
			
			response, err := stream.Recv()
			if err == io.EOF {
				break
			}
			if err != nil {
				// 检查是否是上下文取消错误
				if ctx.Err() != nil {
					sendSSE(c, "error", map[string]any{"message": "request cancelled or timeout"})
				} else {
					sendSSE(c, "error", map[string]any{"message": fmt.Sprintf("stream error: %v", err)})
				}
				return
			}

			if len(response.Choices) == 0 {
				continue
			}

			choice := response.Choices[0]

			// 处理增量内容
			if choice.Delta.Content != "" {
				content := choice.Delta.Content
				assistantContent.WriteString(content)
				finalAnswer.WriteString(content)

				// 实时发送增量内容（使用 finalAnswer 显示完整内容）
				sendSSE(c, "content", map[string]any{
					"delta": content,
					"text":  finalAnswer.String(),
				})
			}

			// 处理工具调用
			if len(choice.Delta.ToolCalls) > 0 {
				hasToolCalls = true
				for _, deltaCall := range choice.Delta.ToolCalls {
					if deltaCall.ID != "" {
						// 查找或创建工具调用
						var found bool
						for i := range toolCalls {
							if toolCalls[i].ID == deltaCall.ID {
								if deltaCall.Function.Name != "" {
									toolCalls[i].Function.Name = deltaCall.Function.Name
								}
								if deltaCall.Function.Arguments != "" {
									toolCalls[i].Function.Arguments += deltaCall.Function.Arguments
								}
								found = true
								break
							}
						}
						if !found {
							toolCalls = append(toolCalls, openai.ToolCall{
								ID:   deltaCall.ID,
								Type: deltaCall.Type,
								Function: openai.FunctionCall{
									Name:      deltaCall.Function.Name,
									Arguments: deltaCall.Function.Arguments,
								},
							})
						}
					}
				}
			}
		}

		// 如果没有工具调用，直接返回答案
		if !hasToolCalls || len(toolCalls) == 0 {
			answer := strings.TrimSpace(finalAnswer.String())
			if answer == "" {
				answer = "抱歉，我没有找到相关内容。"
			}
			sendSSE(c, "done", map[string]any{
				"answer": answer,
				"trace":  toolTrace,
			})

			// 持久化 QA
			rfs := collectRefs(q)
			_ = persistQA(threadID, q, answer, map[string]any{"refs": rfs})
			return
		}

		// 将 assistant 消息添加到历史（包含工具调用）- 只添加一次
		assistantMsg := openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleAssistant,
			Content: assistantContent.String(),
		}
		if len(toolCalls) > 0 {
			assistantMsg.ToolCalls = toolCalls
		}
		msgs = append(msgs, assistantMsg)

		// 发送工具调用开始事件
		sendSSE(c, "tool_call", map[string]any{
			"tools": len(toolCalls),
		})

		// 执行工具调用
		for _, call := range toolCalls {
			name := call.Function.Name
			var out []byte
			var err error

			// 发送工具执行开始事件
			sendSSE(c, "tool_start", map[string]any{
				"name": name,
				"args": call.Function.Arguments,
			})

			switch name {
			case "find_schedule":
				out, _ = toolFindSchedule(cfg, call.Function.Arguments)
			case "lookup_birthday":
				out, _ = toolLookupBirthday(cfg, call.Function.Arguments)
			case "search_notes":
				out, _ = toolSearchNotes(cfg, call.Function.Arguments)
			case "create_reminder":
				out, _ = toolCreateReminder(cfg, call.Function.Arguments)
			case "search_promises":
				out, err = toolSearchPromises(cfg, call.Function.Arguments)
			case "create_promise":
				out, err = toolCreatePromise(cfg, call.Function.Arguments)
			case "search_people":
				out, err = toolSearchPeople(cfg, call.Function.Arguments)
			case "get_person_detail":
				out, err = toolGetPersonDetail(cfg, call.Function.Arguments)
			case "get_timeline":
				out, err = toolGetTimeline(cfg, call.Function.Arguments)
			case "get_knowledge_graph":
				out, err = toolGetKnowledgeGraph(cfg, call.Function.Arguments)
			case "hybrid_search":
				out, err = toolHybridSearch(cfg, call.Function.Arguments)
			case "get_daily_summary":
				out, err = toolGetDailySummary(cfg, call.Function.Arguments)
			case "analyze_image":
				out, err = toolAnalyzeImage(cfg, call.Function.Arguments)
			case "parse_document":
				out, err = toolParseDocument(cfg, call.Function.Arguments)
			// 执行工具（新增）
			case "send_email", "create_calendar_event", "send_notification", "call_webhook":
				// 使用action包执行工具
				var params map[string]interface{}
				if err := json.Unmarshal([]byte(call.Function.Arguments), &params); err == nil {
					tool, toolErr := action.Get(name)
					if toolErr == nil {
						result, execErr := tool.Execute(c.Request.Context(), params)
						if execErr == nil && result.Success {
							out, _ = json.Marshal(result.Data)
						} else {
							errorMsg := result.Error
							if execErr != nil {
								errorMsg = execErr.Error()
							}
							out = []byte(fmt.Sprintf(`{"error":"%s"}`, errorMsg))
						}
					} else {
						out = []byte(fmt.Sprintf(`{"error":"工具 %s 未找到"}`, name))
					}
				} else {
					out = []byte(fmt.Sprintf(`{"error":"解析参数失败: %v"}`, err))
				}
			default:
				out = []byte(`{"error":"unknown tool"}`)
			}

			if err != nil {
				out = []byte(fmt.Sprintf(`{"error":"%s"}`, err.Error()))
			}

			// 发送工具执行完成事件
			sendSSE(c, "tool_end", map[string]any{
				"name": name,
				"result": string(out),
			})

			toolTrace = append(toolTrace, map[string]any{
				"name": name,
				"args": call.Function.Arguments,
				"out":  string(out),
			})

			// 将工具结果添加到消息历史
			msgs = append(msgs, openai.ChatCompletionMessage{
				Role:       openai.ChatMessageRoleTool,
				Name:       name,
				ToolCallID: call.ID,
				Content:    string(out),
			})
		}

		// 工具调用完成后，需要继续流式获取最终答案
		// 重置状态，准备下一轮循环
		assistantContent.Reset()
		toolCalls = nil
		hasToolCalls = false
		// 注意：finalAnswer 不重置，保留之前的回答内容
	}

	// 兜底：如果所有工具调用都完成但没有最终答案
	answer := strings.TrimSpace(finalAnswer.String())
	if answer == "" {
		answer = "抱歉，我没有找到相关内容。"
	}

	sendSSE(c, "done", map[string]any{
		"answer": answer,
		"trace":  toolTrace,
	})

	// 持久化 QA
	rfs := collectRefs(q)
	_ = persistQA(threadID, q, answer, map[string]any{"refs": rfs})
}

// sendSSE 发送 SSE 事件（优化实时通话：确保立即发送，不缓冲）
func sendSSE(c *gin.Context, event string, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return
	}

	// SSE 格式：event: <event>\ndata: <json>\n\n
	message := fmt.Sprintf("event: %s\ndata: %s\n\n", event, string(jsonData))
	
	// 使用 WriteString 和 Flush 确保立即发送（实时通话需要低延迟）
	if _, err := c.Writer.WriteString(message); err != nil {
		// 如果写入失败（如客户端断开连接），静默返回
		return
	}
	
	// 立即刷新，确保数据立即发送到客户端（实时通话的关键）
	if flusher, ok := c.Writer.(http.Flusher); ok {
		flusher.Flush()
	} else {
		c.Writer.Flush()
	}
}

// sendSSERaw 发送原始 SSE 数据（用于流式内容）
func sendSSERaw(c *gin.Context, data string) {
	message := fmt.Sprintf("data: %s\n\n", data)
	c.Writer.WriteString(message)
	c.Writer.Flush()
}

