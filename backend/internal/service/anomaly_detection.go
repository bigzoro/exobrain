package service

import (
	"fmt"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// Anomaly 异常
type Anomaly struct {
	Type        string                 `json:"type"`         // reminder/interaction/note
	Severity    string                 `json:"severity"`    // low/medium/high
	Title       string                 `json:"title"`       // 异常标题
	Description string                 `json:"description"` // 异常描述
	ItemID      *uint                  `json:"item_id,omitempty"` // 关联项ID
	ItemType    string                 `json:"item_type,omitempty"` // 关联项类型
	Metadata    map[string]interface{} `json:"metadata"`    // 元数据
	DetectedAt  time.Time              `json:"detected_at"` // 检测时间
}

// DetectAnomalies 检测异常
func DetectAnomalies() ([]Anomaly, error) {
	var anomalies []Anomaly
	now := time.Now()

	// 1. 检测异常提醒
	reminderAnomalies, _ := detectReminderAnomalies(now)
	anomalies = append(anomalies, reminderAnomalies...)

	// 2. 检测异常互动
	interactionAnomalies, _ := detectInteractionAnomalies(now)
	anomalies = append(anomalies, interactionAnomalies...)

	// 3. 检测异常笔记
	noteAnomalies, _ := detectNoteAnomalies(now)
	anomalies = append(anomalies, noteAnomalies...)

	return anomalies, nil
}

// detectReminderAnomalies 检测异常提醒
func detectReminderAnomalies(now time.Time) ([]Anomaly, error) {
	var anomalies []Anomaly

	// 检测未按时完成的提醒
	var overdueReminders []models.Reminder
	db.DB().Where("when_at < ? AND status != ?", now, "done").
		Order("when_at DESC").Limit(20).Find(&overdueReminders)

	for _, reminder := range overdueReminders {
		daysOverdue := int(now.Sub(reminder.WhenAt).Hours() / 24)
		severity := "low"
		if daysOverdue > 7 {
			severity = "high"
		} else if daysOverdue > 3 {
			severity = "medium"
		}

		anomalies = append(anomalies, Anomaly{
			Type:        "reminder",
			Severity:    severity,
			Title:       "未按时完成的提醒",
			Description: fmt.Sprintf("提醒「%s」已逾期 %d 天", reminder.Text, daysOverdue),
			ItemID:      &reminder.ID,
			ItemType:    "reminder",
			Metadata: map[string]interface{}{
				"reminder_text": reminder.Text,
				"when_at":       reminder.WhenAt,
				"days_overdue":  daysOverdue,
			},
			DetectedAt: now,
		})
	}

	// 检测大量未完成的提醒
	var pendingCount int64
	db.DB().Model(&models.Reminder{}).Where("status = ?", "pending").Count(&pendingCount)
	if pendingCount > 20 {
		anomalies = append(anomalies, Anomaly{
			Type:        "reminder",
			Severity:    "medium",
			Title:       "待处理提醒过多",
			Description: fmt.Sprintf("当前有 %d 个待处理的提醒，建议及时处理", pendingCount),
			Metadata: map[string]interface{}{
				"pending_count": pendingCount,
			},
			DetectedAt: now,
		})
	}

	return anomalies, nil
}

// detectInteractionAnomalies 检测异常互动
func detectInteractionAnomalies(now time.Time) ([]Anomaly, error) {
	var anomalies []Anomaly

	// 检测长时间未互动的联系人
	var people []models.Person
	db.DB().Order("updated_at ASC").Limit(50).Find(&people)

	for _, person := range people {
		daysSinceUpdate := int(now.Sub(person.UpdatedAt).Hours() / 24)
		
		// 如果超过30天未更新，且之前有互动记录
		if daysSinceUpdate > 30 {
			// 检查是否有相关笔记
			var noteCount int64
			db.DB().Model(&models.Note{}).
				Where("(clean LIKE ? OR raw LIKE ?) AND created_at < ?", "%"+person.Name+"%", "%"+person.Name+"%", person.UpdatedAt).
				Count(&noteCount)

			if noteCount > 0 {
				severity := "low"
				if daysSinceUpdate > 90 {
					severity = "high"
				} else if daysSinceUpdate > 60 {
					severity = "medium"
				}

				anomalies = append(anomalies, Anomaly{
					Type:        "interaction",
					Severity:    severity,
					Title:       "长时间未互动",
					Description: fmt.Sprintf("联系人「%s」已 %d 天未互动", person.Name, daysSinceUpdate),
					ItemID:      &person.ID,
					ItemType:    "person",
					Metadata: map[string]interface{}{
						"person_name":      person.Name,
						"days_since_update": daysSinceUpdate,
						"last_update":      person.UpdatedAt,
					},
					DetectedAt: now,
				})
			}
		}
	}

	return anomalies, nil
}

// detectNoteAnomalies 检测异常笔记
func detectNoteAnomalies(now time.Time) ([]Anomaly, error) {
	var anomalies []Anomaly

	// 检测笔记创建突然增加或减少
	// 比较最近7天和之前7天的笔记数量
	weekAgo := now.AddDate(0, 0, -7)
	twoWeeksAgo := now.AddDate(0, 0, -14)

	var recentCount int64
	var previousCount int64
	db.DB().Model(&models.Note{}).
		Where("created_at >= ? AND created_at < ?", weekAgo, now).
		Count(&recentCount)
	db.DB().Model(&models.Note{}).
		Where("created_at >= ? AND created_at < ?", twoWeeksAgo, weekAgo).
		Count(&previousCount)

	if previousCount > 0 {
		changeRate := (float64(recentCount) - float64(previousCount)) / float64(previousCount) * 100
		
		// 如果变化超过50%，认为是异常
		if changeRate > 50 || changeRate < -50 {
			severity := "medium"
			if changeRate > 100 || changeRate < -80 {
				severity = "high"
			}

			trend := "增加"
			if changeRate < 0 {
				trend = "减少"
			}

			anomalies = append(anomalies, Anomaly{
				Type:        "note",
				Severity:    severity,
				Title:       "笔记创建异常",
				Description: fmt.Sprintf("最近7天笔记数量较之前7天%s了 %.1f%%", trend, abs(changeRate)),
				Metadata: map[string]interface{}{
					"recent_count":    recentCount,
					"previous_count":  previousCount,
					"change_rate":     changeRate,
					"trend":           trend,
				},
				DetectedAt: now,
			})
		}
	}

	// 检测长期未更新的笔记
	var oldNotes []models.Note
	threeMonthsAgo := now.AddDate(0, -3, 0)
	db.DB().Where("updated_at < ?", threeMonthsAgo).
		Order("updated_at ASC").Limit(10).Find(&oldNotes)

	if len(oldNotes) > 5 {
		anomalies = append(anomalies, Anomaly{
			Type:        "note",
			Severity:    "low",
			Title:       "长期未更新的笔记",
			Description: fmt.Sprintf("有 %d 条笔记超过3个月未更新，建议回顾", len(oldNotes)),
			Metadata: map[string]interface{}{
				"old_notes_count": len(oldNotes),
			},
			DetectedAt: now,
		})
	}

	return anomalies, nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

