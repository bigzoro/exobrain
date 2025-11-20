package models

import (
	"encoding/json"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// UserSuggestionPreference 用户建议偏好设置
type UserSuggestionPreference struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	UserID           uint            `json:"user_id" gorm:"uniqueIndex;not null"`
	WorkHoursStart   int             `json:"work_hours_start" gorm:"default:9"`   // 工作开始时间（小时，0-23）
	WorkHoursEnd     int             `json:"work_hours_end" gorm:"default:18"`   // 工作结束时间（小时，0-23）
	WorkDays         datatypes.JSON  `json:"work_days" gorm:"type:json"`          // 工作日数组 [1,2,3,4,5] 表示周一到周五
	NotificationPref string          `json:"notification_pref" gorm:"size:20;default:'normal'"` // quiet/normal/active
	PreferredTimes   datatypes.JSON  `json:"preferred_times" gorm:"type:json"`   // 偏好的时间段 [9,10,14,15] 表示这些小时
	ActiveDays       datatypes.JSON  `json:"active_days" gorm:"type:json"`        // 活跃的星期几 [0,1,2,3,4,5,6]
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// TableName 指定表名
func (UserSuggestionPreference) TableName() string {
	return "user_suggestion_preferences"
}

// BeforeCreate 创建前钩子，设置默认值
func (u *UserSuggestionPreference) BeforeCreate(tx *gorm.DB) error {
	if u.WorkHoursStart == 0 {
		u.WorkHoursStart = 9
	}
	if u.WorkHoursEnd == 0 {
		u.WorkHoursEnd = 18
	}
	if u.NotificationPref == "" {
		u.NotificationPref = "normal"
	}
	// 默认工作日：周一到周五
	if u.WorkDays == nil {
		workDays := []int{1, 2, 3, 4, 5} // 周一到周五
		workDaysJSON, _ := json.Marshal(workDays)
		u.WorkDays = datatypes.JSON(workDaysJSON)
	}
	return nil
}

// AutoMigrateSuggestionPreference 自动迁移建议偏好表
func AutoMigrateSuggestionPreference(db *gorm.DB) error {
	return db.AutoMigrate(&UserSuggestionPreference{})
}

