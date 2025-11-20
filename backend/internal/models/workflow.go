package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Workflow 工作流定义
type Workflow struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"index" json:"user_id"`
	Name       string         `gorm:"size:255;not null" json:"name"`
	Description string        `gorm:"type:text" json:"description"`
	Definition  datatypes.JSON `gorm:"type:json;not null" json:"definition"`
	Enabled     bool           `gorm:"default:1" json:"enabled"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// WorkflowExecution 工作流执行记录
type WorkflowExecution struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	WorkflowID uint           `gorm:"index" json:"workflow_id"`
	Status     string         `gorm:"size:50;default:'pending'" json:"status"` // pending, running, success, failed
	StartedAt  time.Time      `json:"started_at"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
	Result     datatypes.JSON `gorm:"type:json" json:"result,omitempty"`
	Error      string         `gorm:"type:text" json:"error,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

// Trigger 触发器
type Trigger struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"index" json:"user_id"`
	Type       string         `gorm:"size:50;not null" json:"type"` // schedule, event, condition
	Config     datatypes.JSON `gorm:"type:json;not null" json:"config"`
	WorkflowID uint           `gorm:"index" json:"workflow_id"`
	Enabled    bool           `gorm:"default:1" json:"enabled"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// ToolConfig 工具配置（存储API密钥等）
type ToolConfig struct {
	ID       uint           `gorm:"primaryKey" json:"id"`
	UserID   uint           `gorm:"index" json:"user_id"`
	ToolName string         `gorm:"size:100;not null" json:"tool_name"`
	Config   datatypes.JSON `gorm:"type:json;not null" json:"config"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// Notification 通知模型
type Notification struct {
	ID       uint           `gorm:"primaryKey" json:"id"`
	UserID   uint           `gorm:"index" json:"user_id"`
	Title    string         `gorm:"size:255;not null" json:"title"`
	Body     string         `gorm:"type:text;not null" json:"body"`
	Priority string         `gorm:"size:32;default:'normal'" json:"priority"` // low, normal, high
	Data     string         `gorm:"type:text" json:"data,omitempty"`          // JSON格式的额外数据
	Status   string         `gorm:"size:32;default:'pending'" json:"status"` // pending, sent, failed
	SentAt   *time.Time     `json:"sent_at,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
}

// AutoMigrateWorkflow 迁移工作流相关表
func AutoMigrateWorkflow(db *gorm.DB) error {
	return db.AutoMigrate(
		&Workflow{},
		&WorkflowExecution{},
		&Trigger{},
		&ToolConfig{},
		&Notification{},
	)
}

