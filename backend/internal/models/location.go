package models

import (
	"time"
)

// Location 位置信息
type Location struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Latitude   float64   `gorm:"not null" json:"latitude"`         // 纬度
	Longitude  float64   `gorm:"not null" json:"longitude"`        // 经度
	Address    string    `gorm:"type:varchar(500)" json:"address"` // 地址
	Name       string    `gorm:"type:varchar(200)" json:"name"`    // 位置名称
	NoteID     *uint     `json:"note_id,omitempty"`                // 关联笔记ID
	ReminderID *uint     `json:"reminder_id,omitempty"`            // 关联提醒ID
	PersonID   *uint     `json:"person_id,omitempty"`              // 关联联系人ID
	Radius     float64   `gorm:"default:100" json:"radius"`        // 触发半径（米）
	Type       string    `gorm:"type:varchar(50)" json:"type"`     // 类型：reminder/note/suggestion
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Location) TableName() string {
	return "locations"
}

// SensorData 传感器数据
type SensorData struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Type       string    `gorm:"type:varchar(50);not null" json:"type"` // step/health/environment
	Value      float64   `gorm:"not null" json:"value"`                 // 数值
	Unit       string    `gorm:"type:varchar(20)" json:"unit"`          // 单位
	Metadata   string    `gorm:"type:text" json:"metadata"`             // 元数据（JSON）
	RecordedAt time.Time `gorm:"not null" json:"recorded_at"`           // 记录时间
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// TableName 指定表名
func (SensorData) TableName() string {
	return "sensor_data"
}

// LocationReminder 位置提醒
type LocationReminder struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	ReminderID  uint       `gorm:"not null" json:"reminder_id"`    // 关联提醒ID
	LocationID  uint       `gorm:"not null" json:"location_id"`    // 关联位置ID
	Triggered   bool       `gorm:"default:false" json:"triggered"` // 是否已触发
	TriggeredAt *time.Time `json:"triggered_at,omitempty"`         // 触发时间
	Reminder    *Reminder  `json:"reminder,omitempty" gorm:"foreignKey:ReminderID"` // 关联提醒
	Location    *Location  `json:"location,omitempty" gorm:"foreignKey:LocationID"`   // 关联位置
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName 指定表名
func (LocationReminder) TableName() string {
	return "location_reminders"
}
