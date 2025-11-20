package service

import (
	"bytes"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"fmt"
	"strings"
	"time"
)

// GenerateICS 导出 pending 的承诺与提醒为 ICS（单向订阅）
func GenerateICS(now time.Time) ([]byte, error) {
	var promises []models.Promise
	_ = db.DB().Where("status = ? AND due_at IS NOT NULL", "pending").Find(&promises).Error

	var reminders []models.Reminder
	_ = db.DB().Where("status = ? AND when_at IS NOT NULL", "pending").Find(&reminders).Error

	var buf bytes.Buffer
	w := func(s string) { buf.WriteString(s + "\r\n") }

	w("BEGIN:VCALENDAR")
	w("VERSION:2.0")
	w("PRODID:-//exobrain//calendar//CN")
	w("CALSCALE:GREGORIAN")
	w("METHOD:PUBLISH")

	// Promises as events
	for _, p := range promises {
		dt := p.DueAt.In(time.UTC).Format("20060102T150405Z")
		summary := trunc("承诺到期："+p.Text, 120)
		w("BEGIN:VEVENT")
		w("UID:promise-" + fmt.Sprint(p.ID) + "@exobrain")
		w("DTSTAMP:" + now.In(time.UTC).Format("20060102T150405Z"))
		w("DTSTART:" + dt)
		w("DTEND:" + dt)
		w("SUMMARY:" + escapeICS(summary))
		w("END:VEVENT")
	}

	// Reminders as events
	for _, r := range reminders {
		dt := r.WhenAt.In(time.UTC).Format("20060102T150405Z")
		summary := trunc("提醒："+r.Text, 120)
		w("BEGIN:VEVENT")
		w("UID:reminder-" + fmt.Sprint(r.ID) + "@exobrain")
		w("DTSTAMP:" + now.In(time.UTC).Format("20060102T150405Z"))
		w("DTSTART:" + dt)
		w("DTEND:" + dt)
		w("SUMMARY:" + escapeICS(summary))
		w("END:VEVENT")
	}

	w("END:VCALENDAR")
	return buf.Bytes(), nil
}

func trunc(s string, n int) string {
	rs := []rune(strings.TrimSpace(s))
	if len(rs) <= n {
		return string(rs)
	}
	return string(rs[:n]) + "…"
}

func escapeICS(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}
