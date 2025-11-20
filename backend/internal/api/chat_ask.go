package api

import (
	"bytes"
	"encoding/json"
	"exobrain/backend/internal/service"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/util"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type chatAskReq struct {
	Query    string `json:"query" binding:"required"`
	UseLLM   bool   `json:"use_llm"`
	Provider string `json:"provider"` // openai / deepseek / openrouter / ""
	Model    string `json:"model"`    // 可选
	ThreadID uint   `json:"thread_id,omitempty"`
}
type chatAskResp struct {
	ThreadID uint              `json:"thread_id"`
	Answer   string            `json:"answer"`
	Items    []models.Reminder `json:"items,omitempty"`
}

type recorder struct {
	gin.ResponseWriter
	buf         bytes.Buffer
	captureOnly bool
}

func (r *recorder) Write(p []byte) (int, error) {
	r.buf.Write(p)
	if r.captureOnly {
		return len(p), nil
	}
	return r.ResponseWriter.Write(p)
}

// 识别“这是在查询日程/提醒”，而不是创建
func isScheduleQuery(s string) bool {
	s = strings.TrimSpace(s)
	// 常见问法：有什么安排/安排了吗/有提醒吗/查一下/看看/我明天要做什么
	re := regexp.MustCompile(`(有.*安排|安排了?吗|有.*提醒|查(一下|下|看|询)|看看|查询|我.*(要做什么|有什么计划))`)
	return re.MatchString(s)
}

// 识别删除提醒的意图
func askForDeleteReminder(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	// 常见表达：取消、删除、去掉、不要、不用、取消提醒、删除提醒等
	patterns := []string{
		`取消.*提醒`, `删除.*提醒`, `去掉.*提醒`, `不要.*提醒`, `不用.*提醒`,
		`取消.*安排`, `删除.*安排`, `去掉.*安排`, `不要.*安排`, `不用.*安排`,
		`帮我取消`, `帮我删除`, `帮我去掉`, `取消掉`, `删掉`,
		`不.*要.*了`, `不用.*了`, `算了`,
	}
	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, s); matched {
			return true
		}
	}
	return false
}

// 从文本中提取关键词用于匹配提醒内容
func extractKeywords(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	
	// 移除常见的时间词和动作词，提取核心对象
	keywords := []string{}
	
	// 提取人名（2-3个汉字）
	personPattern := regexp.MustCompile(`([\p{Han}]{2,3})`)
	persons := personPattern.FindAllString(text, -1)
	keywords = append(keywords, persons...)
	
	// 提取动作词
	actionPattern := regexp.MustCompile(`(打电话|发邮件|发消息|见面|约见|开会|会议|联系|拜访)`)
	actions := actionPattern.FindAllString(text, -1)
	keywords = append(keywords, actions...)
	
	// 如果提取的关键词太少，使用整个文本（去除时间词后）
	if len(keywords) == 0 {
		// 移除时间词
		cleaned := text
		timeWords := []string{`今天`, `明天`, `后天`, `大后天`, `\d{1,2}点`, `\d{1,2}时`, `上午`, `下午`, `晚上`}
		for _, tw := range timeWords {
			cleaned = regexp.MustCompile(tw).ReplaceAllString(cleaned, "")
		}
		cleaned = strings.TrimSpace(cleaned)
		if cleaned != "" && len([]rune(cleaned)) <= 20 {
			keywords = append(keywords, cleaned)
		}
	}
	
	return keywords
}

// 最近 N 条用户消息里是否出现了“创建提醒”的意图
func recentHasCreateIntent(threadID uint, n int) bool {
	var msgs []models.ChatMessage
	_ = db.DB().Where("thread_id=? AND role='user'", threadID).
		Order("id DESC").Limit(n).Find(&msgs).Error
	for _, m := range msgs {
		if askForReminderExplicitly(m.Content) {
			return true
		}
	}
	return false
}

func mountChatAsk(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/chat/ask", func(c *gin.Context) {
		var req chatAskReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}
		q := strings.TrimSpace(req.Query)
		if q == "" {
			c.JSON(400, resp.ERR("query is empty"))
			return
		}

		// 1) 先确保有线程（复用已存在 / 创建新对话）
		th, err := ensureThreadByIDOrCreate(q, req.ThreadID)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		threadID := th.ID

		// 2) 尝试做「一句话自动删除提醒」
		//    场景：用户说「帮我取消后天晚上 8 点给小李打电话」
		{
			loc := time.Local
			now := time.Now().In(loc)

			// 检查是否是删除提醒的意图
			if askForDeleteReminder(q) {
				// 解析时间和内容
				when, text, ok := extractReminderFromText(q, now, loc)
				if ok && when != nil {
					// 查找匹配的提醒
					var reminders []models.Reminder
					// 查询时间范围内的提醒（前后各1小时）
					// 数据库存储的是UTC时间，需要转换
					startTime := util.ToUTC(when.Add(-1 * time.Hour))
					endTime := util.ToUTC(when.Add(1 * time.Hour))
					
					err := db.DB().Where("when_at >= ? AND when_at <= ? AND status = ?", 
						startTime, endTime, "pending").
						Order("when_at ASC").
						Find(&reminders).Error
					
					if err != nil {
						logger.LogError("chat_ask_find_reminders_failed", err, map[string]interface{}{
							"thread_id": threadID,
							"when":      when.Format("2006-01-02 15:04"),
							"text":      text,
						})
					} else if len(reminders) == 0 {
						// 没有找到匹配的提醒
						answer := fmt.Sprintf("未找到 %s 的提醒安排。", when.Format("2006-01-02 15:04"))
						_ = persistQA(threadID, q, answer, map[string]any{})
						c.JSON(200, resp.OK(gin.H{
							"thread_id": threadID,
							"answer":    answer,
							"deleted":   false,
						}))
						return
					} else {
						// 如果有内容描述，尝试匹配内容
						var matchedReminder *models.Reminder
						if text != "" && strings.TrimSpace(text) != "" {
							// 提取关键词进行模糊匹配
							keywords := extractKeywords(text)
							for i := range reminders {
								reminderText := strings.ToLower(reminders[i].Text)
								matched := true
								for _, kw := range keywords {
									if !strings.Contains(reminderText, strings.ToLower(kw)) {
										matched = false
										break
									}
								}
								if matched {
									matchedReminder = &reminders[i]
									break
								}
							}
						}
						
						// 如果没有匹配到，使用时间最接近的
						if matchedReminder == nil {
							matchedReminder = &reminders[0]
						}
						
						// 删除提醒
						err := db.DB().Transaction(func(tx *gorm.DB) error {
							// 删除关联的知识图谱边
							_ = tx.Where("(from_type = ? AND from_id = ?) OR (to_type = ? AND to_id = ?)",
								"reminder", matchedReminder.ID, "reminder", matchedReminder.ID).Delete(&models.Edge{}).Error
							
							// 删除提醒
							return tx.Delete(matchedReminder).Error
						})
						
						if err != nil {
							logger.LogError("chat_ask_delete_reminder_failed", err, map[string]interface{}{
								"thread_id":  threadID,
								"reminder_id": matchedReminder.ID,
								"when":       when.Format("2006-01-02 15:04"),
								"text":       text,
							})
							c.JSON(500, resp.ERR("删除提醒失败: "+err.Error()))
							return
						}
						
						answer := fmt.Sprintf("已取消提醒：%s · %s", 
							matchedReminder.WhenAt.In(loc).Format("2006-01-02 15:04"), 
							matchedReminder.Text)
						_ = persistQA(threadID, q, answer, map[string]any{})
						c.JSON(200, resp.OK(gin.H{
							"thread_id": threadID,
							"answer":    answer,
							"deleted":   true,
						}))
						return
					}
				}
			}
		}

		// 3) 尝试做「一句话自动创建提醒」
		//    场景：用户说「明天晚上 8 点提醒我给小李打电话」
		{
			loc := time.Local
			now := time.Now().In(loc)

			// 是否存在“帮我记一下”之类的意图，
			// 或者历史对话里最近几句已经在聊“提醒/安排”
			createIntent := askForReminderExplicitly(q) || recentHasCreateIntent(threadID, 2)
			// 纯查日程的问句（例如“明天有什么安排”）不要误判成创建提醒
			if createIntent && !isScheduleQuery(q) {
				// 先直接从本句里解析时间 & 文本
				when, text, ok := extractReminderFromText(q, now, loc)

				// 若当前一句信息不足，再结合本线程最近几条用户消息作为上下文重试
				if (!ok || when == nil || strings.TrimSpace(text) == "") && threadID > 0 {
					ctx := findRecentUserContext(threadID, 6)
					if w2, t2, ok2 := extractReminderFromText(ctx, now, loc); ok2 {
						if when == nil {
							when = w2
						}
						if strings.TrimSpace(text) == "" {
							text = t2
						}
					}
				}

				// 解析出时间 → 落库 + 回答并结束本次请求
				if when != nil {
					if err := createReminderDB(*when, text, nil); err != nil {
						logger.LogError("chat_ask_create_reminder_failed", err, map[string]interface{}{
							"thread_id":  threadID,
							"when":       when.Format("2006-01-02 15:04"),
							"text":       text,
							"user_query": q,
						})
						c.JSON(500, resp.ERR("创建提醒失败: "+err.Error()))
						return
					}
					answer := "已为你创建提醒：" + when.Format("2006-01-02 15:04") + " · " + text
					if err := persistQA(threadID, q, answer, map[string]any{
						"refs": collectRefs(q),
					}); err != nil {
						logger.LogWarn("chat_ask_persist_qa_failed", map[string]interface{}{
							"thread_id": threadID,
							"error":     err.Error(),
						})
						// 不中断，继续返回成功响应
					}
					c.JSON(200, resp.OK(gin.H{
						"thread_id": threadID,
						"answer":    answer,
						"created":   true,
					}))
					return
				}
			}
		}

		// 4) 若勾选「使用 LLM」→ 交给 Agent（/chat/agent）处理
		if req.UseLLM {
			// 如果没启用 LLM，直接提示（也可以选择 fallback 到本地规则）
			if !cfg.LLMEnabled {
				c.JSON(400, resp.ERR("LLM is disabled. Set LLM_ENABLED=true and configure API keys."))
				return
			}

			// ★ 关键修正：把真正的 threadID 透传给 Agent
			//   而不是原始的 req.ThreadID（可能是 0），否则会导致 Agent 另开新线程
			body, _ := json.Marshal(map[string]any{
				"query":     q,
				"provider":  strings.TrimSpace(req.Provider),
				"model":     strings.TrimSpace(req.Model),
				"thread_id": threadID,
			})
			c.Request.Header.Set("Content-Type", "application/json")
			c.Request.Body = io.NopCloser(bytes.NewReader(body))

			// 直接复用后端内部的 Agent 处理逻辑
			handleAgent(c, cfg)
			return
		}

		// 5) 未使用 LLM → 走纯本地规则（生日 / 日程问答等）
		answer, items, err := localAnswer(q)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		// 统一生成引用（Notes / Reminders / People）
		refs := collectRefs(q)
		_ = persistQA(threadID, q, answer, map[string]any{"refs": refs})

		c.JSON(200, resp.OK(struct {
			ThreadID uint              `json:"thread_id"`
			Answer   string            `json:"answer"`
			Items    []models.Reminder `json:"items,omitempty"`
		}{
			ThreadID: threadID,
			Answer:   answer,
			Items:    items,
		}))
	})
}

// ===== 一些轻量级本地问答（示例） =====

func localAnswer(q string) (string, []models.Reminder, error) {
	low := strings.ToLower(q)
	qs := strings.ReplaceAll(q, "？", "?")
	qs = strings.ReplaceAll(qs, "，", ",")

	// 日程查询：使用 ParseTimeRangeCN 支持今天/明天/后天/大后天/本周/下周等
	// 检查是否包含日程查询关键词
	if containsAny(low, []string{"有什么安排", "安排", "有什么提醒", "提醒", "要做什么", "有什么计划", "schedule", "reminder"}) {
		now := time.Now()
		rng := util.ParseTimeRangeCN(q, now)
		
		// 查询指定时间范围内的提醒
		var items []models.Reminder
		err := db.DB().Where("when_at >= ? AND when_at < ?", rng.Start, rng.End).
			Order("when_at ASC").
			Limit(50).
			Find(&items).Error

		if err != nil {
			return "查询日程时发生错误", nil, err
		}

		if len(items) == 0 {
			return rng.Label + "暂无安排。", nil, nil
		}
		var sb strings.Builder
		sb.WriteString(rng.Label + "共有 " + fmt.Sprintf("%d", len(items)) + " 条安排：\n")
		max := 10
		if len(items) < max {
			max = len(items)
		}
		for i := 0; i < max; i++ {
			it := items[i]
			sb.WriteString(fmt.Sprintf("%d) %s —— %s\n", i+1, it.WhenAt.Local().Format("2006-01-02 15:04"), strings.TrimSpace(it.Text)))
		}
		if len(items) > max {
			sb.WriteString(fmt.Sprintf("……还有 %d 条，已省略。", len(items)-max))
		}
		return sb.String(), items, nil
	}

	// 生日问答（无需 LLM）
	if strings.Contains(qs, "生日") || strings.Contains(low, "birthday") {
		name := util.ExtractLikelyPerson(qs)
		if name == "" {
			return "需要提供姓名，比如：‘王小红的生日是哪天？’", nil, nil
		}
		p, b, err := service.GetLatestBirthdayForPerson(db.DB(), name)
		if err != nil {
			return "查询生日时发生错误", nil, err
		}
		if p == nil || b == nil {
			return fmt.Sprintf("未找到 %s 的生日记录。", name), nil, nil
		}
		// 生成描述：生日 + 距离下次还有几天
		nextAt, days := service.NextBirthday(b.Month, b.Day, time.Local)
		desc := util.FormatBirthday(b.Year, b.Month, b.Day)
		if days == 0 {
			return fmt.Sprintf("%s 的生日是 %s（就是今天！）", p.Name, desc), nil, nil
		}
		return fmt.Sprintf("%s 的生日是 %s（下次是 %s，距今 %d 天）", p.Name, desc, nextAt.Format("2006-01-02"), days), nil, nil
	}

	// 其他：如果包含“查笔记 ...”之类关键词（示例）
	if strings.Contains(low, "查笔记") || strings.Contains(low, "notes") {
		var notes []models.Note
		_ = db.DB().Order("created_at DESC").Limit(10).Find(&notes).Error
		if len(notes) == 0 {
			return "未搜索到相关笔记。", nil, nil
		}
		var sb strings.Builder
		sb.WriteString("找到以下笔记：\n")
		for i, n := range notes {
			if i >= 5 {
				break
			}
			sb.WriteString(fmt.Sprintf("- #%d %s\n", n.ID, n.Title))
		}
		sb.WriteString("你可以到“笔记”页查看详情。")
		return sb.String(), nil, nil
	}

	return "暂时没有找到相关内容。你可以尝试换个问法，或把更多资料保存到系统里。", nil, nil
}

func containsAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}
