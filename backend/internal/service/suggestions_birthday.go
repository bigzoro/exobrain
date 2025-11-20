package service

import (
	"fmt"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// getBirthdaySuggestions 获取生日建议
func getBirthdaySuggestions(now time.Time, daysAhead int) ([]Suggestion, error) {
	var suggestions []Suggestion
	endDate := now.AddDate(0, 0, daysAhead)

	var birthdays []models.Birthday
	if err := db.DB().Find(&birthdays).Error; err != nil {
		return suggestions, err
	}

	for _, b := range birthdays {
		// 获取 Person
		var person models.Person
		if err := db.DB().First(&person, b.PersonID).Error; err != nil {
			// 如果 Person 不存在，跳过这条生日记录
			// 这是正常情况，可能 Person 已被删除
			continue
		}

		// 计算今年的生日日期
		thisYear := now.Year()
		birthdayThisYear := time.Date(thisYear, time.Month(b.Month), b.Day, 0, 0, 0, 0, now.Location())
		
		// 如果今年的生日已过，计算明年的
		if birthdayThisYear.Before(now) {
			birthdayThisYear = birthdayThisYear.AddDate(1, 0, 0)
		}

		// 检查是否在未来几天内
		if birthdayThisYear.After(now) && birthdayThisYear.Before(endDate) || birthdayThisYear.Equal(now) {
			daysUntil := int(birthdayThisYear.Sub(now).Hours() / 24)
			priority := 5
			if daysUntil > 3 {
				priority = 4
			}

			title := fmt.Sprintf("%s的生日", person.Name)
			content := fmt.Sprintf("%s的生日还有 %d 天", person.Name, daysUntil)
			if daysUntil == 0 {
				content = fmt.Sprintf("今天是%s的生日！", person.Name)
				priority = 5
			}

			suggestions = append(suggestions, Suggestion{
				Type:        "birthday",
				Priority:    priority,
				Title:       title,
				Content:     content,
				Action:      "view_person",
				ActionData:  map[string]interface{}{"person_id": person.ID, "person_name": person.Name},
				RelatedID:   &person.ID,
				RelatedType: "person",
				DueAt:       &birthdayThisYear,
				CreatedAt:   now,
			})
		}
	}

	return suggestions, nil
}

