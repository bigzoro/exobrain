package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// 会话
type ChatThread struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"size:120"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 消息
type ChatMessage struct {
	ID        uint              `json:"id" gorm:"primaryKey"`
	ThreadID  uint              `json:"thread_id" gorm:"index"`
	Role      string            `json:"role" gorm:"size:16;index"` // user/assistant/system
	Content   string            `json:"content" gorm:"type:longtext"`
	Items     datatypes.JSONMap `json:"items,omitempty" gorm:"type:json"`
	// 编辑相关
	EditedAt  *time.Time        `json:"edited_at,omitempty"`        // 最后编辑时间
	EditCount int               `json:"edit_count" gorm:"default:0"` // 编辑次数
	IsDeleted bool              `json:"is_deleted" gorm:"default:0;index"` // 软删除标记
	DeletedAt *time.Time        `json:"deleted_at,omitempty" gorm:"index"` // 删除时间
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// 可选：由聊天抽取出的“承诺建议”
type PromiseSuggestion struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	ThreadID   uint       `json:"thread_id" gorm:"index"`
	MessageID  uint       `json:"message_id" gorm:"index"`
	PersonID   *uint      `json:"person_id" gorm:"index"`
	Text       string     `json:"text" gorm:"type:text"`
	DueAt      *time.Time `json:"due_at"`
	Confidence int        `json:"confidence"`            // 0-100
	Status     string     `json:"status" gorm:"size:16"` // open/accepted/dismissed
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func AutoMigrateChat(db *gorm.DB) error {
	return db.AutoMigrate(&ChatThread{}, &ChatMessage{}, &PromiseSuggestion{})
}
