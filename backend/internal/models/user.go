package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"size:64;uniqueIndex;not null"`
	Email     string    `json:"email" gorm:"size:128;uniqueIndex"`
	Password  string    `json:"-" gorm:"size:255;not null"` // 不返回给前端
	IsActive  bool      `json:"is_active" gorm:"default:1"`
	LastLogin *time.Time `json:"last_login"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate 创建前钩子
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.IsActive = true
	return nil
}

func AutoMigrateUser(db *gorm.DB) error {
	return db.AutoMigrate(&User{})
}

