package service

import (
	"fmt"
	"math"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// LocationService 位置服务
type LocationService struct{}

// CalculateDistance 计算两点之间的距离（米）
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371000 // 地球半径（米）

	// 转换为弧度
	lat1Rad := lat1 * math.Pi / 180
	lon1Rad := lon1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	lon2Rad := lon2 * math.Pi / 180

	// Haversine公式
	dlat := lat2Rad - lat1Rad
	dlon := lon2Rad - lon1Rad

	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dlon/2)*math.Sin(dlon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

// CheckLocationReminders 检查位置提醒
func CheckLocationReminders(currentLat, currentLon float64) ([]models.LocationReminder, error) {
	var locationReminders []models.LocationReminder
	var triggered []models.LocationReminder

	// 查找所有未触发的位置提醒，且关联的提醒状态为pending
	db.DB().Where("triggered = ?", false).
		Preload("Reminder", "status = ?", "pending").
		Preload("Location").
		Find(&locationReminders)

	for _, lr := range locationReminders {
		if lr.Location == nil || lr.Reminder == nil {
			continue
		}

		// 计算距离
		distance := CalculateDistance(
			currentLat, currentLon,
			lr.Location.Latitude, lr.Location.Longitude,
		)

		// 如果在触发半径内
		if distance <= lr.Location.Radius {
			now := time.Now()
			lr.Triggered = true
			lr.TriggeredAt = &now
			db.DB().Save(&lr)

			// 触发提醒推送事件
			triggerReminderNotification(lr)

			triggered = append(triggered, lr)
		}
	}

	return triggered, nil
}

// triggerReminderNotification 触发提醒通知
func triggerReminderNotification(lr models.LocationReminder) {
	// 这里可以触发推送通知
	// 例如：调用推送服务发送通知
	// 或者触发工作流事件
	if lr.Reminder != nil {
		// 标记提醒为已发送（但不改变状态）
		now := time.Now()
		if lr.Reminder.SentAt == nil {
			db.DB().Model(lr.Reminder).Update("sent_at", now)
		}
	}
}

// CreateLocationReminder 创建位置提醒
func CreateLocationReminder(reminderID uint, locationID uint) (*models.LocationReminder, error) {
	lr := &models.LocationReminder{
		ReminderID: reminderID,
		LocationID: locationID,
		Triggered:  false,
	}

	if err := db.DB().Create(lr).Error; err != nil {
		return nil, err
	}

	return lr, nil
}

// SaveLocation 保存位置信息
func SaveLocation(lat, lon float64, address, name string, locationType string, relatedID *uint) (*models.Location, error) {
	location := &models.Location{
		Latitude:  lat,
		Longitude: lon,
		Address:   address,
		Name:      name,
		Type:      locationType,
		Radius:    100, // 默认100米
	}

	switch locationType {
	case "note":
		location.NoteID = relatedID
	case "reminder":
		location.ReminderID = relatedID
	case "person":
		location.PersonID = relatedID
	}

	if err := db.DB().Create(location).Error; err != nil {
		return nil, err
	}

	return location, nil
}

// GetLocationSuggestions 获取位置相关建议
func GetLocationSuggestions(lat, lon float64, radius float64) ([]LocationSuggestion, error) {
	var suggestions []LocationSuggestion

	// 查找附近的位置
	var locations []models.Location
	db.DB().Find(&locations)

	for _, loc := range locations {
		distance := CalculateDistance(lat, lon, loc.Latitude, loc.Longitude)
		if distance <= radius {
			suggestion := LocationSuggestion{
				Location:  loc,
				Distance:  distance,
				Type:      loc.Type,
			}

			// 根据类型添加建议内容
			switch loc.Type {
			case "note":
				if loc.NoteID != nil {
					var note models.Note
					if db.DB().First(&note, *loc.NoteID).Error == nil {
						suggestion.Title = fmt.Sprintf("附近有笔记：%s", note.Title)
						suggestion.Content = fmt.Sprintf("距离 %.0f 米", distance)
						suggestion.ItemID = note.ID
						suggestion.ItemType = "note"
					}
				}
			case "reminder":
				if loc.ReminderID != nil {
					var reminder models.Reminder
					if db.DB().First(&reminder, *loc.ReminderID).Error == nil {
						suggestion.Title = fmt.Sprintf("附近有提醒：%s", reminder.Text)
						suggestion.Content = fmt.Sprintf("距离 %.0f 米", distance)
						suggestion.ItemID = reminder.ID
						suggestion.ItemType = "reminder"
					}
				}
			case "person":
				if loc.PersonID != nil {
					var person models.Person
					if db.DB().First(&person, *loc.PersonID).Error == nil {
						suggestion.Title = fmt.Sprintf("附近有联系人：%s", person.Name)
						suggestion.Content = fmt.Sprintf("距离 %.0f 米", distance)
						suggestion.ItemID = person.ID
						suggestion.ItemType = "person"
					}
				}
			}

			suggestions = append(suggestions, suggestion)
		}
	}

	return suggestions, nil
}

// LocationSuggestion 位置建议
type LocationSuggestion struct {
	Location  models.Location `json:"location"`
	Distance  float64         `json:"distance"`  // 距离（米）
	Type      string          `json:"type"`       // 类型
	Title     string          `json:"title"`      // 建议标题
	Content   string          `json:"content"`   // 建议内容
	ItemID    uint            `json:"item_id"`    // 关联项ID
	ItemType  string          `json:"item_type"` // 关联项类型
}

