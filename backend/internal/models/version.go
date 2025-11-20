package models

import (
	"time"

	"gorm.io/gorm"
)

// NoteVersion 笔记版本历史
type NoteVersion struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	NoteID    uint      `json:"note_id" gorm:"index"`
	Title     string    `json:"title" gorm:"size:255"`
	Raw       string    `json:"raw" gorm:"type:longtext"`
	Source    string    `json:"source" gorm:"size:64"`
	URL       string    `json:"url" gorm:"size:512"`
	Author    string    `json:"author" gorm:"size:128"`
	CreatedAt time.Time `json:"created_at"`
}

func AutoMigrateVersion(db *gorm.DB) error {
	return db.AutoMigrate(&NoteVersion{})
}

