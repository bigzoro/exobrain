package models

import (
	"time"

	"gorm.io/gorm"
)

// PushDevice 推送设备模型
type PushDevice struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Platform  string    `gorm:"size:20;not null" json:"platform"` // ios/android/web
	Token     string    `gorm:"size:512;not null;uniqueIndex" json:"token"` // FCM token / APNS token
	DeviceID  string    `gorm:"size:128;index" json:"device_id"` // 设备唯一标识
	AppVersion string   `gorm:"size:32" json:"app_version"` // 应用版本
	IsActive  bool      `gorm:"default:1;index" json:"is_active"` // 是否激活
	LastUsedAt *time.Time `json:"last_used_at"` // 最后使用时间
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PushNotification 推送通知记录
type PushNotification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	DeviceID  *uint     `gorm:"index" json:"device_id"` // 可选：指定设备，nil表示所有设备
	Title     string    `gorm:"size:255;not null" json:"title"`
	Body      string    `gorm:"type:text;not null" json:"body"`
	Data      string    `gorm:"type:text" json:"data"` // JSON格式的额外数据
	Priority  string    `gorm:"size:20;default:'normal'" json:"priority"` // normal/high
	Status    string    `gorm:"size:20;default:'pending'" json:"status"` // pending/sent/failed
	SentAt    *time.Time `json:"sent_at"`
	Error     string    `gorm:"type:text" json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// AutoMigratePush 迁移推送相关表
func AutoMigratePush(db *gorm.DB) error {
	return db.AutoMigrate(
		&PushDevice{},
		&PushNotification{},
	)
}

