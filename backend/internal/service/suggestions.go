package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// Suggestion 建议结构
type Suggestion struct {
	Type        string    `json:"type"`         // birthday/promise/reminder/pattern/recommend
	Priority    int       `json:"priority"`     // 1-5, 5最高
	Title       string    `json:"title"`       // 建议标题
	Content     string    `json:"content"`      // 建议内容
	Action      string    `json:"action"`       // 建议的操作
	ActionData  map[string]interface{} `json:"action_data,omitempty"` // 操作数据
	RelatedID   *uint     `json:"related_id,omitempty"` // 关联的ID
	RelatedType string    `json:"related_type,omitempty"` // 关联类型
	DueAt       *time.Time `json:"due_at,omitempty"` // 到期时间
	CreatedAt   time.Time `json:"created_at"`
}

// GetSuggestions 获取所有建议
func GetSuggestions(limit int) ([]Suggestion, error) {
	var suggestions []Suggestion
	now := time.Now()

	// 1. 即将到来的生日（未来7天）
	birthdaySuggestions, _ := getBirthdaySuggestions(now, 7)
	suggestions = append(suggestions, birthdaySuggestions...)

	// 2. 即将到期的承诺（未来3天）
	promiseSuggestions, _ := getPromiseSuggestions(now, 3)
	suggestions = append(suggestions, promiseSuggestions...)

	// 3. 即将到来的提醒（未来24小时）
	reminderSuggestions, _ := getReminderSuggestions(now, 24*time.Hour)
	suggestions = append(suggestions, reminderSuggestions...)

	// 4. 基于模式的建议（如定期会议、习惯等）
	patternSuggestions, _ := getPatternSuggestions(now)
	suggestions = append(suggestions, patternSuggestions...)

	// 5. 模式预测（基于历史模式预测未来行为）
	predictionSuggestions, _ := getPredictionSuggestions(now, 7)
	suggestions = append(suggestions, predictionSuggestions...)

	// 6. 智能推荐（基于历史行为）
	recommendSuggestions, _ := getRecommendSuggestions(now)
	suggestions = append(suggestions, recommendSuggestions...)

	// 按优先级排序
	SortSuggestionsByPriority(suggestions)

	// 限制数量
	if limit > 0 && len(suggestions) > limit {
		suggestions = suggestions[:limit]
	}

	return suggestions, nil
}

// getBirthdaySuggestions, getPromiseSuggestions, getReminderSuggestions 
// 这些函数在单独的文件中定义：
// - suggestions_birthday.go
// - suggestions_promise.go  
// - suggestions_reminder.go

// getPatternSuggestions 基于模式的建议（如定期会议、习惯等）
func getPatternSuggestions(now time.Time) ([]Suggestion, error) {
	var suggestions []Suggestion

	// 分析最近60天的数据，寻找模式
	startDate := now.AddDate(0, 0, -60)
	var notes []models.Note
	if err := db.DB().Where("created_at >= ?", startDate).
		Order("created_at DESC").
		Limit(200).
		Find(&notes).Error; err != nil {
		return suggestions, err
	}

	if len(notes) < 5 {
		return suggestions, nil // 数据太少，不进行模式识别
	}

	// 1. 会议模式识别
	meetingSuggestions := detectMeetingPattern(notes, now)
	suggestions = append(suggestions, meetingSuggestions...)

	// 2. 时间模式识别（活跃时间段）
	timeSuggestions := detectTimePattern(notes, now)
	suggestions = append(suggestions, timeSuggestions...)

	// 3. 工作日模式识别
	workdaySuggestions := detectWorkdayPattern(notes, now)
	suggestions = append(suggestions, workdaySuggestions...)

	// 4. 学习模式识别
	learningSuggestions := detectLearningPattern(notes, now)
	suggestions = append(suggestions, learningSuggestions...)

	// 5. 社交模式识别
	socialSuggestions := detectSocialPattern(notes, now)
	suggestions = append(suggestions, socialSuggestions...)

	// 6. 周期性模式识别
	periodicSuggestions := detectPeriodicPattern(notes, now)
	suggestions = append(suggestions, periodicSuggestions...)

	// 7. 内容主题模式识别
	topicSuggestions := detectTopicPattern(notes, now)
	suggestions = append(suggestions, topicSuggestions...)

	// 8. 保存识别的模式到数据库（用于预测）
	saveDetectedPatterns(notes, now)

	return suggestions, nil
}

// saveDetectedPatterns 保存识别的模式
func saveDetectedPatterns(notes []models.Note, now time.Time) {
	// 异步保存，不阻塞主流程
	go func() {
		// 1. 会议模式
		meetingCount := 0
		for _, note := range notes {
			text := strings.ToLower(note.Title + " " + note.Raw)
			if contains(text, "会议") || contains(text, "meeting") {
				meetingCount++
			}
		}
		if meetingCount >= 5 {
			_ = UpdatePatternWithHistory("meeting", "定期会议", "检测到定期会议模式", notes)
		}

		// 2. 学习模式
		learningCount := 0
		for _, note := range notes {
			text := strings.ToLower(note.Title + " " + note.Raw)
			if contains(text, "学习") || contains(text, "课程") {
				learningCount++
			}
		}
		if learningCount >= 8 {
			_ = UpdatePatternWithHistory("learning", "学习活动", "检测到学习模式", notes)
		}

		// 3. 工作日模式
		workdayCount := 0
		for _, note := range notes {
			text := strings.ToLower(note.Title + " " + note.Raw)
			if contains(text, "工作") || contains(text, "项目") {
				workdayCount++
			}
		}
		if workdayCount >= 10 {
			_ = UpdatePatternWithHistory("workday", "工作日工作", "检测到工作日工作模式", notes)
		}
	}()
}

// detectMeetingPattern 检测会议模式
func detectMeetingPattern(notes []models.Note, now time.Time) []Suggestion {
	var suggestions []Suggestion
	meetingKeywords := []string{"会议", "周会", "例会", "讨论", "review", "meeting", "standup", "sync"}
	meetingCount := 0
	for _, note := range notes {
		text := strings.ToLower(note.Title + " " + note.Raw)
		for _, keyword := range meetingKeywords {
			if contains(text, keyword) {
				meetingCount++
				break
			}
		}
	}

	if meetingCount >= 5 {
		suggestions = append(suggestions, Suggestion{
			Type:     "pattern",
			Priority: 2,
			Title:    "检测到定期会议模式",
			Content:  fmt.Sprintf("最近60天有 %d 次会议相关记录，建议创建定期提醒", meetingCount),
			Action:   "create_recurring_reminder",
			ActionData: map[string]interface{}{
				"pattern": "meeting",
				"count":   meetingCount,
			},
			CreatedAt: now,
		})
	}
	return suggestions
}

// detectTimePattern 检测时间模式（活跃时间段）
func detectTimePattern(notes []models.Note, now time.Time) []Suggestion {
	var suggestions []Suggestion
	
	// 统计各时间段的笔记数量
	hourCounts := make(map[int]int)
	for _, note := range notes {
		hour := note.CreatedAt.Hour()
		hourCounts[hour]++
	}

	// 找出最活跃的时间段
	var maxHour int
	var maxCount int
	for hour, count := range hourCounts {
		if count > maxCount {
			maxCount = count
			maxHour = hour
		}
	}

	// 如果某个时间段有显著优势（超过总数的30%）
	totalNotes := len(notes)
	if maxCount >= totalNotes/3 && maxCount >= 10 {
		timeLabel := getTimeLabel(maxHour)
		suggestions = append(suggestions, Suggestion{
			Type:     "pattern",
			Priority: 2,
			Title:    "检测到活跃时间模式",
			Content:  fmt.Sprintf("你在 %s 最活跃（%d 条笔记），建议在此时间段安排重要任务", timeLabel, maxCount),
			Action:   "view_notes",
			ActionData: map[string]interface{}{
				"pattern": "time",
				"hour":    maxHour,
				"count":   maxCount,
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// detectWorkdayPattern 检测工作日模式
func detectWorkdayPattern(notes []models.Note, now time.Time) []Suggestion {
	var suggestions []Suggestion
	
	workdayCount := 0
	weekendCount := 0
	workKeywords := []string{"工作", "项目", "任务", "代码", "开发", "bug", "需求", "设计", "review", "pr", "merge"}

	for _, note := range notes {
		weekday := int(note.CreatedAt.Weekday())
		isWeekend := weekday == 0 || weekday == 6 // 周日或周六
		
		text := strings.ToLower(note.Title + " " + note.Raw)
		hasWorkKeyword := false
		for _, keyword := range workKeywords {
			if contains(text, keyword) {
				hasWorkKeyword = true
				break
			}
		}

		if isWeekend {
			weekendCount++
		} else if hasWorkKeyword {
			workdayCount++
		}
	}

	// 如果工作日工作内容明显多于周末
	if workdayCount >= 10 && workdayCount > weekendCount*2 {
		suggestions = append(suggestions, Suggestion{
			Type:     "pattern",
			Priority: 2,
			Title:    "检测到工作日工作模式",
			Content:  fmt.Sprintf("工作日有 %d 条工作相关笔记，周末仅 %d 条，工作生活分离良好", workdayCount, weekendCount),
			Action:   "view_notes",
			ActionData: map[string]interface{}{
				"pattern": "workday",
				"workday": workdayCount,
				"weekend": weekendCount,
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// detectLearningPattern 检测学习模式
func detectLearningPattern(notes []models.Note, now time.Time) []Suggestion {
	var suggestions []Suggestion
	
	learningKeywords := []string{"学习", "笔记", "总结", "复习", "阅读", "课程", "教程", "知识点", "概念", "理解", "掌握"}
	learningCount := 0
	learningTopics := make(map[string]int)

	for _, note := range notes {
		text := strings.ToLower(note.Title + " " + note.Raw)
		hasLearning := false
		for _, keyword := range learningKeywords {
			if contains(text, keyword) {
				hasLearning = true
				learningCount++
				break
			}
		}

		// 提取可能的主题（从标题中）
		if hasLearning && note.Title != "" {
			title := strings.TrimSpace(note.Title)
			if len(title) > 0 && len(title) < 50 {
				learningTopics[title]++
			}
		}
	}

	if learningCount >= 8 {
		// 找出最常学习的主题
		var topTopic string
		var topCount int
		for topic, count := range learningTopics {
			if count > topCount {
				topCount = count
				topTopic = topic
			}
		}

		content := fmt.Sprintf("最近有 %d 条学习相关笔记", learningCount)
		if topTopic != "" && topCount >= 3 {
			content += fmt.Sprintf("，主要集中在「%s」（%d 次）", topTopic, topCount)
		}

		suggestions = append(suggestions, Suggestion{
			Type:     "pattern",
			Priority: 2,
			Title:    "检测到学习模式",
			Content:  content + "，建议创建复习卡片",
			Action:   "create_review_cards",
			ActionData: map[string]interface{}{
				"pattern": "learning",
				"count":   learningCount,
				"topic":   topTopic,
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// detectSocialPattern 检测社交模式
func detectSocialPattern(notes []models.Note, now time.Time) []Suggestion {
	var suggestions []Suggestion
	
	// 获取所有人物
	var people []models.Person
	_ = db.DB().Find(&people).Error
	
	if len(people) == 0 {
		return suggestions
	}

	// 统计每个人在笔记中出现的频率
	personMentions := make(map[uint]int)
	personLastSeen := make(map[uint]time.Time)

	for _, note := range notes {
		text := note.Title + " " + note.Raw
		for _, person := range people {
			if contains(text, person.Name) {
				personMentions[person.ID]++
				if note.CreatedAt.After(personLastSeen[person.ID]) {
					personLastSeen[person.ID] = note.CreatedAt
				}
			}
		}
	}

	// 找出频繁出现但最近未联系的人
	for personID, count := range personMentions {
		if count >= 3 {
			lastSeen := personLastSeen[personID]
			daysSince := int(now.Sub(lastSeen).Hours() / 24)
			
			// 如果之前频繁联系（3次以上），但最近7天没联系
			if daysSince > 7 {
				var person models.Person
				if err := db.DB().First(&person, personID).Error; err == nil {
					suggestions = append(suggestions, Suggestion{
						Type:     "pattern",
						Priority: 2,
						Title:    "检测到社交模式",
						Content:  fmt.Sprintf("你之前经常提到「%s」（%d 次），但最近 %d 天未联系，建议跟进", person.Name, count, daysSince),
						Action:   "view_person",
						ActionData: map[string]interface{}{
							"pattern":    "social",
							"person_id":  personID,
							"person_name": person.Name,
							"count":      count,
							"days_since": daysSince,
						},
						RelatedID:   &personID,
						RelatedType: "person",
						CreatedAt:   now,
					})
				}
			}
		}
	}

	return suggestions
}

// detectPeriodicPattern 检测周期性模式（如每周固定时间）
func detectPeriodicPattern(notes []models.Note, now time.Time) []Suggestion {
	var suggestions []Suggestion
	
	if len(notes) < 10 {
		return suggestions
	}

	// 按星期几分组统计
	weekdayCounts := make(map[int]int) // 0=周日, 1=周一, ...
	for _, note := range notes {
		weekday := int(note.CreatedAt.Weekday())
		weekdayCounts[weekday]++
	}

	// 找出最活跃的星期几
	var maxWeekday int
	var maxCount int
	for weekday, count := range weekdayCounts {
		if count > maxCount {
			maxCount = count
			maxWeekday = weekday
		}
	}

	// 如果某个星期几明显更活跃（超过平均值的1.5倍）
	totalNotes := len(notes)
	avgPerDay := float64(totalNotes) / 7.0
	if float64(maxCount) > avgPerDay*1.5 && maxCount >= 5 {
		weekdayNames := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
		suggestions = append(suggestions, Suggestion{
			Type:     "pattern",
			Priority: 2,
			Title:    "检测到周期性模式",
			Content:  fmt.Sprintf("你在 %s 最活跃（%d 条笔记），可能是固定活动日", weekdayNames[maxWeekday], maxCount),
			Action:   "view_notes",
			ActionData: map[string]interface{}{
				"pattern": "periodic",
				"weekday": maxWeekday,
				"count":   maxCount,
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// detectTopicPattern 检测内容主题模式
func detectTopicPattern(notes []models.Note, now time.Time) []Suggestion {
	var suggestions []Suggestion
	
	// 常见主题关键词
	topicKeywords := map[string][]string{
		"技术":  {"代码", "编程", "开发", "技术", "算法", "架构", "设计", "实现", "bug", "功能"},
		"项目":  {"项目", "需求", "任务", "进度", "里程碑", "交付", "deadline"},
		"会议":  {"会议", "讨论", "沟通", "协调", "对齐"},
		"学习":  {"学习", "课程", "教程", "知识点", "总结", "笔记"},
		"健康":  {"运动", "健身", "饮食", "健康", "锻炼"},
		"生活":  {"生活", "日常", "计划", "安排", "周末"},
	}

	topicCounts := make(map[string]int)
	
	for _, note := range notes {
		text := strings.ToLower(note.Title + " " + note.Raw)
		for topic, keywords := range topicKeywords {
			for _, keyword := range keywords {
				if contains(text, keyword) {
					topicCounts[topic]++
					break
				}
			}
		}
	}

	// 找出最常出现的主题
	var topTopic string
	var topCount int
	for topic, count := range topicCounts {
		if count > topCount {
			topCount = count
			topTopic = topic
		}
	}

	// 如果某个主题明显占主导（超过总数的40%）
	totalNotes := len(notes)
	if topCount >= totalNotes*2/5 && topCount >= 10 {
		suggestions = append(suggestions, Suggestion{
			Type:     "pattern",
			Priority: 2,
			Title:    "检测到内容主题模式",
			Content:  fmt.Sprintf("你的笔记主要集中在「%s」主题（%d 条，占 %d%%）", topTopic, topCount, topCount*100/totalNotes),
			Action:   "view_notes",
			ActionData: map[string]interface{}{
				"pattern": "topic",
				"topic":   topTopic,
				"count":   topCount,
				"percent": topCount * 100 / totalNotes,
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// getPredictionSuggestions 获取模式预测建议
func getPredictionSuggestions(now time.Time, daysAhead int) ([]Suggestion, error) {
	var suggestions []Suggestion

	// 获取预测
	predictions, err := PredictPatterns(daysAhead)
	if err != nil {
		return suggestions, err
	}

	for _, pred := range predictions {
		daysUntil := int(pred.NextPredicted.Sub(now).Hours() / 24)
		priority := 2
		if daysUntil <= 1 {
			priority = 3
		}

		title := fmt.Sprintf("预测：%s", pred.Name)
		content := fmt.Sprintf("根据历史模式，预计 %s 将在 %d 天后出现（置信度：%.0f%%）", 
			pred.Name, daysUntil, pred.Confidence*100)

		suggestions = append(suggestions, Suggestion{
			Type:     "prediction",
			Priority: priority,
			Title:    title,
			Content:  content,
			Action:   "view_pattern",
			ActionData: map[string]interface{}{
				"pattern_type": pred.Type,
				"pattern_name": pred.Name,
				"confidence":   pred.Confidence,
				"days_until":   daysUntil,
			},
			DueAt:     &pred.NextPredicted,
			CreatedAt: now,
		})
	}

	return suggestions, nil
}

// getTimeLabel 获取时间段标签
func getTimeLabel(hour int) string {
	switch {
	case hour >= 6 && hour < 9:
		return "早上（6-9点）"
	case hour >= 9 && hour < 12:
		return "上午（9-12点）"
	case hour >= 12 && hour < 14:
		return "中午（12-14点）"
	case hour >= 14 && hour < 18:
		return "下午（14-18点）"
	case hour >= 18 && hour < 22:
		return "晚上（18-22点）"
	default:
		return "深夜（22-6点）"
	}
}

// getRecommendSuggestions 智能推荐
func getRecommendSuggestions(now time.Time) ([]Suggestion, error) {
	var suggestions []Suggestion

	// 1. 检查是否有长期未更新的笔记
	var oldNotes []models.Note
	oldDate := now.AddDate(0, -3, 0) // 3个月前
	if err := db.DB().Where("updated_at < ?", oldDate).
		Order("updated_at ASC").
		Limit(5).
		Find(&oldNotes).Error; err == nil && len(oldNotes) > 0 {
		suggestions = append(suggestions, Suggestion{
			Type:     "recommend",
			Priority: 2,
			Title:    "长期未更新的笔记",
			Content:  fmt.Sprintf("有 %d 条笔记超过3个月未更新，建议回顾", len(oldNotes)),
			Action:   "review_old_notes",
			ActionData: map[string]interface{}{
				"count": len(oldNotes),
			},
			CreatedAt: now,
		})
	}

	// 2. 检查是否有待处理的承诺
	var pendingPromises int64
	if err := db.DB().Model(&models.Promise{}).
		Where("status = ?", "pending").
		Count(&pendingPromises).Error; err == nil && pendingPromises > 5 {
		suggestions = append(suggestions, Suggestion{
			Type:     "recommend",
			Priority: 3,
			Title:    "待处理承诺较多",
			Content:  fmt.Sprintf("有 %d 个待处理的承诺，建议查看", pendingPromises),
			Action:   "view_promises",
			ActionData: map[string]interface{}{
				"status": "pending",
			},
			CreatedAt: now,
		})
	}

	// 3. 建议创建每日总结
	// 检查今天是否已有笔记
	var todayNotes int64
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if err := db.DB().Model(&models.Note{}).
		Where("created_at >= ?", todayStart).
		Count(&todayNotes).Error; err == nil && now.Hour() >= 20 && todayNotes > 0 {
		suggestions = append(suggestions, Suggestion{
			Type:     "recommend",
			Priority: 2,
			Title:    "建议创建今日总结",
			Content:  fmt.Sprintf("今天已有 %d 条笔记，建议创建今日总结", todayNotes),
			Action:   "create_daily_summary",
			ActionData: map[string]interface{}{
				"date": now.Format("2006-01-02"),
			},
			CreatedAt: now,
		})
	}

	return suggestions, nil
}

// 辅助函数
// SortSuggestionsByPriority, formatTimeUntil, contains, containsMiddle
// 这些函数在 suggestions_utils.go 中定义

// GetContextualSuggestions 获取上下文感知的建议
func GetContextualSuggestions(ctx ContextInfo, includeAnomalies, includePredictions bool, limit int) ([]Suggestion, error) {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 1. 基础建议（生日、承诺、提醒）
	birthdaySuggestions, _ := getBirthdaySuggestions(now, 7)
	suggestions = append(suggestions, birthdaySuggestions...)

	promiseSuggestions, _ := getPromiseSuggestions(now, 3)
	suggestions = append(suggestions, promiseSuggestions...)

	reminderSuggestions, _ := getReminderSuggestions(now, 24*time.Hour)
	suggestions = append(suggestions, reminderSuggestions...)

	// 2. 基于上下文的建议
	contextualSuggestions := getTimeBasedSuggestions(ctx)
	suggestions = append(suggestions, contextualSuggestions...)

	// 3. 异常检测建议
	if includeAnomalies {
		anomalySuggestions, _ := detectAnomalies(ctx)
		suggestions = append(suggestions, anomalySuggestions...)
	}

	// 4. 预测性建议
	if includePredictions {
		predictionSuggestions, _ := getPredictionSuggestions(now, 7)
		suggestions = append(suggestions, predictionSuggestions...)
	}

	// 5. 模式建议
	patternSuggestions, _ := getPatternSuggestions(now)
	suggestions = append(suggestions, patternSuggestions...)

	// 6. 智能推荐
	recommendSuggestions, _ := getRecommendSuggestions(now)
	suggestions = append(suggestions, recommendSuggestions...)

	// 7. 个性化建议（基于用户画像）
	// 注意：需要从ContextInfo中提取userID，但ContextInfo中没有userID
	// 这里暂时跳过，后续可以通过其他方式获取userID
	// personalizedSuggestions := getPersonalizedSuggestions(profile, ctx)
	// suggestions = append(suggestions, personalizedSuggestions...)

	// 按优先级排序
	SortSuggestionsByPriority(suggestions)

	// 限制数量
	if limit > 0 && len(suggestions) > limit {
		suggestions = suggestions[:limit]
	}

	return suggestions, nil
}

// GetPersonalizedSuggestions 获取个性化建议（需要userID）
func GetPersonalizedSuggestions(userID uint, ctx ContextInfo) ([]Suggestion, error) {
	var suggestions []Suggestion

	// 构建用户画像
	profile, err := BuildUserProfile(userID)
	if err != nil {
		return suggestions, err
	}

	// 1. 基于工作负载的建议
	workloadSuggestions := getWorkloadBasedSuggestions(profile, ctx)
	suggestions = append(suggestions, workloadSuggestions...)

	// 2. 基于兴趣的建议
	interestSuggestions := getInterestBasedSuggestions(profile, ctx)
	suggestions = append(suggestions, interestSuggestions...)

	// 3. 基于活动模式的建议
	patternSuggestions := getActivityPatternSuggestions(profile, ctx)
	suggestions = append(suggestions, patternSuggestions...)

	// 4. 基于偏好的建议
	preferenceSuggestions := getPreferenceBasedSuggestions(profile, ctx)
	suggestions = append(suggestions, preferenceSuggestions...)

	return suggestions, nil
}

// getWorkloadBasedSuggestions 基于工作负载的建议
func getWorkloadBasedSuggestions(profile UserProfile, ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	workload := profile.Workload

	// 如果当前负载明显高于平均负载，建议休息
	if workload.CurrentLoad > workload.AverageLoad*1.5 && workload.CurrentLoad > 0.7 {
		suggestions = append(suggestions, Suggestion{
			Type:      "personalized",
			Priority:  3,
			Title:     "工作负载提醒",
			Content:   fmt.Sprintf("最近3天活动量（%.1f/天）明显高于平均（%.1f/天），建议适当休息", 
				workload.CurrentLoad*10, workload.AverageLoad*10),
			Action:    "view_activity_stats",
			CreatedAt: now,
		})
	}

	// 如果当前负载明显低于平均负载，建议增加活动
	if workload.CurrentLoad < workload.AverageLoad*0.5 && workload.AverageLoad > 0.3 {
		suggestions = append(suggestions, Suggestion{
			Type:      "personalized",
			Priority:  2,
			Title:     "活动量提醒",
			Content:   fmt.Sprintf("最近3天活动量（%.1f/天）低于平均（%.1f/天），建议增加活动", 
				workload.CurrentLoad*10, workload.AverageLoad*10),
			Action:    "create_note",
			CreatedAt: now,
		})
	}

	// 如果在高峰时段，但当前活动很少，建议利用高峰时段
	if len(workload.PeakHours) > 0 {
		currentHour := ctx.HourOfDay
		isPeakHour := false
		for _, peakHour := range workload.PeakHours {
			if currentHour == peakHour {
				isPeakHour = true
				break
			}
		}

		if isPeakHour && ctx.RecentNotes == 0 && ctx.RecentReminders == 0 {
			suggestions = append(suggestions, Suggestion{
				Type:      "personalized",
				Priority:  2,
				Title:     "高峰时段提醒",
				Content:   fmt.Sprintf("当前是您的高峰时段（%d点），但今天还没有活动，建议利用这个时段处理重要事务", currentHour),
				Action:    "create_note",
				CreatedAt: now,
			})
		}
	}

	return suggestions
}

// getInterestBasedSuggestions 基于兴趣的建议
func getInterestBasedSuggestions(profile UserProfile, ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	if len(profile.Interests) == 0 {
		return suggestions
	}

	// 检查最近是否还有相关兴趣的活动
	weekAgo := now.AddDate(0, 0, -7)
	var recentNotes []models.Note
	db.DB().Where("created_at >= ?", weekAgo).
		Order("created_at DESC").
		Limit(20).
		Find(&recentNotes)

	// 检查每个兴趣是否在最近笔记中出现
	for _, interest := range profile.Interests {
		found := false
		for _, note := range recentNotes {
			text := note.Title + " " + note.Raw
			if strings.Contains(text, interest) {
				found = true
				break
			}
		}

		// 如果最近没有相关活动，建议继续
		if !found {
			suggestions = append(suggestions, Suggestion{
				Type:      "personalized",
				Priority:  2,
				Title:     "兴趣提醒",
				Content:   fmt.Sprintf("您对「%s」感兴趣，但最近一周没有相关活动，建议继续关注", interest),
				Action:    "create_note",
				ActionData: map[string]interface{}{
					"interest": interest,
				},
				CreatedAt: now,
			})
		}
	}

	return suggestions
}

// getActivityPatternSuggestions 基于活动模式的建议
func getActivityPatternSuggestions(profile UserProfile, ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 如果当前时间是最活跃的时间，但今天还没有活动
	if ctx.HourOfDay == profile.MostActiveHour {
		if ctx.RecentNotes == 0 && ctx.RecentReminders == 0 {
			suggestions = append(suggestions, Suggestion{
				Type:      "personalized",
				Priority:  3,
				Title:     "最佳时间提醒",
				Content:   fmt.Sprintf("当前是您最活跃的时间段（%d点），建议利用这个时间处理重要事务", profile.MostActiveHour),
				Action:    "create_note",
				CreatedAt: now,
			})
		}
	}

	// 如果当前星期几是最活跃的，但活动量低于平均
	if ctx.DayOfWeek == profile.MostActiveDay {
		expectedNotes := profile.AvgNotesPerDay
		if float64(ctx.RecentNotes) < expectedNotes*0.5 {
			suggestions = append(suggestions, Suggestion{
				Type:      "personalized",
				Priority:  2,
				Title:     "活跃日提醒",
				Content:   fmt.Sprintf("今天是您最活跃的星期，但今天活动量（%d条）低于平均（%.1f条/天）", 
					ctx.RecentNotes, expectedNotes),
				Action:    "create_note",
				CreatedAt: now,
			})
		}
	}

	return suggestions
}

// getPreferenceBasedSuggestions 基于偏好的建议
func getPreferenceBasedSuggestions(profile UserProfile, ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	prefs := profile.Preferences

	// 如果当前时间在偏好时间段内，但还没有活动
	if len(prefs.PreferredTimes) > 0 {
		isPreferredTime := false
		for _, preferredHour := range prefs.PreferredTimes {
			if ctx.HourOfDay == preferredHour {
				isPreferredTime = true
				break
			}
		}

		if isPreferredTime && ctx.RecentNotes == 0 && ctx.RecentReminders == 0 {
			suggestions = append(suggestions, Suggestion{
				Type:      "personalized",
				Priority:  2,
				Title:     "偏好时间提醒",
				Content:   fmt.Sprintf("当前是您偏好的时间段（%d点），建议利用这个时间处理事务", ctx.HourOfDay),
				Action:    "create_note",
				CreatedAt: now,
			})
		}
	}

	// 如果当前星期几不在活跃天数中，但今天有活动
	if len(prefs.ActiveDays) > 0 {
		isActiveDay := false
		for _, activeDay := range prefs.ActiveDays {
			if ctx.DayOfWeek == activeDay {
				isActiveDay = true
				break
			}
		}

		if !isActiveDay && (ctx.RecentNotes > 0 || ctx.RecentReminders > 0) {
			// 这不是问题，只是信息性建议
			// 可以建议更新偏好设置
		}
	}

	return suggestions
}

// getTimeBasedSuggestions 基于时间的建议
func getTimeBasedSuggestions(ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	hour := ctx.HourOfDay
	dayOfWeek := ctx.DayOfWeek
	now := ctx.CurrentTime

	// 早上建议（6-9点）
	if hour >= 6 && hour < 9 {
		// 检查今天是否有重要提醒
		var todayReminders int64
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		db.DB().Model(&models.Reminder{}).
			Where("status = ? AND when_at >= ? AND when_at < ?",
				"pending", todayStart, todayStart.AddDate(0, 0, 1)).
			Count(&todayReminders)

		if todayReminders > 0 {
			priority := 4
			if todayReminders >= 5 {
				priority = 5 // 提醒很多时提高优先级
			}
			suggestions = append(suggestions, Suggestion{
				Type:      "contextual",
				Priority:  priority,
				Title:     "今日提醒概览",
				Content:   fmt.Sprintf("今天有 %d 个提醒，建议查看今日安排", todayReminders),
				Action:    "view_today_reminders",
				ActionData: map[string]interface{}{
					"reminder_count": todayReminders,
					"date":          now.Format("2006-01-02"),
				},
				CreatedAt: now,
			})
		}

		// 检查今天是否有会议或重要安排
		var todayImportantReminders int64
		db.DB().Model(&models.Reminder{}).
			Where("status = ? AND when_at >= ? AND when_at < ? AND (text LIKE ? OR text LIKE ?)",
				"pending", todayStart, todayStart.AddDate(0, 0, 1), "%会议%", "%重要%").
			Count(&todayImportantReminders)

		if todayImportantReminders > 0 {
			suggestions = append(suggestions, Suggestion{
				Type:      "contextual",
				Priority:  5,
				Title:     "今日重要安排",
				Content:   fmt.Sprintf("今天有 %d 个重要提醒（会议/重要事项），建议提前准备", todayImportantReminders),
				Action:    "view_today_reminders",
				ActionData: map[string]interface{}{
					"important_count": todayImportantReminders,
				},
				CreatedAt: now,
			})
		}
	}

	// 工作日建议
	if IsWorkday(dayOfWeek, ctx.UserPreferences.WorkHours) {
		// 检查是否有未完成的承诺
		var pendingPromises int64
		db.DB().Model(&models.Promise{}).
			Where("status = ? AND due_at IS NOT NULL AND due_at <= ?",
				"pending", now.AddDate(0, 0, 3)).
			Count(&pendingPromises)

		if pendingPromises > 0 {
			priority := 4
			// 检查是否有今天到期的承诺
			var todayDuePromises int64
			todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			db.DB().Model(&models.Promise{}).
				Where("status = ? AND due_at >= ? AND due_at < ?",
					"pending", todayStart, todayStart.AddDate(0, 0, 1)).
				Count(&todayDuePromises)

			if todayDuePromises > 0 {
				priority = 5
				suggestions = append(suggestions, Suggestion{
					Type:      "contextual",
					Priority:  priority,
					Title:     "今日到期承诺",
					Content:   fmt.Sprintf("今天有 %d 个承诺到期，请及时处理", todayDuePromises),
					Action:    "view_promises",
					ActionData: map[string]interface{}{
						"due_today": true,
						"count":     todayDuePromises,
					},
					CreatedAt: now,
				})
			} else {
				suggestions = append(suggestions, Suggestion{
					Type:      "contextual",
					Priority:  priority,
					Title:     "工作提醒",
					Content:   fmt.Sprintf("有 %d 个承诺即将到期（未来3天），建议优先处理", pendingPromises),
					Action:    "view_promises",
					CreatedAt: now,
				})
			}
		}

		// 工作时间内的建议
		if IsWorkTime(hour, ctx.UserPreferences.WorkHours) {
			// 检查是否有长时间未更新的笔记
			if ctx.LastActivity != nil {
				hoursSinceLastActivity := now.Sub(*ctx.LastActivity).Hours()
				if hoursSinceLastActivity > 48 { // 超过48小时未活动
					suggestions = append(suggestions, Suggestion{
						Type:      "contextual",
						Priority:  2,
						Title:     "长时间未活动",
						Content:   fmt.Sprintf("你已经 %.0f 小时未创建笔记或提醒，建议记录当前工作进展", hoursSinceLastActivity),
						Action:    "create_note",
						CreatedAt: now,
					})
				}
			}
		}
	}

	// 晚上建议（20点后）
	if hour >= 20 {
		// 建议创建今日总结
		if ctx.RecentNotes > 0 {
			suggestions = append(suggestions, Suggestion{
				Type:      "contextual",
				Priority:  3,
				Title:     "建议创建今日总结",
				Content:   fmt.Sprintf("今天已有 %d 条笔记，建议创建今日总结", ctx.RecentNotes),
				Action:    "create_daily_summary",
				ActionData: map[string]interface{}{
					"date":         now.Format("2006-01-02"),
					"notes_count":  ctx.RecentNotes,
				},
				CreatedAt: now,
			})
		}

		// 检查明天的提醒
		tomorrowStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, 1)
		var tomorrowReminders int64
		db.DB().Model(&models.Reminder{}).
			Where("status = ? AND when_at >= ? AND when_at < ?",
				"pending", tomorrowStart, tomorrowStart.AddDate(0, 0, 1)).
			Count(&tomorrowReminders)

		if tomorrowReminders > 0 {
			suggestions = append(suggestions, Suggestion{
				Type:      "contextual",
				Priority:  3,
				Title:     "明日提醒预览",
				Content:   fmt.Sprintf("明天有 %d 个提醒，建议提前准备", tomorrowReminders),
				Action:    "view_tomorrow_reminders",
				ActionData: map[string]interface{}{
					"reminder_count": tomorrowReminders,
					"date":          tomorrowStart.Format("2006-01-02"),
				},
				CreatedAt: now,
			})
		}
	}

	// 基于活动量的建议
	activitySuggestions := getActivityBasedSuggestions(ctx)
	suggestions = append(suggestions, activitySuggestions...)

	// 基于社交的建议
	socialSuggestions := getSocialBasedSuggestions(ctx)
	suggestions = append(suggestions, socialSuggestions...)

	return suggestions
}

// getActivityBasedSuggestions 基于活动的建议
func getActivityBasedSuggestions(ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 如果最近活动很少，建议增加活动
	if ctx.RecentNotes == 0 && ctx.RecentReminders == 0 && ctx.RecentPromises == 0 {
		if ctx.LastActivity != nil {
			hoursSinceLastActivity := now.Sub(*ctx.LastActivity).Hours()
			if hoursSinceLastActivity > 24 {
				suggestions = append(suggestions, Suggestion{
					Type:      "contextual",
					Priority:  2,
					Title:     "建议记录活动",
					Content:   fmt.Sprintf("你已经 %.0f 小时未记录任何活动，建议记录当前状态或计划", hoursSinceLastActivity),
					Action:    "create_note",
					CreatedAt: now,
				})
			}
		}
	}

	// 如果最近活动很多，建议整理
	if ctx.RecentNotes >= 10 {
		suggestions = append(suggestions, Suggestion{
			Type:      "contextual",
			Priority:  2,
			Title:     "建议整理笔记",
			Content:   fmt.Sprintf("最近24小时已创建 %d 条笔记，建议整理和分类", ctx.RecentNotes),
			Action:    "organize_notes",
			ActionData: map[string]interface{}{
				"notes_count": ctx.RecentNotes,
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// getSocialBasedSuggestions 基于社交的建议
func getSocialBasedSuggestions(ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 获取所有人物
	var people []models.Person
	if err := db.DB().Find(&people).Error; err != nil || len(people) == 0 {
		return suggestions
	}

	// 检查每个人的最后联系时间
	weekAgo := now.AddDate(0, 0, -7)
	for _, person := range people {
		// 查找最近提到这个人的笔记
		lastMentionTime, _ := db.ScanMaxTimeWithCondition(
			db.DB(),
			&models.Note{},
			"(title LIKE ? OR raw LIKE ?) AND created_at >= ?",
			"%"+person.Name+"%", "%"+person.Name+"%", weekAgo,
		)

		// 如果最近7天没有提到，检查更早的记录
		if lastMentionTime == nil || lastMentionTime.IsZero() {
			lastMentionTime, _ = db.ScanMaxTimeWithCondition(
				db.DB(),
				&models.Note{},
				"title LIKE ? OR raw LIKE ?",
				"%"+person.Name+"%", "%"+person.Name+"%",
			)
		}

		if lastMentionTime != nil && !lastMentionTime.IsZero() {
			daysSince := int(now.Sub(*lastMentionTime).Hours() / 24)
			// 如果超过14天未联系，且之前经常联系（检查历史记录）
			if daysSince > 14 {
				// 检查历史联系频率
				var mentionCount int64
				monthAgo := now.AddDate(0, 0, -30)
				db.DB().Model(&models.Note{}).
					Where("(title LIKE ? OR raw LIKE ?) AND created_at >= ? AND created_at < ?",
						"%"+person.Name+"%", "%"+person.Name+"%", monthAgo, weekAgo).
					Count(&mentionCount)

				// 如果之前30天内提到过3次以上，但现在14天没联系，建议联系
				if mentionCount >= 3 {
					priority := 3
					if daysSince > 30 {
						priority = 4
					}
					suggestions = append(suggestions, Suggestion{
						Type:      "contextual",
						Priority:  priority,
						Title:     "社交提醒",
						Content:   fmt.Sprintf("你已经 %d 天未联系「%s」，之前经常联系，建议跟进", daysSince, person.Name),
						Action:    "view_person",
						ActionData: map[string]interface{}{
							"person_id":    person.ID,
							"person_name":  person.Name,
							"days_since":   daysSince,
						},
						RelatedID:   &person.ID,
						RelatedType: "person",
						CreatedAt:   now,
					})
				}
			}
		}
	}

	return suggestions
}

// detectAnomalies 检测异常
func detectAnomalies(ctx ContextInfo) ([]Suggestion, error) {
	var suggestions []Suggestion

	// 1. 活动量异常检测
	activityAnomalies := detectActivityAnomalies(ctx)
	suggestions = append(suggestions, activityAnomalies...)

	// 2. 承诺延期检测
	promiseAnomalies := detectPromiseAnomalies(ctx)
	suggestions = append(suggestions, promiseAnomalies...)

	// 3. 提醒错过检测
	reminderAnomalies := detectMissedReminders(ctx)
	suggestions = append(suggestions, reminderAnomalies...)

	// 4. 社交间隔异常检测
	socialAnomalies := detectSocialAnomalies(ctx)
	suggestions = append(suggestions, socialAnomalies...)

	// 5. 模式中断检测
	patternAnomalies := detectPatternBreaks(ctx)
	suggestions = append(suggestions, patternAnomalies...)

	return suggestions, nil
}

// detectActivityAnomalies 检测活动量异常
func detectActivityAnomalies(ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 计算最近7天的平均笔记数
	weekAgo := now.AddDate(0, 0, -7)
	var weekNotesCount int64
	db.DB().Model(&models.Note{}).
		Where("created_at >= ?", weekAgo).
		Count(&weekNotesCount)
	avgNotes := float64(weekNotesCount) / 7.0

	// 计算最近3天的笔记数
	threeDaysAgo := now.AddDate(0, 0, -3)
	var recentNotesCount int64
	db.DB().Model(&models.Note{}).
		Where("created_at >= ?", threeDaysAgo).
		Count(&recentNotesCount)
	recentAvg := float64(recentNotesCount) / 3.0

	// 如果最近3天平均低于7天平均的50%，认为异常
	if avgNotes > 0 && recentAvg < avgNotes*0.5 && recentAvg < 1 {
		priority := 3
		if recentAvg == 0 {
			priority = 4 // 完全没有活动时提高优先级
		}
		suggestions = append(suggestions, Suggestion{
			Type:     "anomaly",
			Priority: priority,
			Title:    "活动量下降",
			Content:  fmt.Sprintf("最近3天平均每天 %.1f 条笔记，低于7天平均 %.1f 条，活动量明显下降",
				recentAvg, avgNotes),
			Action:   "view_activity_stats",
			ActionData: map[string]interface{}{
				"anomaly_type": "activity_drop",
				"recent_avg":   recentAvg,
				"week_avg":     avgNotes,
			},
			CreatedAt: now,
		})
	}

	// 检测活动量突然增加（可能是异常繁忙）
	if avgNotes > 0 && recentAvg > avgNotes*2.0 && recentAvg > 5 {
		suggestions = append(suggestions, Suggestion{
			Type:     "anomaly",
			Priority: 2,
			Title:    "活动量激增",
			Content:  fmt.Sprintf("最近3天平均每天 %.1f 条笔记，高于7天平均 %.1f 条，活动量激增，建议注意休息",
				recentAvg, avgNotes),
			Action:   "view_activity_stats",
			ActionData: map[string]interface{}{
				"anomaly_type": "activity_surge",
				"recent_avg":   recentAvg,
				"week_avg":     avgNotes,
			},
			CreatedAt: now,
		})
	}

	return suggestions
}

// detectPromiseAnomalies 检测承诺异常
func detectPromiseAnomalies(ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 检测已过期的承诺
	var overduePromises []models.Promise
	db.DB().Where("status = ? AND due_at IS NOT NULL AND due_at < ?", "pending", now).
		Order("due_at ASC").
		Find(&overduePromises)

	for _, p := range overduePromises {
		if p.DueAt != nil {
			daysOverdue := int(now.Sub(*p.DueAt).Hours() / 24)
			priority := 4
			if daysOverdue > 7 {
				priority = 5 // 超过一周未完成，提高优先级
			}
			suggestions = append(suggestions, Suggestion{
				Type:     "anomaly",
				Priority: priority,
				Title:    "承诺已过期",
				Content:  fmt.Sprintf("「%s」已过期 %d 天，建议尽快处理或重新安排", p.Text, daysOverdue),
				Action:   "view_promise",
				ActionData: map[string]interface{}{
					"anomaly_type": "promise_overdue",
					"promise_id":    p.ID,
					"days_overdue":  daysOverdue,
				},
				RelatedID:   &p.ID,
				RelatedType: "promise",
				DueAt:       p.DueAt,
				CreatedAt:   now,
			})
		}
	}

	// 检测多次延期的承诺（通过比较 updated_at 和 due_at）
	var delayedPromises []models.Promise
	db.DB().Where("status = ?", "pending").
		Find(&delayedPromises)

	for _, p := range delayedPromises {
		if p.DueAt != nil && p.UpdatedAt.After(*p.DueAt) {
			daysDelayed := int(now.Sub(*p.DueAt).Hours() / 24)
			if daysDelayed > 3 {
				// 检查是否多次更新（可能是多次延期）
				updateCount := int(p.UpdatedAt.Sub(p.CreatedAt).Hours() / 24)
				priority := 4
				if updateCount > 2 {
					priority = 5
				}
				suggestions = append(suggestions, Suggestion{
					Type:     "anomaly",
					Priority: priority,
					Title:    "承诺延期",
					Content:  fmt.Sprintf("「%s」已延期 %d 天，建议重新评估或完成", p.Text, daysDelayed),
					Action:   "view_promise",
					ActionData: map[string]interface{}{
						"anomaly_type": "promise_delay",
						"promise_id":    p.ID,
						"days_delayed":  daysDelayed,
					},
					RelatedID:   &p.ID,
					RelatedType: "promise",
					CreatedAt:   now,
				})
			}
		}
	}

	return suggestions
}

// detectMissedReminders 检测错过的提醒
func detectMissedReminders(ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 检测已过期但未标记为完成的提醒
	oneDayAgo := now.AddDate(0, 0, -1)
	var missedReminders []models.Reminder
	db.DB().Where("status = ? AND when_at < ? AND when_at >= ?", "pending", now, oneDayAgo).
		Order("when_at DESC").
		Limit(10).
		Find(&missedReminders)

	for _, r := range missedReminders {
		hoursMissed := now.Sub(r.WhenAt).Hours()
		priority := 3
		if hoursMissed > 24 {
			priority = 4 // 超过24小时未处理，提高优先级
		}
		suggestions = append(suggestions, Suggestion{
			Type:     "anomaly",
			Priority: priority,
			Title:    "提醒已过期",
			Content:  fmt.Sprintf("「%s」已过期 %.0f 小时，建议处理或标记为完成", r.Text, hoursMissed),
			Action:   "view_reminder",
			ActionData: map[string]interface{}{
				"anomaly_type": "reminder_missed",
				"reminder_id":   r.ID,
				"hours_missed": hoursMissed,
			},
			RelatedID:   &r.ID,
			RelatedType: "reminder",
			DueAt:       &r.WhenAt,
			CreatedAt:   now,
		})
	}

	return suggestions
}

// detectSocialAnomalies 检测社交异常
func detectSocialAnomalies(ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 获取所有人物
	var people []models.Person
	if err := db.DB().Find(&people).Error; err != nil || len(people) == 0 {
		return suggestions
	}

	// 检查每个人的联系间隔
	for _, person := range people {
		// 查找最近提到这个人的笔记
		lastMentionTime, _ := db.ScanMaxTimeWithCondition(
			db.DB(),
			&models.Note{},
			"title LIKE ? OR raw LIKE ?",
			"%"+person.Name+"%", "%"+person.Name+"%",
		)

		if lastMentionTime != nil && !lastMentionTime.IsZero() {
			daysSince := int(now.Sub(*lastMentionTime).Hours() / 24)
			
			// 检查历史联系频率
			monthAgo := now.AddDate(0, 0, -30)
			var mentionCount int64
			db.DB().Model(&models.Note{}).
				Where("(title LIKE ? OR raw LIKE ?) AND created_at >= ?",
					"%"+person.Name+"%", "%"+person.Name+"%", monthAgo).
				Count(&mentionCount)

			// 如果之前经常联系（30天内超过5次），但现在超过30天没联系，认为是异常
			if mentionCount >= 5 && daysSince > 30 {
				priority := 3
				if daysSince > 60 {
					priority = 4
				}
				suggestions = append(suggestions, Suggestion{
					Type:     "anomaly",
					Priority: priority,
					Title:    "社交间隔异常",
					Content:  fmt.Sprintf("「%s」之前30天内联系 %d 次，但已 %d 天未联系，建议跟进", 
						person.Name, mentionCount, daysSince),
					Action:   "view_person",
					ActionData: map[string]interface{}{
						"anomaly_type": "social_gap",
						"person_id":     person.ID,
						"person_name":   person.Name,
						"days_since":   daysSince,
						"mention_count": mentionCount,
					},
					RelatedID:   &person.ID,
					RelatedType: "person",
					CreatedAt:   now,
				})
			}
		}
	}

	return suggestions
}

// detectPatternBreaks 检测模式中断
func detectPatternBreaks(ctx ContextInfo) []Suggestion {
	var suggestions []Suggestion
	now := ctx.CurrentTime

	// 获取识别的模式
	var patterns []models.Pattern
	db.DB().Where("is_active = ? AND confidence >= ?", true, 0.6).
		Order("frequency DESC").
		Limit(10).
		Find(&patterns)

	for _, pattern := range patterns {
		// 计算模式应该出现的预期时间
		if pattern.Metadata != nil {
			var metadata map[string]interface{}
			json.Unmarshal(pattern.Metadata, &metadata)
			
			if avgInterval, ok := metadata["avg_interval"].(float64); ok {
				expectedNext := pattern.LastSeen.AddDate(0, 0, int(avgInterval))
				daysSinceExpected := int(now.Sub(expectedNext).Hours() / 24)
				
				// 如果预期时间已过，但模式未出现，认为是中断
				if daysSinceExpected > 0 && daysSinceExpected <= 7 {
					priority := 2
					if daysSinceExpected > 3 {
						priority = 3
					}
					suggestions = append(suggestions, Suggestion{
						Type:     "anomaly",
						Priority: priority,
						Title:    "模式中断",
						Content:  fmt.Sprintf("模式「%s」预期在 %d 天前出现，但未检测到，可能已中断", 
							pattern.Name, daysSinceExpected),
						Action:   "view_pattern",
						ActionData: map[string]interface{}{
							"anomaly_type":    "pattern_break",
							"pattern_id":       pattern.ID,
							"pattern_name":     pattern.Name,
							"days_since_expected": daysSinceExpected,
						},
						CreatedAt: now,
					})
				}
			}
		}
	}

	return suggestions
}

