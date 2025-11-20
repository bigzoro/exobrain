package service

import (
	"fmt"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// getReminderSuggestions 获取提醒建议
func getReminderSuggestions(now time.Time, duration time.Duration) ([]Suggestion, error) {
	var suggestions []Suggestion
	endTime := now.Add(duration)

	var reminders []models.Reminder
	if err := db.DB().Where("status = ? AND when_at BETWEEN ? AND ?", 
		"pending", now, endTime).
		Order("when_at ASC").
		Find(&reminders).Error; err != nil {
		return suggestions, err
	}

	for _, r := range reminders {
		hoursUntil := r.WhenAt.Sub(now).Hours()
		priority := 3
		if hoursUntil <= 1 {
			priority = 5
		} else if hoursUntil <= 6 {
			priority = 4
		}

		title := "即将到来的提醒"
		content := fmt.Sprintf("「%s」将在 %s 触发", r.Text, formatTimeUntil(r.WhenAt, now))

		suggestions = append(suggestions, Suggestion{
			Type:        "reminder",
			Priority:    priority,
			Title:       title,
			Content:     content,
			Action:      "view_reminder",
			ActionData:  map[string]interface{}{"reminder_id": r.ID, "text": r.Text},
			RelatedID:   &r.ID,
			RelatedType: "reminder",
			DueAt:       &r.WhenAt,
			CreatedAt:   now,
		})
	}

	return suggestions, nil
}

