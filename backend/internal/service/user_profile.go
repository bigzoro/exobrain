package service

import (
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// WorkloadInfo 工作负载信息
type WorkloadInfo struct {
	CurrentLoad float64 `json:"current_load"` // 当前负载（0-1）
	AverageLoad float64 `json:"average_load"` // 平均负载
	PeakHours   []int   `json:"peak_hours"`   // 高峰时段
}

// UserProfile 用户画像
type UserProfile struct {
	UserID           uint                   `json:"user_id"`
	Preferences      UserPrefs              `json:"preferences"`
	ActivityPatterns map[string]interface{} `json:"activity_patterns"` // 活动模式
	Interests        []string               `json:"interests"`        // 兴趣（从笔记中提取）
	Workload         WorkloadInfo           `json:"workload"`         // 工作负载
	AvgNotesPerDay   float64                `json:"avg_notes_per_day"` // 平均每天笔记数
	AvgRemindersPerDay float64              `json:"avg_reminders_per_day"` // 平均每天提醒数
	MostActiveHour   int                    `json:"most_active_hour"`   // 最活跃的小时
	MostActiveDay    int                    `json:"most_active_day"`    // 最活跃的星期几
}

// BuildUserProfile 构建用户画像
func BuildUserProfile(userID uint) (UserProfile, error) {
	profile := UserProfile{
		UserID:           userID,
		ActivityPatterns: make(map[string]interface{}),
		Interests:        []string{},
	}

	// 1. 加载用户偏好
	prefs, err := GetUserSuggestionPreferences(userID)
	if err == nil {
		profile.Preferences = prefs
	} else {
		profile.Preferences = getDefaultUserPrefs()
	}

	// 2. 分析活动模式（最近30天）
	now := time.Now()
	monthAgo := now.AddDate(0, 0, -30)

	// 统计笔记
	var notes []models.Note
	db.DB().Where("created_at >= ?", monthAgo).
		Order("created_at DESC").
		Find(&notes)

	// 统计提醒
	var reminders []models.Reminder
	db.DB().Where("created_at >= ?", monthAgo).
		Find(&reminders)

	// 计算平均每天笔记数
	days := 30.0
	if len(notes) > 0 {
		profile.AvgNotesPerDay = float64(len(notes)) / days
	}

	// 计算平均每天提醒数
	if len(reminders) > 0 {
		profile.AvgRemindersPerDay = float64(len(reminders)) / days
	}

	// 3. 分析最活跃的时间段
	hourCounts := make(map[int]int)
	dayCounts := make(map[int]int)

	for _, note := range notes {
		hour := note.CreatedAt.Hour()
		day := int(note.CreatedAt.Weekday())
		hourCounts[hour]++
		dayCounts[day]++
	}

	// 找出最活跃的小时
	maxHourCount := 0
	for hour, count := range hourCounts {
		if count > maxHourCount {
			maxHourCount = count
			profile.MostActiveHour = hour
		}
	}

	// 找出最活跃的星期几
	maxDayCount := 0
	for day, count := range dayCounts {
		if count > maxDayCount {
			maxDayCount = count
			profile.MostActiveDay = day
		}
	}

	// 4. 提取兴趣（从笔记标题和内容中提取关键词）
	interestsMap := make(map[string]int)
	interestKeywords := []string{
		"学习", "阅读", "读书", "课程", "教程", "编程", "代码", "技术",
		"运动", "健身", "跑步", "锻炼", "瑜伽", "游泳",
		"旅行", "旅游", "出行", "游玩",
		"音乐", "电影", "游戏", "娱乐",
		"工作", "项目", "会议", "任务",
		"健康", "饮食", "睡眠", "医疗",
		"投资", "理财", "股票", "基金",
	}

	for _, note := range notes {
		text := note.Title + " " + note.Raw
		for _, keyword := range interestKeywords {
			if strings.Contains(text, keyword) {
				interestsMap[keyword]++
			}
		}
	}

	// 提取出现频率最高的兴趣（至少出现3次）
	profile.Interests = []string{}
	for interest, count := range interestsMap {
		if count >= 3 {
			profile.Interests = append(profile.Interests, interest)
		}
	}

	// 5. 计算工作负载
	workload := calculateWorkload(notes, reminders, monthAgo, now)
	profile.Workload = workload

	// 6. 活动模式
	profile.ActivityPatterns = map[string]interface{}{
		"avg_notes_per_day":    profile.AvgNotesPerDay,
		"avg_reminders_per_day": profile.AvgRemindersPerDay,
		"most_active_hour":     profile.MostActiveHour,
		"most_active_day":      profile.MostActiveDay,
		"total_notes_30d":      len(notes),
		"total_reminders_30d":  len(reminders),
	}

	return profile, nil
}

// calculateWorkload 计算工作负载
func calculateWorkload(notes []models.Note, reminders []models.Reminder, startDate, endDate time.Time) WorkloadInfo {
	workload := WorkloadInfo{
		PeakHours: []int{},
	}

	// 计算平均负载（基于最近7天）
	weekAgo := endDate.AddDate(0, 0, -7)
	var weekNotes []models.Note
	var weekReminders []models.Reminder

	for _, note := range notes {
		if note.CreatedAt.After(weekAgo) {
			weekNotes = append(weekNotes, note)
		}
	}

	for _, reminder := range reminders {
		if reminder.CreatedAt.After(weekAgo) {
			weekReminders = append(weekReminders, reminder)
		}
	}

	// 计算平均负载（笔记数 + 提醒数）
	avgLoad := float64(len(weekNotes)+len(weekReminders)) / 7.0
	workload.AverageLoad = avgLoad / 10.0 // 归一化到0-1（假设每天最多10个活动）

	// 计算当前负载（最近3天）
	threeDaysAgo := endDate.AddDate(0, 0, -3)
	var recentNotes []models.Note
	var recentReminders []models.Reminder

	for _, note := range notes {
		if note.CreatedAt.After(threeDaysAgo) {
			recentNotes = append(recentNotes, note)
		}
	}

	for _, reminder := range reminders {
		if reminder.CreatedAt.After(threeDaysAgo) {
			recentReminders = append(recentReminders, reminder)
		}
	}

	currentLoad := float64(len(recentNotes)+len(recentReminders)) / 3.0
	workload.CurrentLoad = currentLoad / 10.0 // 归一化到0-1

	// 找出高峰时段（活动最多的3个小时）
	hourCounts := make(map[int]int)
	for _, note := range weekNotes {
		hour := note.CreatedAt.Hour()
		hourCounts[hour]++
	}

	// 排序找出前3个高峰时段
	type hourCount struct {
		hour  int
		count int
	}
	hours := make([]hourCount, 0, len(hourCounts))
	for hour, count := range hourCounts {
		hours = append(hours, hourCount{hour, count})
	}

	// 简单排序（找出前3个）
	for i := 0; i < len(hours) && i < 3; i++ {
		maxIdx := i
		for j := i + 1; j < len(hours); j++ {
			if hours[j].count > hours[maxIdx].count {
				maxIdx = j
			}
		}
		hours[i], hours[maxIdx] = hours[maxIdx], hours[i]
		if hours[i].count > 0 {
			workload.PeakHours = append(workload.PeakHours, hours[i].hour)
		}
	}

	return workload
}


