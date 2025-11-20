package service

import (
	"strings"
	"time"

	"exobrain/backend/internal/models"

	"gorm.io/gorm"
)

// EnsureReminderForPromise：当 Promise 有 due_at 且为 pending 时，保证存在一个 Reminder，并写回 reminder_id
func EnsureReminderForPromise(tx *gorm.DB, p *models.Promise) error {
	if tx == nil || p == nil {
		return nil
	}
	// 仅 pending 且有截止时间才需要提醒
	if strings.ToLower(p.Status) != "pending" || p.DueAt == nil {
		return nil
	}
	// 查已有 reminder
	var r models.Reminder
	if p.ReminderID != nil && *p.ReminderID != 0 {
		_ = tx.First(&r, *p.ReminderID).Error
	}
	// 标题内容
	text := p.Text
	if len([]rune(text)) > 120 {
		rs := []rune(text)
		text = string(rs[:120]) + "…"
	}
	text = "承诺到期：" + text

	// 目标时间（置为 09:00，避免 UI 混淆；也可直接用 due_at 的时分秒）
	when := time.Date(p.DueAt.Year(), p.DueAt.Month(), p.DueAt.Day(), 9, 0, 0, 0, p.DueAt.Location())

	if r.ID == 0 {
		// 创建
		r = models.Reminder{
			NoteID:  p.SourceNote,
			WhenAt:  when,
			Text:    text,
			Channel: "app",
			Status:  "pending",
		}
		if err := tx.Create(&r).Error; err != nil {
			return err
		}
		_ = tx.Model(p).Update("reminder_id", r.ID).Error
	} else {
		// 更新
		up := map[string]any{
			"when_at": when,
			"text":    text,
		}
		_ = tx.Model(&r).Updates(up).Error
	}
	return nil
}

// SyncReminderStatusByPromise：当 Promise 状态变为 done/canceled 时，同步关闭 Reminder
func SyncReminderStatusByPromise(tx *gorm.DB, p *models.Promise) error {
	if tx == nil || p == nil || p.ReminderID == nil || *p.ReminderID == 0 {
		return nil
	}
	status := strings.ToLower(p.Status)
	if status == "pending" {
		return nil
	}
	// done / canceled -> 直接完成提醒（保留原 sent_at）
	return tx.Model(&models.Reminder{}).Where("id = ?", *p.ReminderID).Updates(map[string]any{
		"status":  "done",
		"sent_at": gorm.Expr("sent_at"),
	}).Error
}
