package api

import (
	"bytes"
	"context"
	"encoding/json"
	"exobrain/backend/internal/action"
	"exobrain/backend/internal/service"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/vec"

	"github.com/gin-gonic/gin"
	openai "github.com/sashabaranov/go-openai"
	"gorm.io/datatypes"
)

type agentReq struct {
	Query    string `json:"query" binding:"required"`
	Provider string `json:"provider"` // openai / deepseek / openrouter / qwen / ""
	Model    string `json:"model"`    // 可选覆盖
	ThreadID uint   `json:"thread_id,omitempty"`
}

type agentResp struct {
	Answer    string         `json:"answer"`
	Citations []any          `json:"citations,omitempty"`
	Raw       map[string]any `json:"raw,omitempty"`
}

type writerRecorder struct {
	gin.ResponseWriter
	buf bytes.Buffer
}

func (w *writerRecorder) Write(p []byte) (int, error) {
	w.buf.Write(p)
	return w.ResponseWriter.Write(p)
}

func ensureThreadByIDOrCreate(titleHint string, threadID uint) (models.ChatThread, error) {
	if threadID > 0 {
		var th models.ChatThread
		if err := db.DB().First(&th, threadID).Error; err == nil {
			return th, nil
		}
	}
	t := strings.TrimSpace(titleHint)
	if t == "" {
		t = "新的聊天"
	}
	if len(t) > 24 {
		t = t[:24]
	}
	th := models.ChatThread{Title: t}
	return th, db.DB().Create(&th).Error
}

func persistQA(thID uint, userQ, assistantA string, items map[string]any) error {
	now := time.Now()

	um := models.ChatMessage{
		ThreadID: thID, Role: "user", Content: userQ,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := db.DB().Create(&um).Error; err != nil {
		return err
	}

	am := models.ChatMessage{
		ThreadID: thID, Role: "assistant", Content: assistantA,
		CreatedAt: now, UpdatedAt: now,
	}
	if items != nil && len(items) > 0 {
		am.Items = datatypes.JSONMap(items)
	}
	if err := db.DB().Create(&am).Error; err != nil {
		return err
	}

	_ = service.IngestChat(thID, userQ, assistantA)

	return db.DB().Model(&models.ChatThread{}).
		Where("id=?", thID).
		Update("updated_at", time.Now()).Error
}

func mountChatAgent(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/chat/agent", func(c *gin.Context) {
		if !cfg.LLMEnabled {
			c.JSON(400, resp.ERR("LLM is disabled. Set LLM_ENABLED=true and configure API keys."))
			return
		}
		handleAgent(c, cfg)
	})
	
	// 流式输出接口
	g.POST("/chat/agent/stream", func(c *gin.Context) {
		if !cfg.LLMEnabled {
			c.JSON(400, resp.ERR("LLM is disabled. Set LLM_ENABLED=true and configure API keys."))
			return
		}
		handleAgentStream(c, cfg)
	})
}

func handleAgent(c *gin.Context, cfg *config.Config) {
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

	ow := c.Writer
	rec := &writerRecorder{ResponseWriter: ow}
	c.Writer = rec

	th, _ := ensureThreadByIDOrCreate(q, areq.ThreadID)
	threadID := th.ID

	defer func() {
		c.Writer = ow // 还原
		var outer struct {
			Ok   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.buf.Bytes(), &outer); err != nil || !outer.Ok || threadID == 0 {
			return
		}

		var d struct {
			Answer string `json:"answer"`
		}
		if err := json.Unmarshal(outer.Data, &d); err != nil {
			return
		}

		ans := strings.TrimSpace(d.Answer)
		if ans == "" {
			return
		}

		// 4) 收集引用并持久化本轮 QA（注意：这里不再使用不存在的 choice/refs 变量）
		rfs := collectRefs(q) // 确保你已实现该函数；否则改为 nil 也能编译
		_ = persistQA(threadID, q, ans, map[string]any{"refs": rfs})
	}()

	// 解析 Provider / Model
	prof := config.ResolveLLMProfile(cfg, areq.Provider, areq.Model)
	if prof.APIKey == "" {
		c.JSON(400, resp.ERR("missing API key for selected provider"))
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
	
	// 添加当前用户消息
	msgs = append(msgs, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: q,
	})

	var toolTrace []map[string]any

	// 最多 3 轮工具调用
	for step := 0; step < 3; step++ {
		chatReq := openai.ChatCompletionRequest{
			Model:       prof.Model,
			Messages:    msgs,
			Tools:       tools,
			ToolChoice:  "auto",
			Temperature: 0.2,
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
		llmResp, err := cli.CreateChatCompletion(ctx, chatReq)
		cancel()
		if err != nil {
			c.JSON(500, resp.ERR(fmt.Sprintf("llm request failed: %v", err)))
			return
		}
		if len(llmResp.Choices) == 0 {
			c.JSON(500, resp.ERR("empty llm choices"))
			return
		}
		choice := llmResp.Choices[0]

		// 把带 tool_calls 的 assistant 消息放回 messages（Qwen/兼容端点要求）
		if len(choice.Message.ToolCalls) > 0 {
			msgs = append(msgs, openai.ChatCompletionMessage{
				Role:      openai.ChatMessageRoleAssistant,
				Content:   choice.Message.Content,
				ToolCalls: choice.Message.ToolCalls,
			})
		}

		// 无工具调用 → 直接回答
		if len(choice.Message.ToolCalls) == 0 {
			c.JSON(200, resp.OK(agentResp{
				Answer:    strings.TrimSpace(choice.Message.Content),
				Citations: nil,
				Raw:       map[string]any{"trace": toolTrace, "thread_id": th.ID},
			}))
			return
		}

		// 有工具调用：依次执行并把 tool 输出压回去
		for _, call := range choice.Message.ToolCalls {
			name := call.Function.Name
			var out []byte
			var err error

			switch name {
			case "find_schedule":
				out, _ = toolFindSchedule(cfg, call.Function.Arguments)
			case "lookup_birthday":
				out, _ = toolLookupBirthday(cfg, call.Function.Arguments)
			case "search_notes":
				out, _ = toolSearchNotes(cfg, call.Function.Arguments)
			case "create_reminder":
				out, _ = toolCreateReminder(cfg, call.Function.Arguments)
			// 新增工具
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

			toolTrace = append(toolTrace, map[string]any{
				"name": name,
				"args": call.Function.Arguments,
				"out":  string(out),
			})

			msgs = append(msgs, openai.ChatCompletionMessage{
				Role:       openai.ChatMessageRoleTool,
				Name:       name,
				ToolCallID: call.ID,
				Content:    string(out),
			})
		}
	}

	// 兜底
	c.JSON(200, resp.OK(agentResp{Answer: "抱歉，我没有找到相关内容。"}))
}

// —— 工具实现 —— //

func toolFindSchedule(_ *config.Config, argsJSON string) ([]byte, map[string]any) {
	var args struct {
		Start string `json:"start"`
		End   string `json:"end"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)
	loc := time.Local
	start, _ := time.ParseInLocation(time.RFC3339, args.Start, loc)
	end, _ := time.ParseInLocation(time.RFC3339, args.End, loc)

	var rs []models.Reminder
	_ = db.DB().Where("when_at BETWEEN ? AND ?", start, end).Order("when_at ASC").Find(&rs).Error
	b, _ := json.Marshal(map[string]any{"items": rs})
	return b, nil
}

// ---------- 生日查询：先查表；没有就从笔记抽取并回填 ----------
var ensureBirthdayOnce sync.Once

func ensureBirthdaySchema() {
	ensureBirthdayOnce.Do(func() {
		// 直接用 DDL 确保表存在（省去改全局迁移）
		ddl := `
CREATE TABLE IF NOT EXISTS people_birthdays (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(64) NOT NULL UNIQUE,
  year INT NULL,
  month INT NOT NULL,
  day INT NOT NULL,
  note_id BIGINT UNSIGNED NULL,
  source VARCHAR(32) NULL,
  created_at DATETIME NULL,
  updated_at DATETIME NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`
		_ = db.DB().Exec(ddl).Error
	})
}

func toolLookupBirthday(_ *config.Config, argsJSON string) ([]byte, map[string]any) {
	ensureBirthdaySchema()

	var args struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return []byte(`{"error":"need name"}`), nil
	}

	// 1) 直接查表
	var row struct {
		Name  string `json:"name"`
		Year  *int   `json:"year"`
		Month int    `json:"month"`
		Day   int    `json:"day"`
	}
	db.DB().Raw("SELECT name, year, month, day FROM people_birthdays WHERE name = ? LIMIT 1", name).Scan(&row)
	if row.Name != "" {
		b, _ := json.Marshal(row)
		return b, nil
	}

	// 2) 表里没有 → 从笔记抽取（包含“name + 生日”的上下文）
	if y, m, d, noteID, ok := findBirthdayFromNotes(name); ok {
		// 写回 people_birthdays（幂等）
		_ = upsertBirthday(name, y, m, d, noteID, "notes")
		out := map[string]any{"name": name, "year": yPtrOrNil(y), "month": m, "day": d}
		b, _ := json.Marshal(out)
		return b, nil
	}

	// 3) 仍没有
	return []byte(`{"not_found":true}`), nil
}

func yPtrOrNil(y int) *int {
	if y > 0 {
		return &y
	}
	return nil
}

func upsertBirthday(name string, year int, month int, day int, noteID uint, source string) error {
	sql := `
INSERT INTO people_birthdays (name, year, month, day, note_id, source, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())
ON DUPLICATE KEY UPDATE year=VALUES(year), month=VALUES(month), day=VALUES(day), note_id=VALUES(note_id), source=VALUES(source), updated_at=NOW();`
	return db.DB().Exec(sql, name, nullableYear(year), month, day, noteID, source).Error
}

func nullableYear(y int) any {
	if y <= 0 {
		return nil
	}
	return y
}

// 在笔记中查找“name 的 生日 … 日期”，支持多种格式：1998年5月20日 / 1998-05-20 / 5月20日 等
func findBirthdayFromNotes(name string) (year int, month int, day int, noteID uint, ok bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}

	var notes []models.Note
	// 优先过滤包含“生日”与姓名的笔记
	if err := db.DB().
		Where("(title LIKE ? OR raw LIKE ?) AND (title LIKE ? OR raw LIKE ?)",
			"%生日%", "%生日%", "%"+name+"%", "%"+name+"%").
		Order("id DESC").Limit(50).Find(&notes).Error; err != nil {
		return
	}
	// 若一个都没有，再放宽到只含姓名
	if len(notes) == 0 {
		_ = db.DB().Where("title LIKE ? OR raw LIKE ?", "%"+name+"%", "%"+name+"%").
			Order("id DESC").Limit(50).Find(&notes).Error
	}

	for _, n := range notes {
		src := n.Title + "\n" + n.Raw
		if y, m, d, ok1 := parseBirthdayNearName(src, name); ok1 {
			return y, m, d, n.ID, true
		}
	}
	return
}

// 解析逻辑：在“姓名”附近窗口抽取日期；兼容常见中文/数字格式
var (
	reYMDZh = regexp.MustCompile(`(?P<y>\d{4})\s*年\s*(?P<m>\d{1,2})\s*月\s*(?P<d>\d{1,2})\s*日`)
	reMDZh  = regexp.MustCompile(`(?P<m>\d{1,2})\s*月\s*(?P<d>\d{1,2})\s*日`)
	reYMD   = regexp.MustCompile(`(?P<y>\d{4})[-/.年 ](?P<m>\d{1,2})[-/.月 ](?P<d>\d{1,2})[日号]?`)
)

// 在姓名附近 ±40 字符窗口内寻找“生日”关键词并解析日期
func parseBirthdayNearName(s, name string) (year int, month int, day int, ok bool) {
	s = strings.ReplaceAll(s, "：", ":")
	idx := strings.Index(s, name)
	if idx < 0 {
		return
	}
	start := idx - 40
	if start < 0 {
		start = 0
	}
	end := idx + len(name) + 60
	if end > len(s) {
		end = len(s)
	}
	win := s[start:end]

	// 要求窗口里包含“生日”字样，避免误判
	if !strings.Contains(win, "生日") {
		// 也允许 “生(日)日:” 这类变体
		if !strings.Contains(win, "生 日") && !strings.Contains(win, "生:") {
			return
		}
	}

	// 尝试匹配三种格式
	if m := reYMDZh.FindStringSubmatch(win); m != nil {
		return mustAtoi(m[1]), mustAtoi(m[2]), mustAtoi(m[3]), true
	}
	if m := reYMD.FindStringSubmatch(win); m != nil {
		return mustAtoi(m[1]), mustAtoi(m[2]), mustAtoi(m[3]), true
	}
	if m := reMDZh.FindStringSubmatch(win); m != nil {
		return 0, mustAtoi(m[1]), mustAtoi(m[2]), true
	}
	return
}

func mustAtoi(s string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
}

func toolSearchNotes(cfg *config.Config, argsJSON string) ([]byte, map[string]any) {
	var args struct {
		Q     string `json:"q"`
		Limit int    `json:"limit"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)
	q := strings.TrimSpace(args.Q)
	if q == "" {
		return []byte(`{"items":[]}`), nil
	}

	limit := args.Limit
	if limit <= 0 || limit > 20 {
		limit = 8
	}

	// 优先使用 Qdrant 向量搜索
	var noteIDs []uint
	if vec.QdrantEnabled(cfg) && cfg.EmbedEnabled {
		embedder := vec.NewEmbedder(cfg)
		hits, err := vec.SearchWithFallback(context.Background(), cfg, q, limit*2, embedder)
		if err == nil && len(hits) > 0 {
			noteIDs = make([]uint, 0, len(hits))
			for _, hit := range hits {
				noteIDs = append(noteIDs, hit.ID)
			}
		}
	}

	// 如果 Qdrant 未启用或搜索失败，使用本地 TF-IDF
	if len(noteIDs) == 0 {
		_ = vec.EnsureIndex()
		noteIDs = vec.SearchTopK(q, limit*2)
	}

	var notes []models.Note
	if len(noteIDs) > 0 {
		db.DB().Where("id IN ?", noteIDs).Order("id DESC").Limit(limit).Find(&notes)
	} else {
		db.DB().Where("title LIKE ? OR raw LIKE ?", "%"+q+"%", "%"+q+"%").Order("id DESC").Limit(limit).Find(&notes)
	}
	b, _ := json.Marshal(map[string]any{"items": notes})
	return b, nil
}

func toolCreateReminder(_ *config.Config, argsJSON string) ([]byte, map[string]any) {
	var args struct {
		Text string `json:"text"`
		When string `json:"when"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &args)
	if strings.TrimSpace(args.Text) == "" || strings.TrimSpace(args.When) == "" {
		return []byte(`{"error":"need text/when"}`), nil
	}
	loc := time.Local
	when, err := time.ParseInLocation(time.RFC3339, args.When, loc)
	if err != nil {
		return []byte(`{"error":"bad time"}`), nil
	}

	r, err := service.CreateReminder(service.CreateReminderInput{
		When:    when,
		Text:    args.Text,
		Channel: "app", // Agent 主动帮你创建的提醒归为 app 渠道
		// Status: 留空默认 pending
	})
	if err != nil {
		return []byte(`{"error":"db failed"}`), nil
	}
	out, _ := json.Marshal(r)
	return out, nil
}

// 尝试从一句中文中解析出提醒时间与内容。
// 支持：今天/明天/后天/周一~周日/上午下午/HH(:mm)?/“点半/一刻/三刻”
func extractReminderFromText(text string, base time.Time, loc *time.Location) (when *time.Time, content string, found bool) {
	s := strings.TrimSpace(text)
	if s == "" {
		return nil, "", false
	}
	s = strings.ReplaceAll(s, "：", ":")
	s = strings.ReplaceAll(s, "，", ",")
	s = strings.ReplaceAll(s, "。", " ")
	low := strings.ToLower(s)

	// 相对天数
	days := 0
	switch {
	case strings.Contains(s, "大后天"):
		days = 3
	case strings.Contains(s, "后天"):
		days = 2
	case strings.Contains(s, "明天"):
		days = 1
	case strings.Contains(s, "今天"):
		days = 0
	}

	// 周几
	wdMap := map[rune]time.Weekday{
		'一': time.Monday, '二': time.Tuesday, '三': time.Wednesday, '四': time.Thursday,
		'五': time.Friday, '六': time.Saturday, '日': time.Sunday, '天': time.Sunday,
	}
	var targetWD *time.Weekday
	if m := regexp.MustCompile(`(?:周|星期)\s*([一二三四五六日天])`).FindStringSubmatch(s); len(m) == 2 {
		if wd, ok := wdMap[[]rune(m[1])[0]]; ok {
			targetWD = &wd
		}
	}

	// 时分
	ampm := 0 // 0=未知, +12=下午/晚上
	if strings.Contains(s, "下午") || strings.Contains(s, "晚上") || strings.Contains(low, "pm") {
		ampm = 12
	}
	hh, mm, hasHM := 9, 0, false
	if m := regexp.MustCompile(`(\d{1,2})[:：点时]?(\d{1,2})?`).FindStringSubmatch(s); len(m) >= 2 {
		if v, _ := strconv.Atoi(m[1]); v >= 0 && v <= 23 {
			hh = v
			hasHM = true
		}
		if len(m) >= 3 && m[2] != "" {
			if v, _ := strconv.Atoi(m[2]); v >= 0 && v <= 59 {
				mm = v
			}
		}
	}
	if strings.Contains(s, "半") && !strings.Contains(s, ":") {
		mm = 30
		hasHM = true
	} else if strings.Contains(s, "一刻") {
		mm = 15
		hasHM = true
	} else if strings.Contains(s, "三刻") {
		mm = 45
		hasHM = true
	}
	if ampm == 12 && !hasHM {
		hh, mm, hasHM = 15, 0, true // 仅出现“下午/晚上”时默认 15:00
	}

	base = base.In(loc)
	d := time.Date(base.Year(), base.Month(), base.Day(), 9, 0, 0, 0, loc)
	if targetWD != nil {
		diff := (int(*targetWD) - int(base.Weekday()) + 7) % 7
		d = d.AddDate(0, 0, diff)
	} else {
		d = d.AddDate(0, 0, days)
	}
	if hasHM {
		if ampm == 12 && hh < 12 {
			hh += 12
		}
		d = time.Date(d.Year(), d.Month(), d.Day(), hh, mm, 0, 0, loc)
	}
	// 内容抽取：智能提取核心动作和对象，移除创建意图和时间词汇
	content = s
	
	// 1. 优先提取常见的动作模式（更精确）
	actionPatterns := []string{
		`(给|和|与|找|约|见|拜访|联系|对接)[^，。]{0,30}(打电话|发邮件|发消息|见面|约见|联系|开会|会议)`,
		`(给|和|与)[^，。]{1,20}(打电话|发邮件|发消息|见面)`,
		`(提交|完成|检查|准备|参加|参加|参加)[^，。]{0,30}(工作|任务|项目|报告|材料|资料)`,
	}
	for _, pattern := range actionPatterns {
		if m := regexp.MustCompile(pattern).FindString(s); m != "" {
			content = m
			break
		}
	}
	
	// 2. 如果没有匹配到动作模式，尝试提取包含关键词的完整短语
	if content == s {
		if m := regexp.MustCompile(`(开会|会议|面试|出差|复盘|复查|体检|回家|提交|截止|答辩|演示|拜访|电话|视频|汇报|发邮件|发消息|见面|约见|联系|提醒)`).FindString(s); m != "" {
			// 使用 rune 切片来处理中文字符，避免字节切片导致的乱码
			runes := []rune(s)
			mRunes := []rune(m)
			
			// 找到关键词在 rune 切片中的位置
			mIdx := -1
			for i := 0; i <= len(runes)-len(mRunes); i++ {
				if string(runes[i:i+len(mRunes)]) == m {
					mIdx = i
					break
				}
			}
			
			if mIdx >= 0 {
				// 提取关键词前后各最多 25 个字符（rune）的完整短语
				start := mIdx - 25
				if start < 0 {
					start = 0
				}
				end := mIdx + len(mRunes) + 25
				if end > len(runes) {
					end = len(runes)
				}
				extracted := string(runes[start:end])
				content = extracted
			} else {
				content = m
			}
		}
	}
	
	// 3. 清理内容：移除创建意图的词汇（从开头移除）
	createIntentPatterns := []string{
		`^帮我记一下`, `^帮我记`, `^记一下`, `^提醒我`, `^帮我提醒`, 
		`^设个提醒`, `^设提醒`, `^创建提醒`, `^添加提醒`, `^安排一下`, `^安排`,
		`^帮我`, `^请帮我`, `^请`, `^记得`, `^要记得`,
	}
	for _, pattern := range createIntentPatterns {
		content = regexp.MustCompile(pattern).ReplaceAllString(content, "")
	}
	
	// 4. 清理时间相关的词汇（更精确的模式，避免误删）
	timePatterns := []string{
		`今天`, `明天`, `后天`, `大后天`, `昨天`, `前天`,
		`上午`, `下午`, `晚上`, `凌晨`, `清晨`, `早上`, `中午`, `傍晚`, `夜里`, `夜晚`,
		`周[一二三四五六日天]`, `星期[一二三四五六日天]`,
		`下周`, `本周`, `这周`, `上周`,
		`\d{1,2}[:：]\d{2}[点时]?`, `\d{1,2}点\d{1,2}分`, `\d{1,2}时\d{1,2}分`,
		`\d{1,2}点整`, `\d{1,2}时整`,
		`半[点时]`, `一刻`, `三刻`,
		`\d{4}年\d{1,2}月\d{1,2}日`, `\d{4}[-/]\d{1,2}[-/]\d{1,2}`,
	}
	// 先清理完整的时间表达式
	for _, pattern := range timePatterns {
		content = regexp.MustCompile(pattern).ReplaceAllString(content, "")
	}
	// 再清理单独的数字+点/时（但要避免删除"给小李打电话"中的"点"）
	// 只删除前面有时间词的"点"或"时"
	content = regexp.MustCompile(`(今天|明天|后天|大后天|昨天|前天|上午|下午|晚上|早上|中午|傍晚|夜里|凌晨|清晨|夜晚)\s*\d{1,2}[点时]`).ReplaceAllString(content, "")
	// Go的regexp不支持负向前瞻，需要手动处理：先标记要保留的，再删除其他的
	// 保护"打电话"、"发邮件"等中的"点"
	protectedPattern := regexp.MustCompile(`(\d{1,2}[点时])(电话|邮件|消息|见面|约见)`)
	placeholders := make(map[string]string)
	placeholderIdx := 0
	content = protectedPattern.ReplaceAllStringFunc(content, func(match string) string {
		placeholder := fmt.Sprintf("__PROTECTED_%d__", placeholderIdx)
		placeholders[placeholder] = match
		placeholderIdx++
		return placeholder
	})
	// 删除其他数字+点/时
	content = regexp.MustCompile(`\d{1,2}[点时]`).ReplaceAllString(content, "")
	// 恢复被保护的内容
	for placeholder, original := range placeholders {
		content = strings.ReplaceAll(content, placeholder, original)
	}
	
	// 5. 清理多余的标点、数字和空白
	content = regexp.MustCompile(`[时分秒\s：:，,。.、]+`).ReplaceAllString(content, " ")
	content = regexp.MustCompile(`\s+`).ReplaceAllString(content, " ")
	content = strings.TrimSpace(content)
	
	// 6. 如果清理后为空或太短，尝试提取动词后的内容
	if content == "" || len([]rune(content)) < 2 {
		// 尝试提取"给...打电话"、"和...开会"等模式
		if m := regexp.MustCompile(`(给|和|与|找|约|见|拜访|联系|对接)[^，。]*?(电话|开会|见面|约见|联系)`).FindString(s); m != "" {
			content = m
		} else if m := regexp.MustCompile(`(给|和|与)[^，。]{1,20}(打电话|发邮件|发消息|见面)`).FindString(s); m != "" {
			content = m
		} else {
			// 最后兜底：提取"给"或"和"之后的内容
			if idx := strings.Index(s, "给"); idx >= 0 && idx+1 < len([]rune(s)) {
				after := string([]rune(s)[idx:])
				// 移除时间词后取前30个字符
				for _, pattern := range timePatterns {
					after = regexp.MustCompile(pattern).ReplaceAllString(after, "")
				}
				after = strings.TrimSpace(after)
				if len([]rune(after)) > 30 {
					after = string([]rune(after)[:30])
				}
				if after != "" {
					content = after
				}
			}
		}
	}
	
	// 7. 限制长度
	if len([]rune(content)) > 50 {
		content = string([]rune(content)[:50])
	}
	content = strings.TrimSpace(content)
	// 没任何时间线索就认为没命中
	if days == 0 && targetWD == nil && !hasHM {
		return nil, "", false
	}
	return &d, content, true
}

// 最近几条“用户”消息，供跨句补全时间/内容
func findRecentUserContext(threadID uint, limit int) string {
	var msgs []models.ChatMessage
	_ = db.DB().Where("thread_id=? AND role='user'", threadID).
		Order("id DESC").Limit(limit).Find(&msgs).Error
	var b strings.Builder
	for i := len(msgs) - 1; i >= 0; i-- { // 从旧到新拼
		if t := strings.TrimSpace(msgs[i].Content); t != "" {
			b.WriteString(t)
			b.WriteString("。")
		}
	}
	return b.String()
}

// 是否明确表达了“创建提醒”的意图
func askForReminderExplicitly(s string) bool {
	return regexp.MustCompile(`(创建提醒|设个?提醒|帮我提醒|提醒我|记一下|安排一下|加到日程)`).MatchString(s)
}

// 收集与问题 q 相关的引用：notes / reminders / people
// ===== 统一检索：为回答附带 refs =====
func collectRefs(q string) []map[string]any {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	out := make([]map[string]any, 0, 12)

	// Notes
	_ = vec.EnsureIndex()
	ids := vec.SearchTopK(q, 5)
	var notes []models.Note
	if len(ids) > 0 {
		_ = db.DB().Where("id IN ?", ids).Order("id DESC").Find(&notes).Error
	} else {
		_ = db.DB().Where("title LIKE ? OR raw LIKE ?", "%"+q+"%", "%"+q+"%").
			Order("id DESC").Limit(5).Find(&notes).Error
	}
	for _, n := range notes {
		out = append(out, map[string]any{
			"kind": "note", "id": n.ID, "title": n.Title,
			"snippet":    firstSnippet(n.Clean, n.Raw, q, 160),
			"created_at": n.CreatedAt,
		})
	}

	// Reminders
	var rs []models.Reminder
	_ = db.DB().Where("text LIKE ?", "%"+q+"%").Order("when_at ASC").Limit(5).Find(&rs).Error
	for _, r := range rs {
		out = append(out, map[string]any{
			"kind": "reminder", "id": r.ID, "text": r.Text, "when_at": r.WhenAt,
		})
	}

	// People
	var ps []models.Person
	_ = db.DB().Where("name LIKE ?", "%"+q+"%").Order("id DESC").Limit(5).Find(&ps).Error
	for _, p := range ps {
		out = append(out, map[string]any{"kind": "person", "id": p.ID, "name": p.Name})
	}

	return out
}

func firstSnippet(clean, raw, q string, max int) string {
	src := strings.TrimSpace(clean)
	if src == "" {
		src = strings.TrimSpace(raw)
	}
	if src == "" {
		return ""
	}
	if len(src) <= max {
		return src
	}
	// 粗略命中窗口
	i := strings.Index(strings.ToLower(src), strings.ToLower(q))
	start := i - max/4
	if start < 0 {
		start = 0
	}
	end := start + max
	if end > len(src) {
		end = len(src)
	}
	s := src[start:end]
	if start > 0 {
		s = "…" + s
	}
	if end < len(src) {
		s = s + "…"
	}
	return s
}
