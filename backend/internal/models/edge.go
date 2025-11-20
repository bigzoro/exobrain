package models

import (
	"time"

	"gorm.io/gorm"
)

// Edge：通用图谱边（from -> to）
type Edge struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	FromType  string    `json:"from_type" gorm:"size:16;not null;index:idx_edge_from;uniqueIndex:uniq_edge"`
	FromID    uint      `json:"from_id" gorm:"not null;index:idx_edge_from;uniqueIndex:uniq_edge"`
	ToType    string    `json:"to_type" gorm:"size:16;not null;index:idx_edge_to;uniqueIndex:uniq_edge"`
	ToID      uint      `json:"to_id" gorm:"not null;index:idx_edge_to;uniqueIndex:uniq_edge"`
	Label     string    `json:"label" gorm:"size:32;not null;index;uniqueIndex:uniq_edge"`
	Weight    float64   `json:"weight" gorm:"not null;default:1"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func AutoMigrateGraph(db *gorm.DB) error {
	return db.AutoMigrate(&Person{}, &Edge{})
}
