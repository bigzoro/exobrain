package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Pattern 识别的模式
type Pattern struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Type        string         `json:"type" gorm:"size:32;index"`        // meeting/time/workday/learning/social/periodic/topic/custom
	Name        string         `json:"name" gorm:"size:128"`             // 模式名称
	Description string         `json:"description" gorm:"type:text"`     // 模式描述
	Confidence  float64        `json:"confidence"`                      // 置信度 0-1
	Frequency   int            `json:"frequency"`                        // 出现频率
	LastSeen    time.Time      `json:"last_seen" gorm:"index"`          // 最后出现时间
	Metadata    datatypes.JSON `json:"metadata" gorm:"type:json"`       // 模式元数据（关键词、阈值等）
	IsActive    bool           `json:"is_active" gorm:"default:1"`       // 是否激活
	IsCustom    bool           `json:"is_custom" gorm:"default:0"`      // 是否用户自定义
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// PatternFeedback 模式反馈（用于学习用户偏好）
type PatternFeedback struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	PatternID uint      `json:"pattern_id" gorm:"index"`
	IsUseful  bool      `json:"is_useful"`      // 是否有用
	IsIgnored bool      `json:"is_ignored"`     // 是否忽略
	Comment   string    `json:"comment" gorm:"type:text"` // 用户评论
	CreatedAt time.Time `json:"created_at"`
}

// PatternPrediction 模式预测
type PatternPrediction struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	PatternID   uint      `json:"pattern_id" gorm:"index"`
	PredictedAt time.Time `json:"predicted_at" gorm:"index"` // 预测的时间
	Confidence  float64   `json:"confidence"`                // 预测置信度
	ActualOccurred bool   `json:"actual_occurred"`           // 是否实际发生
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func AutoMigratePattern(db *gorm.DB) error {
	return db.AutoMigrate(&Pattern{}, &PatternFeedback{}, &PatternPrediction{})
}

