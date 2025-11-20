package service

import (
	"encoding/json"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// WorkHours 工作时间配置
type WorkHours struct {
	StartHour int   `json:"start_hour"` // 工作开始时间（小时，0-23）
	EndHour   int   `json:"end_hour"`   // 工作结束时间（小时，0-23）
	Days      []int `json:"days"`       // 工作日（0=周日, 1=周一, ..., 6=周六）
}

// UserPrefs 用户偏好
type UserPrefs struct {
	WorkHours        WorkHours `json:"work_hours"`         // 工作时间
	PreferredTimes   []int     `json:"preferred_times"`    // 偏好的时间段（小时）
	ActiveDays       []int     `json:"active_days"`        // 活跃的星期几
	NotificationPref string    `json:"notification_pref"` // 通知偏好（quiet/normal/active）
}

// ContextInfo 上下文信息
type ContextInfo struct {
	CurrentTime      time.Time   `json:"current_time"`       // 当前时间
	DayOfWeek        int         `json:"day_of_week"`         // 星期几（0=周日）
	HourOfDay        int         `json:"hour_of_day"`         // 小时（0-23）
	RecentNotes      int         `json:"recent_notes"`       // 最近24小时笔记数
	RecentReminders  int         `json:"recent_reminders"`    // 最近24小时提醒数
	RecentPromises   int         `json:"recent_promises"`     // 最近24小时承诺数
	ActiveProjects   []string    `json:"active_projects"`     // 活跃项目列表（从笔记中提取）
	LastActivity     *time.Time  `json:"last_activity"`      // 最后活动时间
	UserPreferences  UserPrefs   `json:"user_preferences"`   // 用户偏好
}

// BuildContextForUser 为指定用户构建上下文信息
func BuildContextForUser(userID uint) (ContextInfo, error) {
	now := time.Now()
	ctx := ContextInfo{
		CurrentTime:     now,
		DayOfWeek:       int(now.Weekday()),
		HourOfDay:       now.Hour(),
		ActiveProjects:  []string{},
		UserPreferences: getDefaultUserPrefs(),
	}

	// 1. 加载用户偏好
	prefs, err := GetUserSuggestionPreferences(userID)
	if err == nil {
		ctx.UserPreferences = prefs
	}

	// 2. 统计最近24小时的活动
	twentyFourHoursAgo := now.Add(-24 * time.Hour)
	
	// 最近24小时的笔记数
	var recentNotesCount int64
	db.DB().Model(&models.Note{}).
		Where("created_at >= ?", twentyFourHoursAgo).
		Count(&recentNotesCount)
	ctx.RecentNotes = int(recentNotesCount)

	// 最近24小时的提醒数
	var recentRemindersCount int64
	db.DB().Model(&models.Reminder{}).
		Where("created_at >= ?", twentyFourHoursAgo).
		Count(&recentRemindersCount)
	ctx.RecentReminders = int(recentRemindersCount)

	// 最近24小时的承诺数
	var recentPromisesCount int64
	db.DB().Model(&models.Promise{}).
		Where("created_at >= ?", twentyFourHoursAgo).
		Count(&recentPromisesCount)
	ctx.RecentPromises = int(recentPromisesCount)

	// 3. 获取最后活动时间（最近一条笔记、提醒或承诺的时间）
	lastActivity, err := db.GetLastActivityTime(
		db.DB(),
		&models.Note{},
		&models.Reminder{},
		&models.Promise{},
	)
	if err != nil {
		// 记录错误但不中断流程
		_ = err
	}

	if lastActivity != nil && !lastActivity.IsZero() {
		ctx.LastActivity = lastActivity
	}

	// 4. 提取活跃项目（从最近7天的笔记标题中提取关键词）
	weekAgo := now.AddDate(0, 0, -7)
	var recentNotes []models.Note
	db.DB().Where("created_at >= ?", weekAgo).
		Order("created_at DESC").
		Limit(50).
		Find(&recentNotes)

	// 简单的项目提取：从标题中提取可能的项目名称
	// 这里使用简单的启发式方法，后续可以改进
	projectMap := make(map[string]bool)
	for _, note := range recentNotes {
		if note.Title != "" {
			// 提取可能的项目关键词（长度2-10个字符）
			title := []rune(note.Title)
			if len(title) >= 2 && len(title) <= 10 {
				projectMap[string(title)] = true
			}
		}
	}

	// 限制项目数量
	ctx.ActiveProjects = make([]string, 0, len(projectMap))
	count := 0
	for project := range projectMap {
		if count >= 10 { // 最多10个项目
			break
		}
		ctx.ActiveProjects = append(ctx.ActiveProjects, project)
		count++
	}

	return ctx, nil
}

// GetUserSuggestionPreferences 获取用户建议偏好
func GetUserSuggestionPreferences(userID uint) (UserPrefs, error) {
	var pref models.UserSuggestionPreference
	err := db.DB().Where("user_id = ?", userID).First(&pref).Error
	
	if err != nil {
		// 如果不存在（record not found），返回默认值，不记录错误
		// 这是正常情况，用户可能还没有设置偏好
		return getDefaultUserPrefs(), nil
	}

	// 解析JSON字段
	workDays := []int{1, 2, 3, 4, 5} // 默认周一到周五
	if pref.WorkDays != nil && len(pref.WorkDays) > 0 {
		json.Unmarshal(pref.WorkDays, &workDays)
	}

	preferredTimes := []int{}
	if pref.PreferredTimes != nil && len(pref.PreferredTimes) > 0 {
		json.Unmarshal(pref.PreferredTimes, &preferredTimes)
	}

	activeDays := []int{0, 1, 2, 3, 4, 5, 6} // 默认所有天
	if pref.ActiveDays != nil && len(pref.ActiveDays) > 0 {
		json.Unmarshal(pref.ActiveDays, &activeDays)
	}

	return UserPrefs{
		WorkHours: WorkHours{
			StartHour: pref.WorkHoursStart,
			EndHour:   pref.WorkHoursEnd,
			Days:      workDays,
		},
		PreferredTimes:   preferredTimes,
		ActiveDays:       activeDays,
		NotificationPref: pref.NotificationPref,
	}, nil
}

// SaveUserSuggestionPreferences 保存用户建议偏好
func SaveUserSuggestionPreferences(userID uint, prefs UserPrefs) error {
	// 序列化JSON字段
	workDaysJSON, _ := json.Marshal(prefs.WorkHours.Days)
	preferredTimesJSON, _ := json.Marshal(prefs.PreferredTimes)
	activeDaysJSON, _ := json.Marshal(prefs.ActiveDays)

	pref := models.UserSuggestionPreference{
		UserID:           userID,
		WorkHoursStart:   prefs.WorkHours.StartHour,
		WorkHoursEnd:     prefs.WorkHours.EndHour,
		WorkDays:         workDaysJSON,
		PreferredTimes:   preferredTimesJSON,
		ActiveDays:       activeDaysJSON,
		NotificationPref: prefs.NotificationPref,
	}

	// 使用 FirstOrCreate 或 Save
	var existing models.UserSuggestionPreference
	err := db.DB().Where("user_id = ?", userID).First(&existing).Error
	
	if err != nil {
		// 不存在，创建
		return db.DB().Create(&pref).Error
	} else {
		// 存在，更新
		updates := map[string]interface{}{
			"work_hours_start":  prefs.WorkHours.StartHour,
			"work_hours_end":    prefs.WorkHours.EndHour,
			"work_days":         workDaysJSON,
			"preferred_times":   preferredTimesJSON,
			"active_days":       activeDaysJSON,
			"notification_pref": prefs.NotificationPref,
			"updated_at":        time.Now(),
		}
		return db.DB().Model(&existing).Updates(updates).Error
	}
}

// getDefaultUserPrefs 获取默认用户偏好
func getDefaultUserPrefs() UserPrefs {
	return UserPrefs{
		WorkHours: WorkHours{
			StartHour: 9,
			EndHour:   18,
			Days:      []int{1, 2, 3, 4, 5}, // 周一到周五
		},
		PreferredTimes:   []int{9, 10, 14, 15}, // 默认偏好上午和下午
		ActiveDays:       []int{0, 1, 2, 3, 4, 5, 6}, // 所有天都活跃
		NotificationPref: "normal",
	}
}

// IsWorkday 判断是否是工作日
func IsWorkday(dayOfWeek int, workHours WorkHours) bool {
	for _, day := range workHours.Days {
		if day == dayOfWeek {
			return true
		}
	}
	return false
}

// IsWorkTime 判断是否是工作时间
func IsWorkTime(hour int, workHours WorkHours) bool {
	return hour >= workHours.StartHour && hour < workHours.EndHour
}

