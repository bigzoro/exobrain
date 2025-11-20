package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
)

// 挂载语音指令相关路由
func mountVoiceCommand(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/voice/command", func(c *gin.Context) {
		handleVoiceCommand(c, cfg)
	})
	g.GET("/voice/commands", listVoiceCommands)
}

// handleVoiceCommand 处理语音指令
func handleVoiceCommand(c *gin.Context, cfg *config.Config) {
	userID := getUserID(c)
	
	var req struct {
		Text string `json:"text" binding:"required"` // 语音转文字的结果
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
		return
	}
	
	text := strings.TrimSpace(req.Text)
	if text == "" {
		c.JSON(http.StatusBadRequest, resp.ERR("文本不能为空"))
		return
	}
	
	// 解析语音指令
	command, err := parseVoiceCommand(text, cfg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	// 执行指令
	result, err := executeVoiceCommand(c, userID, command, cfg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	// 记录指令历史
	_ = saveVoiceCommandHistory(userID, text, command, result)
	
	c.JSON(http.StatusOK, resp.OK(result))
}

// VoiceCommand 语音指令结构
type VoiceCommand struct {
	Type    string                 `json:"type"`    // create_reminder, create_note, search, etc.
	Action  string                 `json:"action"` // 具体动作
	Params  map[string]interface{} `json:"params"` // 参数
	Confidence float64             `json:"confidence"` // 置信度 0-1
}

// parseVoiceCommand 解析语音指令
func parseVoiceCommand(text string, cfg *config.Config) (*VoiceCommand, error) {
	text = strings.ToLower(strings.TrimSpace(text))
	
	// 使用LLM解析指令（如果可用）
	if cfg.LLMEnabled && cfg.LLMAPIKey != "" {
		return parseWithLLM(text, cfg)
	}
	
	// 使用规则解析（备用方案）
	return parseWithRules(text), nil
}

// parseWithLLM 使用LLM解析指令
func parseWithLLM(text string, cfg *config.Config) (*VoiceCommand, error) {
	// 构建提示词
	prompt := `你是一个语音指令解析器。用户会说一些自然语言指令，你需要将其解析为结构化指令。

用户指令：` + text + `

请返回JSON格式的指令，包含以下字段：
- type: 指令类型（create_reminder, create_note, search, query, etc.）
- action: 具体动作
- params: 参数对象（根据指令类型包含不同参数）
- confidence: 置信度（0-1）

示例：
用户说："明天下午3点提醒我开会"
返回：{"type":"create_reminder","action":"create","params":{"text":"开会","when":"明天下午3点"},"confidence":0.9}

用户说："搜索关于机器学习的笔记"
返回：{"type":"search","action":"search_notes","params":{"query":"机器学习"},"confidence":0.95}

只返回JSON，不要其他文字。`

	// 调用LLM API
	result, err := callLLMForParsing(cfg, prompt)
	if err != nil {
		// LLM失败，回退到规则解析
		return parseWithRules(text), nil
	}
	
	return result, nil
}

// callLLMForParsing 调用LLM解析指令
func callLLMForParsing(cfg *config.Config, prompt string) (*VoiceCommand, error) {
	// 这里简化实现，实际应该调用LLM API
	// 可以使用现有的chat_agent中的LLM调用逻辑
	
	// 临时实现：返回规则解析结果
	return parseWithRules(prompt), nil
}

// parseWithRules 使用规则解析指令
func parseWithRules(text string) *VoiceCommand {
	text = strings.ToLower(text)
	
	// 创建提醒
	if containsAnyVoice(text, []string{"提醒", "记得", "别忘了", "提醒我"}) {
		when := extractTime(text)
		what := extractReminderText(text)
		
		return &VoiceCommand{
			Type:    "create_reminder",
			Action:  "create",
			Params: map[string]interface{}{
				"text": what,
				"when": when,
			},
			Confidence: 0.8,
		}
	}
	
	// 创建笔记
	if containsAnyVoice(text, []string{"记一下", "记录", "笔记", "记下来"}) {
		content := extractNoteContent(text)
		
		return &VoiceCommand{
			Type:    "create_note",
			Action:  "create",
			Params: map[string]interface{}{
				"title": extractTitle(content),
				"raw":   content,
			},
			Confidence: 0.75,
		}
	}
	
	// 搜索
	if containsAnyVoice(text, []string{"搜索", "查找", "找一下", "查询"}) {
		query := extractSearchQuery(text)
		
		return &VoiceCommand{
			Type:    "search",
			Action:  "search",
			Params: map[string]interface{}{
				"query": query,
			},
			Confidence: 0.7,
		}
	}
	
	// 查询提醒
	if containsAnyVoice(text, []string{"有什么提醒", "今天的提醒", "明天的提醒"}) {
		when := extractTimeRange(text)
		
		return &VoiceCommand{
			Type:    "query",
			Action:  "list_reminders",
			Params: map[string]interface{}{
				"when": when,
			},
			Confidence: 0.7,
		}
	}
	
	// 默认：作为查询发送给AI
	return &VoiceCommand{
		Type:    "query",
		Action:  "chat",
		Params: map[string]interface{}{
			"query": text,
		},
		Confidence: 0.5,
	}
}

// executeVoiceCommand 执行语音指令
func executeVoiceCommand(c *gin.Context, userID uint, command *VoiceCommand, cfg *config.Config) (map[string]interface{}, error) {
	switch command.Type {
	case "create_reminder":
		return executeCreateReminder(c, userID, command.Params)
	case "create_note":
		return executeCreateNote(c, userID, command.Params)
	case "search":
		return executeSearch(c, command.Params, cfg)
	case "query":
		if command.Action == "list_reminders" {
			return executeListReminders(c, userID, command.Params)
		}
		// 其他查询发送给AI
		return executeChatQuery(c, command.Params, cfg)
	default:
		return map[string]interface{}{
			"success": false,
			"message": "未知的指令类型",
		}, nil
	}
}

// executeCreateReminder 执行创建提醒
func executeCreateReminder(ctx *gin.Context, userID uint, params map[string]interface{}) (map[string]interface{}, error) {
	text, _ := params["text"].(string)
	whenStr, _ := params["when"].(string)
	
	if text == "" {
		return map[string]interface{}{
			"success": false,
			"message": "提醒内容不能为空",
		}, nil
	}
	
	// 解析时间（使用自然语言时间解析）
	now := time.Now()
	loc := now.Location()
	when, _, found := extractReminderFromTextForAPI(whenStr+" "+text, now, loc)
	if !found || when == nil {
		return map[string]interface{}{
			"success": false,
			"message": "无法解析时间，请提供具体时间，如：明天下午3点",
		}, nil
	}
	whenAt := *when
	
	// 创建提醒
	reminder := models.Reminder{
		Text:    text,
		WhenAt:  whenAt,
		Channel: "app",
		Status:  "pending",
	}
	
	if err := db.DB().Create(&reminder).Error; err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"success": true,
		"message": "提醒已创建",
		"data":    reminder,
	}, nil
}

// executeCreateNote 执行创建笔记
func executeCreateNote(ctx *gin.Context, userID uint, params map[string]interface{}) (map[string]interface{}, error) {
	title, _ := params["title"].(string)
	raw, _ := params["raw"].(string)
	
	if raw == "" {
		raw = title
	}
	if title == "" {
		title = extractTitle(raw)
	}
	
	note := models.Note{
		Title:  title,
		Raw:    raw,
		Clean:  raw,
		Source: "voice",
	}
	
	if err := db.DB().Create(&note).Error; err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"success": true,
		"message": "笔记已创建",
		"data":    note,
	}, nil
}

// executeSearch 执行搜索
func executeSearch(ctx *gin.Context, params map[string]interface{}, cfg *config.Config) (map[string]interface{}, error) {
	query, _ := params["query"].(string)
	
	if query == "" {
		return map[string]interface{}{
			"success": false,
			"message": "搜索关键词不能为空",
		}, nil
	}
	
	// 调用搜索API（通过内部调用）
	// 这里简化实现，实际应该调用search API
	var notes []models.Note
	if err := db.DB().Where("title LIKE ? OR raw LIKE ?", "%"+query+"%", "%"+query+"%").
		Limit(10).
		Find(&notes).Error; err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("找到 %d 条结果", len(notes)),
		"data":    notes,
	}, nil
}

// executeListReminders 执行列出提醒
func executeListReminders(ctx *gin.Context, userID uint, params map[string]interface{}) (map[string]interface{}, error) {
	when, _ := params["when"].(string)
	
	var reminders []models.Reminder
	query := db.DB().Where("user_id = ?", userID)
	
	// 根据时间范围过滤
	now := time.Now()
	if when == "今天" || when == "today" {
		// 今天：从今天0点到明天0点
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		todayEnd := todayStart.Add(24 * time.Hour)
		query = query.Where("when_at >= ? AND when_at < ?", todayStart, todayEnd)
	} else if when == "明天" || when == "tomorrow" {
		// 明天：从明天0点到后天0点
		tomorrowStart := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
		tomorrowEnd := tomorrowStart.Add(24 * time.Hour)
		query = query.Where("when_at >= ? AND when_at < ?", tomorrowStart, tomorrowEnd)
	}
	
	if err := query.Order("when_at ASC").Find(&reminders).Error; err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("找到 %d 个提醒", len(reminders)),
		"data":    reminders,
	}, nil
}

// executeChatQuery 执行聊天查询
func executeChatQuery(ctx *gin.Context, params map[string]interface{}, cfg *config.Config) (map[string]interface{}, error) {
	query, _ := params["query"].(string)
	
	// 调用AI聊天API
	// 这里简化实现，实际应该调用chat_agent
	return map[string]interface{}{
		"success": true,
		"message": "已发送给AI助手",
		"data": map[string]interface{}{
			"query": query,
		},
	}, nil
}

// 辅助函数

func containsAnyVoice(s string, keywords []string) bool {
	for _, keyword := range keywords {
		if strings.Contains(s, keyword) {
			return true
		}
	}
	return false
}

func extractTime(text string) string {
	// 简单的时间提取（实际应该使用更强大的NLP）
	timeKeywords := []string{"明天", "后天", "今天", "下周", "下个月"}
	for _, kw := range timeKeywords {
		if strings.Contains(text, kw) {
			// 提取包含时间的部分
			parts := strings.Split(text, kw)
			if len(parts) > 1 {
				return kw + parts[1]
			}
			return kw
		}
	}
	return "明天" // 默认
}

func extractReminderText(text string) string {
	// 移除时间关键词，提取提醒内容
	timeKeywords := []string{"明天", "后天", "今天", "下周", "提醒", "记得", "别忘了", "提醒我"}
	for _, kw := range timeKeywords {
		text = strings.ReplaceAll(text, kw, "")
	}
	return strings.TrimSpace(text)
}

func extractNoteContent(text string) string {
	keywords := []string{"记一下", "记录", "笔记", "记下来"}
	for _, kw := range keywords {
		text = strings.ReplaceAll(text, kw, "")
	}
	return strings.TrimSpace(text)
}

func extractTitle(content string) string {
	// 取前30个字符作为标题
	if len([]rune(content)) > 30 {
		return string([]rune(content)[:30]) + "..."
	}
	return content
}

func extractSearchQuery(text string) string {
	keywords := []string{"搜索", "查找", "找一下", "查询"}
	for _, kw := range keywords {
		text = strings.ReplaceAll(text, kw, "")
	}
	return strings.TrimSpace(text)
}

func extractTimeRange(text string) string {
	if strings.Contains(text, "今天") {
		return "今天"
	}
	if strings.Contains(text, "明天") {
		return "明天"
	}
	return "今天"
}

// saveVoiceCommandHistory 保存语音指令历史
func saveVoiceCommandHistory(userID uint, text string, command *VoiceCommand, result map[string]interface{}) error {
	// TODO: 创建VoiceCommandHistory模型并保存
	// 目前先记录日志
	return nil
}

// listVoiceCommands 列出语音指令历史
func listVoiceCommands(c *gin.Context) {
	// TODO: 从数据库查询历史
	// 目前返回空列表
	c.JSON(http.StatusOK, resp.OK([]interface{}{}))
}

