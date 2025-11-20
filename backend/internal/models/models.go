package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Note struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	Title  string `json:"title"  gorm:"size:255;index"`
	Raw    string `json:"raw"    gorm:"type:longtext"`
	Clean  string `json:"clean"  gorm:"type:longtext"`
	Source string `json:"source" gorm:"size:64;index"` // text/ocr/web/…
	URL    string `json:"url"    gorm:"size:512"`
	Author string `json:"author" gorm:"size:128"`

	Tags     datatypes.JSON `json:"tags"     gorm:"type:json"`
	Entities datatypes.JSON `json:"entities" gorm:"type:json"`
	
	// 文件夹/分类支持
	FolderID *uint  `json:"folder_id" gorm:"index"`
	Folder   *Folder `json:"folder,omitempty" gorm:"foreignKey:FolderID"`
	
	// 笔记状态
	IsArchived bool `json:"is_archived" gorm:"default:0;index"` // 是否归档
	IsPinned   bool `json:"is_pinned" gorm:"default:0;index"`   // 是否置顶

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Reminder struct {
	ID      uint       `json:"id" gorm:"primaryKey"`
	NoteID  *uint      `json:"note_id" gorm:"index"`
	WhenAt  time.Time  `json:"when" gorm:"column:when_at;index"`
	Text    string     `json:"text"    gorm:"size:512"`
	Channel string     `json:"channel" gorm:"size:32"`       // app/email/…
	Status  string     `json:"status"  gorm:"size:16;index"` // pending/done
	SentAt  *time.Time `json:"sent_at" gorm:"index"`         // 首次推送时间（用于防重复）

	// 重复提醒相关字段
	RepeatRule     string          `json:"repeat_rule" gorm:"size:32;index"`     // "daily", "weekly", "monthly", "yearly", "custom", "" (空表示不重复)
	RepeatConfig   datatypes.JSON  `json:"repeat_config" gorm:"type:json"`       // 自定义重复配置（如：每N天、每周几等）
	ParentID       *uint           `json:"parent_id" gorm:"index"`                // 父提醒ID（重复提醒的模板，第一个提醒的ParentID为nil）
	NextOccurrence *time.Time      `json:"next_occurrence" gorm:"index"`         // 下次触发时间（用于重复提醒）
	RepeatCount    int             `json:"repeat_count"`                         // 已重复次数
	RepeatUntil    *time.Time      `json:"repeat_until"`                          // 重复截止时间（可选）
	
	// 提前通知（单位：分钟）
	AdvanceMinutes int `json:"advance_minutes"` // 提前N分钟通知，0表示不提前

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

/******** 新增：人物与生日 ********/

// Person：按昵称/姓名唯一
type Person struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:64;uniqueIndex"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Birthday：一个人一条生日（Year 可空）
type Birthday struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	PersonID   uint      `json:"person_id" gorm:"index"`
	Year       *int      `json:"year"` // 可空
	Month      int       `json:"month"`
	Day        int       `json:"day"`
	SourceNote *uint     `json:"source_note_id" gorm:"index"`
	Confidence float32   `json:"confidence"` // 0~1
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Folder 文件夹/分类模型（支持多级分类）
type Folder struct {
	ID       uint    `json:"id" gorm:"primaryKey"`
	Name     string  `json:"name" gorm:"size:128;not null"`
	ParentID *uint   `json:"parent_id" gorm:"index"` // 父文件夹ID，nil表示根目录
	Parent   *Folder `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Path     string  `json:"path" gorm:"size:512;index"` // 路径，如 "/工作/项目A"
	Color    string  `json:"color" gorm:"size:16"`       // 文件夹颜色
	Icon     string  `json:"icon" gorm:"size:32"`        // 文件夹图标
	Order    int     `json:"order" gorm:"default:0"`     // 排序顺序
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NoteLink 笔记双向链接模型
type NoteLink struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	FromNoteID uint    `json:"from_note_id" gorm:"not null;index:idx_link_from"`
	ToNoteID   uint    `json:"to_note_id" gorm:"not null;index:idx_link_to"`
	FromNote   Note    `json:"from_note,omitempty" gorm:"foreignKey:FromNoteID"`
	ToNote     Note    `json:"to_note,omitempty" gorm:"foreignKey:ToNoteID"`
	Label     string   `json:"label" gorm:"size:128"` // 链接标签/描述
	CreatedAt time.Time `json:"created_at"`
}

func AutoMigrate(db *gorm.DB) error {
	// 用户表
	if err := AutoMigrateUser(db); err != nil {
		return err
	}
	// 基础表
	if err := db.AutoMigrate(&Note{}, &Reminder{}, &Person{}, &Birthday{}, &Edge{}, &Contact{}, Promise{}, &Setting{}, &Folder{}, &NoteLink{}); err != nil {
		return err
	}
	// 聊天相关
	if err := AutoMigrateChat(db); err != nil {
		return err
	}
	// 复习系统
	if err := AutoMigrateReview(db); err != nil {
		return err
	}
	// 模式识别系统
	if err := AutoMigratePattern(db); err != nil {
		return err
	}
	// 建议偏好系统
	if err := AutoMigrateSuggestionPreference(db); err != nil {
		return err
	}
	// 移动端专属功能模型
	if err := db.AutoMigrate(&Location{}, &LocationReminder{}, &SensorData{}); err != nil {
		return err
	}
	return nil
}
