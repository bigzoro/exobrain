package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// =====================
//  多模态理解增强
// =====================

// MultimodalAnalysisResult 多模态分析结果
type MultimodalAnalysisResult struct {
	Type        string                 `json:"type"`        // image/document/audio
	Content     string                 `json:"content"`      // 提取的文本内容
	Summary     string                 `json:"summary"`      // 摘要
	Entities    map[string][]string    `json:"entities"`    // 实体（人物、日期、地点等）
	Keywords    []string               `json:"keywords"`    // 关键词
	Insights    []string               `json:"insights"`   // 洞察
	Metadata    map[string]interface{} `json:"metadata"`    // 元数据
	Suggestions []string               `json:"suggestions"` // 建议操作
}

// AnalyzeMultimodal 多模态内容分析（图片、文档、音频）
func AnalyzeMultimodal(ctx context.Context, cfg *config.Config, content string, contentType string) (*MultimodalAnalysisResult, error) {
	if content == "" {
		return nil, errors.New("empty content")
	}

	result := &MultimodalAnalysisResult{
		Type:     contentType,
		Content:  content,
		Entities: make(map[string][]string),
		Metadata: make(map[string]interface{}),
	}

	// 使用LLM进行深度分析
	if cfg.LLMEnabled {
		analysis, err := analyzeWithLLM(ctx, cfg, content, contentType)
		if err == nil && analysis != nil {
			result.Summary = analysis.Summary
			result.Entities = analysis.Entities
			result.Keywords = analysis.Keywords
			result.Insights = analysis.Insights
			result.Suggestions = analysis.Suggestions
		}
	}

	// 保底策略：使用规则提取
	if result.Summary == "" {
		result.Summary = extractSummary(content)
	}
	if len(result.Entities) == 0 {
		result.Entities = extractEntitiesEnhanced(content)
	}
	if len(result.Keywords) == 0 {
		result.Keywords = extractKeywordsEnhanced(content, 10)
	}

	// 生成建议
	result.Suggestions = generateSuggestions(result, contentType)

	return result, nil
}

// analyzeWithLLM 使用LLM进行深度分析
func analyzeWithLLM(ctx context.Context, cfg *config.Config, content string, contentType string) (*MultimodalAnalysisResult, error) {
	// 这里应该调用LLM API，简化实现
	// 实际应该使用OpenAI Vision API或其他多模态模型
	return nil, errors.New("LLM analysis not fully implemented")
}

// =====================
//  主动建议和预测
// =====================

// ProactiveSuggestion 主动建议
type ProactiveSuggestion struct {
	ID          uint                   `json:"id"`
	Type        string                 `json:"type"`        // reminder/birthday/promise/habit/insight
	Title       string                 `json:"title"`
	Content     string                 `json:"content"`
	Priority    int                    `json:"priority"`    // 1-10
	Action      string                 `json:"action"`     // create_reminder/view_note/contact_person
	ActionData  map[string]interface{} `json:"action_data"`
	Context     map[string]interface{} `json:"context"`
	CreatedAt   time.Time              `json:"created_at"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"`
}

// GenerateProactiveSuggestions 生成主动建议
func GenerateProactiveSuggestions(cfg *config.Config, userContext map[string]interface{}) ([]ProactiveSuggestion, error) {
	var suggestions []ProactiveSuggestion
	now := time.Now()

	// 1. 基于时间的建议（早上、晚上）
	timeSuggestions := generateTimeBasedSuggestionsEnhanced(now, userContext)
	suggestions = append(suggestions, timeSuggestions...)

	// 2. 基于上下文的建议（位置、活动）
	contextSuggestions := generateContextBasedSuggestions(now, userContext)
	suggestions = append(suggestions, contextSuggestions...)

	// 3. 基于习惯的建议
	habitSuggestions := generateHabitBasedSuggestions(now)
	suggestions = append(suggestions, habitSuggestions...)

	// 4. 基于数据的洞察
	insightSuggestions := generateInsightSuggestions(now)
	suggestions = append(suggestions, insightSuggestions...)

	// 5. 预测性建议
	predictionSuggestions := generatePredictionSuggestionsEnhanced(now)
	suggestions = append(suggestions, predictionSuggestions...)

	// 按优先级排序
	sortSuggestionsByPriority(suggestions)

	return suggestions, nil
}

// generateTimeBasedSuggestionsEnhanced 基于时间的建议（增强版）
func generateTimeBasedSuggestionsEnhanced(now time.Time, context map[string]interface{}) []ProactiveSuggestion {
	var suggestions []ProactiveSuggestion
	hour := now.Hour()

	// 早上建议（6-10点）
	if hour >= 6 && hour < 10 {
		// 检查今日提醒
		var todayReminders []models.Reminder
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		todayEnd := todayStart.Add(24 * time.Hour)
		db.DB().Where("when_at >= ? AND when_at < ? AND status = ?", todayStart, todayEnd, "pending").
			Order("when_at ASC").Limit(5).Find(&todayReminders)

		if len(todayReminders) > 0 {
			suggestions = append(suggestions, ProactiveSuggestion{
				Type:     "reminder",
				Title:    "今日待办",
				Content:  fmt.Sprintf("今天有 %d 个待办事项", len(todayReminders)),
				Priority: 8,
				Action:   "view_reminders",
				Context: map[string]interface{}{
					"count": len(todayReminders),
				},
				CreatedAt: now,
			})
		}

		// 建议今日重点
		suggestions = append(suggestions, ProactiveSuggestion{
			Type:     "insight",
			Title:    "今日建议",
			Content:  "建议先处理重要且紧急的事项",
			Priority: 6,
			Action:   "view_today",
			CreatedAt: now,
		})
	}

	// 晚上建议（18-22点）
	if hour >= 18 && hour < 22 {
		// 检查明日提醒
		tomorrow := now.Add(24 * time.Hour)
		tomorrowStart := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, tomorrow.Location())
		tomorrowEnd := tomorrowStart.Add(24 * time.Hour)
		var tomorrowReminders []models.Reminder
		db.DB().Where("when_at >= ? AND when_at < ? AND status = ?", tomorrowStart, tomorrowEnd, "pending").
			Order("when_at ASC").Limit(5).Find(&tomorrowReminders)

		if len(tomorrowReminders) > 0 {
			suggestions = append(suggestions, ProactiveSuggestion{
				Type:     "reminder",
				Title:    "明日准备",
				Content:  fmt.Sprintf("明天有 %d 个待办事项，建议提前准备", len(tomorrowReminders)),
				Priority: 7,
				Action:   "view_reminders",
				Context: map[string]interface{}{
					"date":  tomorrowStart.Format("2006-01-02"),
					"count": len(tomorrowReminders),
				},
				CreatedAt: now,
			})
		}

		// 建议回顾今日
		suggestions = append(suggestions, ProactiveSuggestion{
			Type:     "insight",
			Title:    "今日回顾",
			Content:  "建议回顾今天完成的事项和笔记",
			Priority: 5,
			Action:   "view_today_summary",
			CreatedAt: now,
		})
	}

	return suggestions
}

// generateContextBasedSuggestions 基于上下文的建议
func generateContextBasedSuggestions(now time.Time, context map[string]interface{}) []ProactiveSuggestion {
	var suggestions []ProactiveSuggestion

	// 基于位置的建议
	if location, ok := context["location"].(string); ok && location != "" {
		// 可以检查是否有该位置相关的提醒或笔记
		suggestions = append(suggestions, ProactiveSuggestion{
			Type:     "insight",
			Title:    "位置相关",
			Content:  fmt.Sprintf("检测到你在 %s，是否有相关待办事项？", location),
			Priority: 6,
			Action:   "search_location",
			Context: map[string]interface{}{
				"location": location,
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// generateHabitBasedSuggestions 基于习惯的建议
func generateHabitBasedSuggestions(now time.Time) []ProactiveSuggestion {
	var suggestions []ProactiveSuggestion

	// 分析用户习惯模式
	// 这里简化实现，实际应该分析历史数据
	weekday := now.Weekday()
	if weekday == time.Monday {
		suggestions = append(suggestions, ProactiveSuggestion{
			Type:     "insight",
			Title:    "新的一周",
			Content:  "新的一周开始了，建议规划本周重点事项",
			Priority: 7,
			Action:   "view_week_plan",
			CreatedAt: now,
		})
	}

	return suggestions
}

// generateInsightSuggestions 基于数据的洞察
func generateInsightSuggestions(now time.Time) []ProactiveSuggestion {
	var suggestions []ProactiveSuggestion

	// 检查长期未联系的联系人
	var people []models.Person
	thirtyDaysAgo := now.AddDate(0, 0, -30)
	db.DB().Where("updated_at < ?", thirtyDaysAgo).
		Order("updated_at ASC").Limit(5).Find(&people)

	if len(people) > 0 {
		suggestions = append(suggestions, ProactiveSuggestion{
			Type:     "insight",
			Title:    "长期未联系",
			Content:  fmt.Sprintf("有 %d 个联系人超过30天未联系，建议保持联系", len(people)),
			Priority: 5,
			Action:   "view_people",
			Context: map[string]interface{}{
				"people_count": len(people),
			},
			CreatedAt: now,
		})
	}

	// 检查即将到期的承诺
	var promises []models.Promise
	threeDaysLater := now.AddDate(0, 0, 3)
	db.DB().Where("due_at <= ? AND due_at > ? AND status = ?", threeDaysLater, now, "pending").
		Order("due_at ASC").Limit(5).Find(&promises)

	if len(promises) > 0 {
		suggestions = append(suggestions, ProactiveSuggestion{
			Type:     "promise",
			Title:    "即将到期",
			Content:  fmt.Sprintf("有 %d 个承诺即将在3天内到期", len(promises)),
			Priority: 9,
			Action:   "view_promises",
			Context: map[string]interface{}{
				"count": len(promises),
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// generatePredictionSuggestionsEnhanced 预测性建议（增强版）
func generatePredictionSuggestionsEnhanced(now time.Time) []ProactiveSuggestion {
	var suggestions []ProactiveSuggestion

	// 基于历史模式预测
	// 例如：如果每周一都有会议，建议提前准备
	// 这里简化实现

	return suggestions
}

// sortSuggestionsByPriority 按优先级排序
func sortSuggestionsByPriority(suggestions []ProactiveSuggestion) {
	// 简单冒泡排序
	for i := 0; i < len(suggestions); i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if suggestions[j].Priority > suggestions[i].Priority {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}
}

// =====================
//  智能摘要增强
// =====================

// EnhancedSummary 增强的摘要
type EnhancedSummary struct {
	Title       string                 `json:"title"`
	Summary     string                 `json:"summary"`
	KeyPoints   []string               `json:"key_points"`
	Keywords    []string               `json:"keywords"`
	Entities    map[string][]string    `json:"entities"`
	Insights    []string               `json:"insights"`
	ActionItems []string               `json:"action_items"`
	Sentiment   string                 `json:"sentiment"` // positive/neutral/negative
	Metadata    map[string]interface{} `json:"metadata"`
}

// GenerateEnhancedSummary 生成增强的摘要
func GenerateEnhancedSummary(ctx context.Context, cfg *config.Config, content string, summaryType string) (*EnhancedSummary, error) {
	if content == "" {
		return nil, errors.New("empty content")
	}

	summary := &EnhancedSummary{
		Entities: make(map[string][]string),
		Metadata: make(map[string]interface{}),
	}

	// 基础摘要
	baseSummary, err := SummarizeText(ctx, cfg, content)
	if err == nil && baseSummary != nil {
		summary.Title = baseSummary.Title
		summary.Summary = baseSummary.Summary
		summary.Keywords = baseSummary.Keywords
		summary.Entities = baseSummary.Entities
	}

	// 提取关键点
	summary.KeyPoints = extractKeyPoints(content)

	// 提取行动项
	summary.ActionItems = extractActionItems(content)

	// 情感分析（简化）
	summary.Sentiment = analyzeSentiment(content)

	// 生成洞察
	summary.Insights = generateInsights(content, summaryType)

	return summary, nil
}

// =====================
//  上下文理解增强
// =====================

// ContextUnderstanding 上下文理解
type ContextUnderstanding struct {
	Intent       string                 `json:"intent"`       // 用户意图
	Entities     map[string][]string   `json:"entities"`     // 实体
	Relations    []string               `json:"relations"`    // 关系
	Suggestions  []string               `json:"suggestions"`  // 建议
	Confidence   float64                `json:"confidence"`   // 置信度
	ContextData  map[string]interface{} `json:"context_data"` // 上下文数据
}

// UnderstandContext 理解上下文
func UnderstandContext(ctx context.Context, cfg *config.Config, query string, conversationHistory []string) (*ContextUnderstanding, error) {
	understanding := &ContextUnderstanding{
		Entities:    make(map[string][]string),
		ContextData: make(map[string]interface{}),
		Confidence:  0.5,
	}

	// 分析意图
	understanding.Intent = analyzeIntent(query)

	// 提取实体
	understanding.Entities = extractEntitiesEnhanced(query)

	// 分析对话历史
	if len(conversationHistory) > 0 {
		understanding.ContextData["history_length"] = len(conversationHistory)
		understanding.ContextData["last_message"] = conversationHistory[len(conversationHistory)-1]
	}

	// 生成建议
	understanding.Suggestions = generateContextualSuggestions(query, conversationHistory)

	return understanding, nil
}

// =====================
//  辅助函数
// =====================

func extractSummary(text string) string {
	// 简单实现：取前200字符
	runes := []rune(text)
	if len(runes) > 200 {
		return string(runes[:200]) + "..."
	}
	return text
}

func extractEntitiesEnhanced(text string) map[string][]string {
	entities := make(map[string][]string)
	// 使用现有的extract包提取实体
	// 这里简化实现
	return entities
}

func extractKeywordsEnhanced(text string, n int) []string {
	// 使用现有的topWords函数
	// 这里简化实现，返回空数组
	return []string{}
}

func extractKeyPoints(text string) []string {
	// 提取关键点（简化实现）
	lines := strings.Split(text, "\n")
	var points []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) > 10 && (strings.HasPrefix(line, "-") || strings.HasPrefix(line, "•") || strings.HasPrefix(line, "*")) {
			points = append(points, line)
		}
		if len(points) >= 5 {
			break
		}
	}
	return points
}

func extractActionItems(text string) []string {
	// 提取行动项（简化实现）
	var items []string
	actionKeywords := []string{"需要", "应该", "必须", "记得", "提醒", "todo", "待办"}
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		for _, keyword := range actionKeywords {
			if strings.Contains(line, keyword) && len(line) > 5 {
				items = append(items, line)
				break
			}
		}
		if len(items) >= 5 {
			break
		}
	}
	return items
}

func analyzeSentiment(text string) string {
	// 简单情感分析
	positiveWords := []string{"好", "棒", "成功", "完成", "满意", "高兴"}
	negativeWords := []string{"差", "失败", "问题", "困难", "糟糕", "失望"}
	
	textLower := strings.ToLower(text)
	positiveCount := 0
	negativeCount := 0
	
	for _, word := range positiveWords {
		if strings.Contains(textLower, word) {
			positiveCount++
		}
	}
	for _, word := range negativeWords {
		if strings.Contains(textLower, word) {
			negativeCount++
		}
	}
	
	if positiveCount > negativeCount {
		return "positive"
	} else if negativeCount > positiveCount {
		return "negative"
	}
	return "neutral"
}

func generateInsights(content string, contentType string) []string {
	// 生成洞察（简化实现）
	return []string{}
}

func generateSuggestions(result *MultimodalAnalysisResult, contentType string) []string {
	var suggestions []string
	
	// 根据内容类型生成建议
	switch contentType {
	case "image":
		if len(result.Entities["PERSON"]) > 0 {
			suggestions = append(suggestions, "检测到人物，是否要创建联系人？")
		}
		if len(result.Entities["DATE"]) > 0 {
			suggestions = append(suggestions, "检测到日期，是否要创建提醒？")
		}
	case "document":
		suggestions = append(suggestions, "建议提取关键信息创建笔记")
		suggestions = append(suggestions, "检查是否有待办事项")
	case "audio":
		suggestions = append(suggestions, "建议整理会议纪要")
		suggestions = append(suggestions, "检查是否有承诺或待办")
	}
	
	return suggestions
}

func analyzeIntent(query string) string {
	// 简单意图分析
	queryLower := strings.ToLower(query)
	
	if strings.Contains(queryLower, "创建") || strings.Contains(queryLower, "添加") {
		return "create"
	}
	if strings.Contains(queryLower, "查询") || strings.Contains(queryLower, "搜索") {
		return "search"
	}
	if strings.Contains(queryLower, "删除") || strings.Contains(queryLower, "取消") {
		return "delete"
	}
	if strings.Contains(queryLower, "更新") || strings.Contains(queryLower, "修改") {
		return "update"
	}
	
	return "unknown"
}

func generateContextualSuggestions(query string, history []string) []string {
	// 基于上下文生成建议
	var suggestions []string
	
	// 如果对话历史中有创建提醒的意图，建议查看提醒
	for _, msg := range history {
		if strings.Contains(strings.ToLower(msg), "提醒") {
			suggestions = append(suggestions, "查看已创建的提醒")
			break
		}
	}
	
	return suggestions
}

