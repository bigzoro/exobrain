package service

import (
	"fmt"
	"html"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

type DigestRange string

const (
	DigestDaily  DigestRange = "daily"
	DigestWeekly DigestRange = "weekly"
)

type PromiseGroup struct {
	Title string
	Items []models.Promise
}

type DigestData struct {
	Today   []models.Promise
	Week    []models.Promise
	Overdue []models.Promise
	Future  []models.Promise
	NoDue   []models.Promise
}

func CollectPromiseDigest(now time.Time) (*DigestData, error) {
	d := &DigestData{}
	q := db.DB().Model(&models.Promise{}).Where("status = ?", "pending")
	var list []models.Promise
	_ = q.Order(db.OrderByDueAt()).Find(&list).Error

	today0 := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekEnd := today0.Add(7 * 24 * time.Hour)

	for _, p := range list {
		if p.DueAt == nil {
			d.NoDue = append(d.NoDue, p)
			continue
		}
		due0 := time.Date(p.DueAt.Year(), p.DueAt.Month(), p.DueAt.Day(), 0, 0, 0, 0, p.DueAt.Location())
		if due0.Before(today0) {
			d.Overdue = append(d.Overdue, p)
		} else if due0.Equal(today0) {
			d.Today = append(d.Today, p)
		} else if due0.After(today0) && !due0.After(weekEnd) {
			d.Week = append(d.Week, p)
		} else {
			d.Future = append(d.Future, p)
		}
	}
	return d, nil
}

func RenderDigestHTML(data *DigestData) string {
	var b strings.Builder
	sec := func(title string, items []models.Promise) {
		b.WriteString("<h3>" + html.EscapeString(title) + "</h3>")
		if len(items) == 0 {
			b.WriteString(`<p style="color:#999">（无）</p>`)
			return
		}
		b.WriteString("<ul>")
		for _, it := range items {
			due := ""
			if it.DueAt != nil {
				due = it.DueAt.Format("2006-01-02")
			} else {
				due = "未设截止"
			}
			b.WriteString(fmt.Sprintf("<li>%s <span style='color:#999'>(%s)</span></li>",
				html.EscapeString(it.Text), html.EscapeString(due)))
		}
		b.WriteString("</ul>")
	}
	b.WriteString("<h2>本期承诺概要</h2>")
	sec("今日到期", data.Today)
	sec("未来7天内", data.Week)
	sec("已逾期", data.Overdue)
	sec("未来", data.Future)
	sec("未设截止", data.NoDue)
	return b.String()
}
