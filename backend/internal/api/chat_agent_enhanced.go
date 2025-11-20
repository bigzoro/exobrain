package api

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/service"

	openai "github.com/sashabaranov/go-openai"
)

// 增强的 Agent 工具函数

// getEnhancedTools 返回增强的工具列表
func getEnhancedTools() []openai.Tool {
	return []openai.Tool{
		// 原有工具
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "find_schedule",
				Description: "在给定时间范围内查询提醒安排",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"start":{"type":"string"},"end":{"type":"string"}},"required":["start","end"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "lookup_birthday",
				Description: "查询某人的生日",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "search_notes",
				Description: "全文检索笔记（支持语义搜索）",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"q":{"type":"string"},"limit":{"type":"integer"}},"required":["q"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "create_reminder",
				Description: "创建提醒（当用户表达明确的未来行动）",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"},"when":{"type":"string"}},"required":["text","when"]}`),
			},
		},
		// 新增工具
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "search_promises",
				Description: "搜索承诺（待办事项），支持按状态、人物、时间筛选",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"q":{"type":"string"},"status":{"type":"string","enum":["pending","done","cancelled"]},"person_id":{"type":"integer"}},"required":[]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "create_promise",
				Description: "创建承诺（待办事项），关联到特定人物",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"},"person_id":{"type":"integer"},"due_at":{"type":"string"}},"required":["text"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "search_people",
				Description: "搜索人物信息，包括联系人、生日、相关笔记等",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"q":{"type":"string"},"limit":{"type":"integer"}},"required":[]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "get_person_detail",
				Description: "获取人物详细信息，包括生日、联系人、相关笔记、承诺等",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"person_id":{"type":"integer"}},"required":["person_id"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "get_timeline",
				Description: "获取时间线视图，按时间顺序展示笔记、提醒、承诺等",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"start":{"type":"string"},"end":{"type":"string"},"limit":{"type":"integer"}},"required":[]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "get_knowledge_graph",
				Description: "获取知识图谱，查询实体之间的关系",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"entity_type":{"type":"string","enum":["person","note","reminder"]},"entity_id":{"type":"integer"},"depth":{"type":"integer"}},"required":["entity_type","entity_id"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "hybrid_search",
				Description: "混合搜索（BM25 + 向量 + 时间），返回最相关的知识条目",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"q":{"type":"string"},"limit":{"type":"integer"}},"required":["q"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "get_daily_summary",
				Description: "获取某天的知识摘要（日/周/月总结）",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"date":{"type":"string"},"period":{"type":"string","enum":["day","week","month"]}},"required":[]}`),
			},
		},
		// 新增：多模态理解工具
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "analyze_image",
				Description: "分析图片内容，提取文字、物体、场景等信息（使用视觉模型）",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"image_path":{"type":"string"},"image_url":{"type":"string"}},"required":["image_path"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "parse_document",
				Description: "解析文档（PDF、Word、Excel等），提取内容和结构",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"file_path":{"type":"string"},"file_type":{"type":"string","enum":["pdf","doc","docx","xls","xlsx"]}},"required":["file_path","file_type"]}`),
			},
		},
		// 执行工具（新增）
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "send_email",
				Description: "发送邮件。当用户明确要求发送邮件时使用。需要参数：to（收件人）、subject（主题）、body（正文，支持HTML）。",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"to":{"type":"string"},"subject":{"type":"string"},"body":{"type":"string"},"html_body":{"type":"string"}},"required":["to","subject"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "create_calendar_event",
				Description: "创建日历事件。当用户要求添加到日历时使用。需要参数：title（标题）、start（开始时间，ISO 8601格式）、end（结束时间，可选）、location（地点，可选）、description（描述，可选）。",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"start":{"type":"string"},"end":{"type":"string"},"location":{"type":"string"},"description":{"type":"string"}},"required":["title","start"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "send_notification",
				Description: "发送推送通知。当用户需要接收通知时使用。需要参数：title（标题）、body（内容）、priority（优先级：low/normal/high，可选）。",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"body":{"type":"string"},"priority":{"type":"string","enum":["low","normal","high"]}},"required":["title","body"]}`),
			},
		},
		{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "call_webhook",
				Description: "调用Webhook。当用户需要触发外部服务时使用。需要参数：url（Webhook地址）、payload（数据，可选）。",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"url":{"type":"string"},"payload":{"type":"object"}},"required":["url"]}`),
			},
		},
	}
}

// 工具实现

func toolSearchPromises(_ *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		Q        string `json:"q"`
		Status   string `json:"status"`
		PersonID *uint  `json:"person_id"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	query := db.DB().Model(&models.Promise{})
	if args.Q != "" {
		query = query.Where("text LIKE ?", "%"+args.Q+"%")
	}
	if args.Status != "" {
		query = query.Where("status = ?", args.Status)
	}
	if args.PersonID != nil {
		query = query.Where("person_id = ?", *args.PersonID)
	}

	var promises []models.Promise
	_ = query.Order("created_at DESC").Limit(20).Find(&promises).Error

	b, _ := json.Marshal(map[string]any{"items": promises})
	return b, nil
}

func toolCreatePromise(_ *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		Text    string    `json:"text"`
		PersonID *uint    `json:"person_id"`
		DueAt   *string   `json:"due_at"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	if strings.TrimSpace(args.Text) == "" {
		return []byte(`{"error":"text is required"}`), nil
	}

	var dueAt *time.Time
	if args.DueAt != nil {
		if t, err := time.Parse(time.RFC3339, *args.DueAt); err == nil {
			dueAt = &t
		}
	}

	promise := models.Promise{
		Text:    args.Text,
		DueAt:   dueAt,
		Status:  "pending",
	}
	if args.PersonID != nil {
		promise.PersonID = *args.PersonID
	}

	if err := db.DB().Create(&promise).Error; err != nil {
		return []byte(`{"error":"db failed"}`), nil
	}

	b, _ := json.Marshal(promise)
	return b, nil
}

func toolSearchPeople(_ *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		Q     string `json:"q"`
		Limit int    `json:"limit"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	if args.Limit <= 0 || args.Limit > 50 {
		args.Limit = 20
	}

	query := db.DB().Model(&models.Person{})
	if args.Q != "" {
		query = query.Where("name LIKE ?", "%"+args.Q+"%")
	}

	var people []models.Person
	_ = query.Order("id DESC").Limit(args.Limit).Find(&people).Error

	b, _ := json.Marshal(map[string]any{"items": people})
	return b, nil
}

func toolGetPersonDetail(_ *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		PersonID uint `json:"person_id"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	var person models.Person
	if err := db.DB().First(&person, args.PersonID).Error; err != nil {
		return []byte(`{"error":"person not found"}`), nil
	}

	// 获取相关信息（并行查询）
	type detail struct {
		Person    models.Person     `json:"person"`
		Birthday  *models.Birthday  `json:"birthday"`
		Contacts  []models.Contact  `json:"contacts"`
		Notes     []models.Note     `json:"notes"`
		Promises  []models.Promise  `json:"promises"`
		Reminders []models.Reminder `json:"reminders"`
	}

	d := detail{Person: person}

	// 并行查询
	done := make(chan bool, 5)
	go func() {
		var b models.Birthday
		_ = db.DB().Where("person_id = ?", person.ID).First(&b).Error
		if b.ID > 0 {
			d.Birthday = &b
		}
		done <- true
	}()
	go func() {
		_ = db.DB().Where("person_id = ?", person.ID).Find(&d.Contacts).Error
		done <- true
	}()
	go func() {
		_ = db.DB().Where("raw LIKE ?", "%"+person.Name+"%").Order("id DESC").Limit(10).Find(&d.Notes).Error
		done <- true
	}()
	go func() {
		_ = db.DB().Where("person_id = ?", person.ID).Order("created_at DESC").Limit(10).Find(&d.Promises).Error
		done <- true
	}()
	go func() {
		_ = db.DB().Where("text LIKE ?", "%"+person.Name+"%").Order("when_at DESC").Limit(10).Find(&d.Reminders).Error
		done <- true
	}()

	for i := 0; i < 5; i++ {
		<-done
	}

	b, _ := json.Marshal(d)
	return b, nil
}

func toolGetTimeline(_ *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		Start *string `json:"start"`
		End   *string `json:"end"`
		Limit int    `json:"limit"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	if args.Limit <= 0 || args.Limit > 100 {
		args.Limit = 50
	}

	now := time.Now()
	start := now.AddDate(0, -1, 0) // 默认最近一个月
	end := now

	if args.Start != nil {
		if t, err := time.Parse(time.RFC3339, *args.Start); err == nil {
			start = t
		}
	}
	if args.End != nil {
		if t, err := time.Parse(time.RFC3339, *args.End); err == nil {
			end = t
		}
	}

	type timelineItem struct {
		Type      string    `json:"type"`
		ID        uint      `json:"id"`
		Title     string    `json:"title"`
		Content   string    `json:"content"`
		CreatedAt time.Time `json:"created_at"`
	}

	var items []timelineItem

	// Notes
	var notes []models.Note
	_ = db.DB().Where("created_at BETWEEN ? AND ?", start, end).
		Order("created_at DESC").Limit(args.Limit).Find(&notes).Error
	for _, n := range notes {
		items = append(items, timelineItem{
			Type:      "note",
			ID:        n.ID,
			Title:     n.Title,
			Content:   n.Raw,
			CreatedAt: n.CreatedAt,
		})
	}

	// Reminders
	var reminders []models.Reminder
	_ = db.DB().Where("when_at BETWEEN ? AND ?", start, end).
		Order("when_at DESC").Limit(args.Limit).Find(&reminders).Error
	for _, r := range reminders {
		items = append(items, timelineItem{
			Type:      "reminder",
			ID:        r.ID,
			Title:     r.Text,
			Content:   r.Text,
			CreatedAt: r.WhenAt,
		})
	}

	// Promises
	var promises []models.Promise
	_ = db.DB().Where("created_at BETWEEN ? AND ?", start, end).
		Order("created_at DESC").Limit(args.Limit).Find(&promises).Error
	for _, p := range promises {
		items = append(items, timelineItem{
			Type:      "promise",
			ID:        p.ID,
			Title:     p.Text,
			Content:   p.Text,
			CreatedAt: p.CreatedAt,
		})
	}

	b, _ := json.Marshal(map[string]any{"items": items})
	return b, nil
}

func toolGetKnowledgeGraph(_ *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		EntityType string `json:"entity_type"`
		EntityID   uint   `json:"entity_id"`
		Depth      int    `json:"depth"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	if args.Depth <= 0 {
		args.Depth = 2
	}
	if args.Depth > 3 {
		args.Depth = 3
	}

	nodes, edges, err := service.EgoNetwork(args.EntityType, args.EntityID, args.Depth, 50)
	if err != nil {
		return []byte(`{"error":"graph query failed"}`), nil
	}

	b, _ := json.Marshal(map[string]any{
		"nodes": nodes,
		"edges": edges,
	})
	return b, nil
}

func toolHybridSearch(cfg *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		Q     string `json:"q"`
		Limit int    `json:"limit"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	if args.Limit <= 0 || args.Limit > 20 {
		args.Limit = 10
	}

	ctx := context.Background()
	results, err := service.HybridSearchKnowledge(ctx, service.HybridParams{
		Query:        args.Q,
		TopK:         args.Limit,
		Alpha:        0.5, // BM25 权重
		Beta:         0.4, // 向量权重
		Gamma:        0.1, // 时间权重
		HalfLifeDays: 30,
	})

	if err != nil {
		return []byte(`{"error":"search failed"}`), nil
	}

	b, _ := json.Marshal(map[string]any{"items": results})
	return b, nil
}

func toolGetDailySummary(_ *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		Date   *string `json:"date"`
		Period string  `json:"period"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	if args.Period == "" {
		args.Period = "day"
	}

	var day time.Time
	if args.Date != nil {
		if t, err := time.Parse("2006-01-02", *args.Date); err == nil {
			day = t
		} else {
			day = time.Now()
		}
	} else {
		day = time.Now()
	}

	var summary models.KnowledgeSummary
	var err error

	switch args.Period {
	case "day":
		summary, err = service.GenerateDailySummary(day)
	case "week":
		summary, err = service.GenerateWeeklySummary(day)
	case "month":
		summary, err = service.GenerateMonthlySummary(day)
	default:
		summary, err = service.GenerateDailySummary(day)
	}

	if err != nil {
		return []byte(`{"error":"summary generation failed"}`), nil
	}

	b, _ := json.Marshal(summary)
	return b, nil
}

// toolAnalyzeImage 分析图片内容（多模态理解）
func toolAnalyzeImage(cfg *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		ImagePath string `json:"image_path"`
		ImageURL  string `json:"image_url"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	if args.ImagePath == "" && args.ImageURL == "" {
		return []byte(`{"error":"image_path or image_url is required"}`), nil
	}

	// 优先使用image_path
	imagePath := args.ImagePath
	if imagePath == "" {
		// 如果只有URL，需要下载图片（简化处理，实际应该实现下载逻辑）
		return []byte(`{"error":"image_url download not implemented, please use image_path"}`), nil
	}

	// 检查文件是否存在
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		return []byte(`{"error":"image file not found"}`), nil
	}

	// 使用视觉模型分析图片
	ctx := context.Background()
	result, err := service.AnalyzeImageWithVision(ctx, cfg, imagePath)
	if err != nil {
		return []byte(fmt.Sprintf(`{"error":"%s"}`, err.Error())), nil
	}

	b, _ := json.Marshal(result)
	return b, nil
}

// toolParseDocument 解析文档
func toolParseDocument(cfg *config.Config, argsJSON string) ([]byte, error) {
	var args struct {
		FilePath string `json:"file_path"`
		FileType string `json:"file_type"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)

	if args.FilePath == "" {
		return []byte(`{"error":"file_path is required"}`), nil
	}

	if args.FileType == "" {
		// 尝试从文件扩展名推断
		ext := strings.ToLower(filepath.Ext(args.FilePath))
		switch ext {
		case ".pdf":
			args.FileType = "pdf"
		case ".doc", ".docx":
			args.FileType = "docx"
		case ".xls", ".xlsx":
			args.FileType = "xlsx"
		default:
			return []byte(`{"error":"unsupported file type, please specify file_type"}`), nil
		}
	}

	// 检查文件是否存在
	if _, err := os.Stat(args.FilePath); os.IsNotExist(err) {
		return []byte(`{"error":"file not found"}`), nil
	}

	// 解析文档
	ctx := context.Background()
	result, err := service.ParseDocument(ctx, cfg, args.FilePath, args.FileType)
	if err != nil {
		return []byte(fmt.Sprintf(`{"error":"%s"}`, err.Error())), nil
	}

	b, _ := json.Marshal(result)
	return b, nil
}

// getEnhancedSystemPrompt 生成增强的系统提示词
func getEnhancedSystemPrompt(threadID uint, cfg *config.Config) string {
	base := `你是"外脑秘书"，一个智能的个人助理。你的职责是：

**核心原则：**
1. 任何事实尽量通过工具获取；不要凭空捏造
2. 优先调用工具获取准确信息
3. 用简洁、清晰的中文回答
4. 必要时以清单、表格等形式呈现
5. 工具无结果要明确说明"未找到相关记录"
6. 主动提供相关建议和提醒

**可用工具：**
- find_schedule: 查询日程安排
- lookup_birthday: 查询生日
- search_notes: 搜索笔记（支持语义搜索）
- create_reminder: 创建提醒
- search_promises: 搜索承诺/待办
- create_promise: 创建承诺
- search_people: 搜索人物
- get_person_detail: 获取人物详情
- get_timeline: 获取时间线
- get_knowledge_graph: 获取知识图谱
- hybrid_search: 混合搜索（最相关）
- get_daily_summary: 获取知识摘要

**回答风格：**
- 简洁明了，避免冗长
- 使用列表、表格等结构化格式
- 提供可操作的建议
- 主动提醒重要事项`

	// 如果有对话历史，添加上下文提示
	if threadID > 0 {
		var recentMsgs []models.ChatMessage
		_ = db.DB().Where("thread_id = ?", threadID).
			Order("id DESC").Limit(5).Find(&recentMsgs).Error
		if len(recentMsgs) > 0 {
			base += "\n\n**对话上下文：**\n"
			for i := len(recentMsgs) - 1; i >= 0; i-- {
				msg := recentMsgs[i]
				if msg.Role == "user" {
					base += fmt.Sprintf("用户: %s\n", msg.Content)
				} else if msg.Role == "assistant" {
					base += fmt.Sprintf("助手: %s\n", msg.Content)
				}
			}
		}
	}

	return base
}

// buildEnhancedContext 构建增强的上下文（使用混合搜索）
func buildEnhancedContext(ctx context.Context, query string, threadID uint, cfg *config.Config) []openai.ChatCompletionMessage {
	msgs := []openai.ChatCompletionMessage{}

	// 系统提示词
	systemPrompt := getEnhancedSystemPrompt(threadID, cfg)
	msgs = append(msgs, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: systemPrompt,
	})

	// 使用混合搜索获取相关上下文
	if cfg.EmbedEnabled {
		results, err := service.HybridSearchKnowledge(ctx, service.HybridParams{
			Query:        query,
			TopK:         5,
			Alpha:        0.5,
			Beta:         0.4,
			Gamma:        0.1,
			HalfLifeDays: 30,
		})
		if err == nil && len(results) > 0 {
			var ctxs []string
			for _, r := range results {
				ctxs = append(ctxs, fmt.Sprintf("【%s】\n%s", r.Title, r.Snippet))
			}
			if len(ctxs) > 0 {
				ctxBlock := "以下是我过往资料片段，可作为回答参考，请勿逐字照搬，若无关请忽略：\n" +
					strings.Join(ctxs, "\n---\n")
				msgs = append(msgs, openai.ChatCompletionMessage{
					Role:    openai.ChatMessageRoleSystem,
					Content: ctxBlock,
				})
			}
		}
	} else {
		// 回退到原有的 BuildContext
		if ctxs, _ := service.BuildContext(query, 5); len(ctxs) > 0 {
			ctxBlock := "以下是我过往资料片段，可作为回答参考，请勿逐字照搬，若无关请忽略：\n" +
				strings.Join(ctxs, "\n---\n")
			msgs = append(msgs, openai.ChatCompletionMessage{
				Role:    openai.ChatMessageRoleSystem,
				Content: ctxBlock,
			})
		}
	}

	// 添加对话历史（最近 10 轮）
	if threadID > 0 {
		var history []models.ChatMessage
		_ = db.DB().Where("thread_id = ?", threadID).
			Order("id DESC").Limit(20).Find(&history).Error

		if len(history) > 0 {
			// 从旧到新排序
			for i := len(history) - 1; i >= 0; i-- {
				msg := history[i]
				role := openai.ChatMessageRoleUser
				if msg.Role == "assistant" {
					role = openai.ChatMessageRoleAssistant
				}
				msgs = append(msgs, openai.ChatCompletionMessage{
					Role:    role,
					Content: msg.Content,
				})
			}
		}
	}

	return msgs
}

