package service

import (
	"fmt"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// ActiveSuggestion 主动建议
type ActiveSuggestion struct {
	Type        string                 `json:"type"`         // reminder/note/contact/context
	Priority    int                    `json:"priority"`     // 1-5
	Title       string                 `json:"title"`       // 建议标题
	Content     string                 `json:"content"`     // 建议内容
	Action      string                 `json:"action"`      // 建议的操作
	ActionData  map[string]interface{} `json:"action_data"` // 操作数据
	Context     map[string]interface{} `json:"context"`      // 上下文信息
	CreatedAt   time.Time             `json:"created_at"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"` // 过期时间
}

// GenerateActiveSuggestions 生成主动建议（基于当前时间和上下文）
func GenerateActiveSuggestions(cfg *config.Config, userContext map[string]interface{}) ([]ActiveSuggestion, error) {
	var suggestions []ActiveSuggestion
	now := time.Now()
	hour := now.Hour()
	weekday := now.Weekday()

	// 1. 基于时间的上下文建议
	timeSuggestions := generateTimeBasedSuggestions(now, hour, weekday)
	suggestions = append(suggestions, timeSuggestions...)

	// 2. 基于笔记内容的智能提醒生成
	noteSuggestions, _ := generateRemindersFromNotes(now)
	suggestions = append(suggestions, noteSuggestions...)

	// 3. 上下文相关建议（会议前、任务前等）
	contextSuggestions := generateContextSuggestions(now, userContext)
	suggestions = append(suggestions, contextSuggestions...)

	// 4. 预测性建议（基于历史数据）
	predictionSuggestions, _ := generatePredictionSuggestions(now)
	suggestions = append(suggestions, predictionSuggestions...)

	// 按优先级排序
	sortActiveSuggestions(suggestions)

	return suggestions, nil
}

// generateTimeBasedSuggestions 基于时间的建议
func generateTimeBasedSuggestions(now time.Time, hour int, weekday time.Weekday) []ActiveSuggestion {
	var suggestions []ActiveSuggestion

	// 早上（6-9点）
	if hour >= 6 && hour < 9 {
		// 今日待办
		var todayReminders []models.Reminder
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		todayEnd := todayStart.AddDate(0, 0, 1)
		db.DB().Where("when_at >= ? AND when_at < ? AND status = ?", todayStart, todayEnd, "pending").
			Order("when_at ASC").Limit(5).Find(&todayReminders)

		if len(todayReminders) > 0 {
			reminderTexts := make([]string, 0, len(todayReminders))
			for _, r := range todayReminders {
				reminderTexts = append(reminderTexts, fmt.Sprintf("%s: %s", r.WhenAt.Format("15:04"), r.Text))
			}
			suggestions = append(suggestions, ActiveSuggestion{
				Type:     "context",
				Priority: 5,
				Title:    "今日待办",
				Content:  strings.Join(reminderTexts, "\n"),
				Action:   "view_reminders",
				ActionData: map[string]interface{}{
					"date": now.Format("2006-01-02"),
				},
				Context: map[string]interface{}{
					"time_period": "morning",
				},
				CreatedAt: now,
			})
		}

		// 重要提醒
		var importantReminders []models.Reminder
		db.DB().Where("when_at >= ? AND when_at < ? AND status = ?", now, now.Add(24*time.Hour), "pending").
			Order("when_at ASC").Limit(3).Find(&importantReminders)

		if len(importantReminders) > 0 {
			suggestions = append(suggestions, ActiveSuggestion{
				Type:     "reminder",
				Priority: 4,
				Title:    "重要提醒",
				Content:  fmt.Sprintf("未来24小时有 %d 个重要提醒", len(importantReminders)),
				Action:   "view_reminders",
				ActionData: map[string]interface{}{
					"important": true,
				},
				CreatedAt: now,
			})
		}
	}

	// 晚上（20-23点）
	if hour >= 20 && hour < 23 {
		// 今日总结
		var todayNotes []models.Note
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		todayEnd := todayStart.AddDate(0, 0, 1)
		db.DB().Where("created_at >= ? AND created_at < ?", todayStart, todayEnd).
			Order("created_at DESC").Limit(10).Find(&todayNotes)

		if len(todayNotes) > 0 {
			suggestions = append(suggestions, ActiveSuggestion{
				Type:     "context",
				Priority: 3,
				Title:    "今日总结",
				Content:  fmt.Sprintf("今天创建了 %d 条笔记，建议回顾", len(todayNotes)),
				Action:   "create_daily_summary",
				ActionData: map[string]interface{}{
					"date": now.Format("2006-01-02"),
				},
				Context: map[string]interface{}{
					"time_period": "evening",
					"note_count":  len(todayNotes),
				},
				CreatedAt: now,
			})
		}

		// 明日准备
		tomorrowStart := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
		tomorrowEnd := tomorrowStart.AddDate(0, 0, 1)
		var tomorrowReminders []models.Reminder
		db.DB().Where("when_at >= ? AND when_at < ? AND status = ?", tomorrowStart, tomorrowEnd, "pending").
			Order("when_at ASC").Limit(5).Find(&tomorrowReminders)

		if len(tomorrowReminders) > 0 {
			suggestions = append(suggestions, ActiveSuggestion{
				Type:     "context",
				Priority: 3,
				Title:    "明日准备",
				Content:  fmt.Sprintf("明天有 %d 个提醒，建议提前准备", len(tomorrowReminders)),
				Action:   "view_reminders",
				ActionData: map[string]interface{}{
					"date": tomorrowStart.Format("2006-01-02"),
				},
				Context: map[string]interface{}{
					"time_period": "evening",
				},
				CreatedAt: now,
			})
		}
	}

	// 工作日特定建议
	if weekday >= time.Monday && weekday <= time.Friday {
		// 周一：周报建议
		if weekday == time.Monday {
			suggestions = append(suggestions, ActiveSuggestion{
				Type:     "context",
				Priority: 2,
				Title:    "周一开始",
				Content:  "建议查看本周计划和上周总结",
				Action:   "view_weekly_summary",
				ActionData: map[string]interface{}{
					"week": now.Format("2006-W01"),
				},
				CreatedAt: now,
			})
		}

		// 周五：周末准备
		if weekday == time.Friday {
			suggestions = append(suggestions, ActiveSuggestion{
				Type:     "context",
				Priority: 2,
				Title:    "周末准备",
				Content:  "建议查看周末计划和本周总结",
				Action:   "view_weekend_plan",
				CreatedAt: now,
			})
		}
	}

	return suggestions
}

// generateRemindersFromNotes 从笔记内容生成智能提醒
func generateRemindersFromNotes(now time.Time) ([]ActiveSuggestion, error) {
	var suggestions []ActiveSuggestion

	// 查找最近7天创建的笔记，包含时间、任务、截止日期等关键词
	weekAgo := now.AddDate(0, 0, -7)
	var notes []models.Note
	db.DB().Where("created_at >= ?", weekAgo).
		Order("created_at DESC").Limit(50).Find(&notes)

	// 分析笔记内容，提取可能的提醒
	for _, note := range notes {
		// 检查是否已有相关提醒
		var existingReminders []models.Reminder
		db.DB().Where("note_id = ?", note.ID).Find(&existingReminders)
		if len(existingReminders) > 0 {
			continue // 已有提醒，跳过
		}

		// 提取时间相关关键词
		timeKeywords := []string{"明天", "后天", "下周", "下周一", "下周二", "下周三", "下周四", "下周五", "截止", "deadline", "due"}
		hasTimeKeyword := false
		for _, keyword := range timeKeywords {
			if strings.Contains(strings.ToLower(note.Raw), strings.ToLower(keyword)) {
				hasTimeKeyword = true
				break
			}
		}

		// 提取任务相关关键词
		taskKeywords := []string{"需要", "要", "记得", "提醒", "任务", "待办", "todo", "task"}
		hasTaskKeyword := false
		for _, keyword := range taskKeywords {
			if strings.Contains(strings.ToLower(note.Raw), strings.ToLower(keyword)) {
				hasTaskKeyword = true
				break
			}
		}

		// 如果包含时间和任务关键词，建议创建提醒
		if hasTimeKeyword && hasTaskKeyword {
			suggestions = append(suggestions, ActiveSuggestion{
				Type:     "reminder",
				Priority: 4,
				Title:    "建议创建提醒",
				Content:  fmt.Sprintf("笔记《%s》中包含时间和任务信息，建议创建提醒", note.Title),
				Action:   "create_reminder_from_note",
				ActionData: map[string]interface{}{
					"note_id": note.ID,
					"note_title": note.Title,
				},
				Context: map[string]interface{}{
					"source": "note_analysis",
				},
				CreatedAt: now,
				ExpiresAt: timePtr(now.Add(24 * time.Hour)), // 24小时后过期
			})
		}
	}

	return suggestions, nil
}

// generateContextSuggestions 生成上下文相关建议
func generateContextSuggestions(now time.Time, userContext map[string]interface{}) []ActiveSuggestion {
	var suggestions []ActiveSuggestion

	// 会议前建议（如果有会议提醒）
	var upcomingMeetings []models.Reminder
	nextHour := now.Add(1 * time.Hour)
	db.DB().Where("when_at >= ? AND when_at <= ? AND status = ?", now, nextHour, "pending").
		Where("text LIKE ? OR text LIKE ?", "%会议%", "%meeting%").
		Find(&upcomingMeetings)

	for _, meeting := range upcomingMeetings {
		// 查找相关笔记
		var relatedNotes []models.Note
		keywords := extractKeywords(meeting.Text)
		if len(keywords) > 0 {
			maxKeywords := 3
			if len(keywords) < maxKeywords {
				maxKeywords = len(keywords)
			}
			query := strings.Join(keywords[:maxKeywords], " OR ")
			db.DB().Where("title LIKE ? OR raw LIKE ?", "%"+query+"%", "%"+query+"%").
				Order("created_at DESC").Limit(5).Find(&relatedNotes)
		}

		// 查找相关联系人
		var relatedPeople []models.Person
		for _, keyword := range keywords {
			db.DB().Where("name LIKE ?", "%"+keyword+"%").Limit(3).Find(&relatedPeople)
		}

		if len(relatedNotes) > 0 || len(relatedPeople) > 0 {
			content := ""
			if len(relatedNotes) > 0 {
				content += fmt.Sprintf("相关笔记：%d 条\n", len(relatedNotes))
			}
			if len(relatedPeople) > 0 {
				peopleNames := make([]string, 0, len(relatedPeople))
				for _, p := range relatedPeople {
					peopleNames = append(peopleNames, p.Name)
				}
				content += fmt.Sprintf("相关联系人：%s", strings.Join(peopleNames, "、"))
			}

			suggestions = append(suggestions, ActiveSuggestion{
				Type:     "context",
				Priority: 5,
				Title:    fmt.Sprintf("会议准备：%s", meeting.Text),
				Content:  content,
				Action:   "view_meeting_prep",
				ActionData: map[string]interface{}{
					"reminder_id": meeting.ID,
					"note_ids":    getNoteIDs(relatedNotes),
					"people_ids":  getPeopleIDs(relatedPeople),
				},
				Context: map[string]interface{}{
					"meeting_time": meeting.WhenAt,
					"time_until":   meeting.WhenAt.Sub(now).Minutes(),
				},
				CreatedAt: now,
				ExpiresAt: timePtr(meeting.WhenAt), // 会议时间后过期
			})
		}
	}

	return suggestions
}

// generatePredictionSuggestions 生成预测性建议
func generatePredictionSuggestions(now time.Time) ([]ActiveSuggestion, error) {
	var suggestions []ActiveSuggestion

	// 基于历史模式预测
	patterns, err := PredictPatterns(7) // 预测未来7天
	if err == nil && len(patterns) > 0 {
		for _, pattern := range patterns {
			if pattern.NextPredicted.After(now) && pattern.NextPredicted.Before(now.AddDate(0, 0, 7)) {
				suggestions = append(suggestions, ActiveSuggestion{
					Type:     "prediction",
					Priority: 3,
					Title:    fmt.Sprintf("预测：%s", pattern.Name),
					Content:  fmt.Sprintf("基于历史模式，预计 %s 可能出现", pattern.NextPredicted.Format("2006-01-02 15:04")),
					Action:   "view_pattern",
					ActionData: map[string]interface{}{
						"pattern_type": pattern.Type,
						"pattern_name": pattern.Name,
					},
					Context: map[string]interface{}{
						"confidence":    pattern.Confidence,
						"avg_interval": pattern.AvgInterval,
					},
					CreatedAt: now,
					ExpiresAt: timePtr(pattern.NextPredicted),
				})
			}
		}
	}

	// 预测可能需要的提醒（基于历史提醒模式）
	predictedReminders, _ := predictRemindersFromHistory(now)
	suggestions = append(suggestions, predictedReminders...)

	return suggestions, nil
}

// predictRemindersFromHistory 基于历史提醒预测未来提醒
func predictRemindersFromHistory(now time.Time) ([]ActiveSuggestion, error) {
	var suggestions []ActiveSuggestion

	// 查找重复性提醒（相同文本，定期出现）
	var reminders []models.Reminder
	db.DB().Where("status = ?", "done").
		Order("when_at DESC").Limit(100).Find(&reminders)

	// 统计重复出现的提醒文本
	reminderCounts := make(map[string]int)
	reminderLastTime := make(map[string]time.Time)
	for _, r := range reminders {
		key := strings.ToLower(strings.TrimSpace(r.Text))
		reminderCounts[key]++
		if reminderLastTime[key].Before(r.WhenAt) {
			reminderLastTime[key] = r.WhenAt
		}
	}

	// 找出出现3次以上的提醒，且距离上次超过平均间隔
	for text, count := range reminderCounts {
		if count >= 3 {
			lastTime := reminderLastTime[text]
			avgInterval := now.Sub(lastTime).Hours() / float64(count)
			
			// 如果距离上次超过平均间隔的80%，建议创建提醒
			if now.Sub(lastTime).Hours() >= avgInterval*0.8 {
				nextPredicted := lastTime.Add(time.Duration(avgInterval) * time.Hour)
				if nextPredicted.After(now) && nextPredicted.Before(now.AddDate(0, 0, 7)) {
					suggestions = append(suggestions, ActiveSuggestion{
						Type:     "prediction",
						Priority: 3,
						Title:    "预测提醒",
						Content:  fmt.Sprintf("基于历史模式，建议创建提醒：%s（预计时间：%s）", text, nextPredicted.Format("2006-01-02 15:04")),
						Action:   "create_predicted_reminder",
						ActionData: map[string]interface{}{
							"text": text,
							"when": nextPredicted.Format(time.RFC3339),
						},
						Context: map[string]interface{}{
							"frequency": count,
							"confidence": minFloat(0.9, float64(count)/10.0),
						},
						CreatedAt: now,
						ExpiresAt: timePtr(nextPredicted),
					})
				}
			}
		}
	}

	return suggestions, nil
}

// 辅助函数
func extractKeywords(text string) []string {
	// 简单的关键词提取（实际应该使用NLP）
	words := strings.Fields(text)
	keywords := make([]string, 0)
	for _, word := range words {
		if len(word) > 1 {
			keywords = append(keywords, word)
		}
	}
	return keywords
}

func getNoteIDs(notes []models.Note) []uint {
	ids := make([]uint, 0, len(notes))
	for _, n := range notes {
		ids = append(ids, n.ID)
	}
	return ids
}

func getPeopleIDs(people []models.Person) []uint {
	ids := make([]uint, 0, len(people))
	for _, p := range people {
		ids = append(ids, p.ID)
	}
	return ids
}

func sortActiveSuggestions(suggestions []ActiveSuggestion) {
	// 按优先级排序
	for i := 0; i < len(suggestions); i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if suggestions[i].Priority < suggestions[j].Priority {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

