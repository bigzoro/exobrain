package models

import (
	"time"

	"gorm.io/gorm"
)

// ReviewCard 复习卡片
// 可以关联笔记、知识条目等，用于间隔重复复习
type ReviewCard struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"size:255;index"`
	Front     string    `json:"front" gorm:"type:text"`     // 正面（问题）
	Back      string    `json:"back" gorm:"type:longtext"`   // 背面（答案）
	
	// 关联源：可以是笔记、知识条目等
	SourceType string    `json:"source_type" gorm:"size:32;index"` // note/knowledge/custom
	SourceID   *uint     `json:"source_id" gorm:"index"`
	
	// 间隔重复参数（SM-2算法）
	EaseFactor    float64   `json:"ease_factor" gorm:"default:2.5"`     // 难度系数（默认2.5）
	Interval      int       `json:"interval" gorm:"default:1"`         // 当前间隔（天）
	Repetitions   int       `json:"repetitions" gorm:"default:0"`     // 复习次数
	NextReviewAt  time.Time `json:"next_review_at" gorm:"index"`     // 下次复习时间
	LastReviewAt  *time.Time `json:"last_review_at"`                  // 上次复习时间
	
	// 状态
	Status        string    `json:"status" gorm:"size:16;default:active;index"` // active/archived/suspended
	MasteryLevel  int       `json:"mastery_level" gorm:"default:0"`    // 掌握程度 0-5
	
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ReviewSession 复习会话
// 记录一次复习会话的统计信息
type ReviewSession struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	StartedAt time.Time `json:"started_at" gorm:"index"`
	EndedAt   *time.Time `json:"ended_at"`
	Duration  int       `json:"duration"` // 持续时间（秒）
	
	TotalCards    int `json:"total_cards"`    // 总卡片数
	ReviewedCards int `json:"reviewed_cards"` // 已复习卡片数
	NewCards      int `json:"new_cards"`      // 新卡片数
	ReviewCards   int `json:"review_cards"`   // 复习卡片数
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ReviewHistory 复习历史记录
// 记录每次卡片复习的详细结果
type ReviewHistory struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CardID    uint      `json:"card_id" gorm:"index"`
	SessionID *uint     `json:"session_id" gorm:"index"`
	
	Quality   int       `json:"quality" gorm:"index"` // 复习质量 0-5（0=完全忘记，5=完全掌握）
	OldEF     float64   `json:"old_ef"`               // 复习前的EaseFactor
	NewEF     float64   `json:"new_ef"`               // 复习后的EaseFactor
	OldInterval int     `json:"old_interval"`         // 复习前的间隔
	NewInterval int     `json:"new_interval"`         // 复习后的间隔
	
	ReviewTime time.Time `json:"review_time" gorm:"index"`
	CreatedAt  time.Time `json:"created_at"`
}

func AutoMigrateReview(db *gorm.DB) error {
	return db.AutoMigrate(&ReviewCard{}, &ReviewSession{}, &ReviewHistory{})
}

