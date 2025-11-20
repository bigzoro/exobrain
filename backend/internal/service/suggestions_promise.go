package service

import (
	"fmt"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// getPromiseSuggestions 获取承诺建议
func getPromiseSuggestions(now time.Time, daysAhead int) ([]Suggestion, error) {
	var suggestions []Suggestion
	endDate := now.AddDate(0, 0, daysAhead)

	var promises []models.Promise
	if err := db.DB().Where("status = ? AND due_at IS NOT NULL AND due_at BETWEEN ? AND ?", 
		"pending", now, endDate).
		Order("due_at ASC").
		Find(&promises).Error; err != nil {
		return suggestions, err
	}

	for _, p := range promises {
		if p.DueAt == nil {
			continue
		}

		daysUntil := int(p.DueAt.Sub(now).Hours() / 24)
		priority := 4
		if daysUntil <= 1 {
			priority = 5
		} else if daysUntil <= 2 {
			priority = 4
		} else {
			priority = 3
		}

		title := "承诺即将到期"
		content := fmt.Sprintf("「%s」还有 %d 天到期", p.Text, daysUntil)
		if daysUntil == 0 {
			content = fmt.Sprintf("「%s」今天到期", p.Text)
			priority = 5
		}

		actionData := map[string]interface{}{
			"promise_id": p.ID,
			"text":       p.Text,
		}
		if p.PersonID > 0 {
			actionData["person_id"] = p.PersonID
		}

		suggestions = append(suggestions, Suggestion{
			Type:        "promise",
			Priority:    priority,
			Title:       title,
			Content:     content,
			Action:      "view_promise",
			ActionData:  actionData,
			RelatedID:   &p.ID,
			RelatedType: "promise",
			DueAt:       p.DueAt,
			CreatedAt:   now,
		})
	}

	return suggestions, nil
}

