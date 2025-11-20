package models

import "time"

type Contact struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	PersonID  uint      `json:"person_id" gorm:"index"`
	Kind      string    `json:"kind" gorm:"size:32;index"`   // phone, email, wechat, other
	Value     string    `json:"value" gorm:"size:255;index"` // 可检索
	Note      string    `json:"note" gorm:"size:255"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Promise struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	PersonID   uint       `json:"person_id" gorm:"index"`   // 相关人（向谁承诺/谁承诺给你）
	AssigneeID *uint      `json:"assignee_id" gorm:"index"` // 承担者（可选）
	Text       string     `json:"text" gorm:"type:text"`
	DueAt      *time.Time `json:"due_at" gorm:"index"`
	Status     string     `json:"status" gorm:"size:16;index"` // pending, done, canceled
	SourceNote *uint      `json:"source_note_id" gorm:"index"`
	ReminderID *uint      `json:"reminder_id" gorm:"index"`       // 关联的提醒（自动联动）
	TextHash   string     `json:"text_hash" gorm:"size:64;index"` // 幂等指纹（抽取用）
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
