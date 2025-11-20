package api

import (
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
)

type remindersPageResp struct {
	Items   []gin.H `json:"items"`
	Page    int     `json:"page"`
	Size    int     `json:"size"`
	Total   int64   `json:"total"`
	HasMore bool    `json:"has_more"`
}

func mountRemindersPage(g *gin.RouterGroup) {
	g.GET("/reminders/page", func(c *gin.Context) {
		page := parseIntDefault(c.Query("page"), 1)
		size := parseIntDefault(c.Query("size"), 20)
		if size <= 0 || size > 200 {
			size = 20
		}
		if page <= 0 {
			page = 1
		}
		q := strings.TrimSpace(c.Query("q"))
		status := strings.TrimSpace(c.Query("status")) // "", pending, done

		var from, to *time.Time
		if v := strings.TrimSpace(c.Query("from")); v != "" {
			if t, err := time.Parse("2006-01-02", v); err == nil {
				from = &t
			}
		}
		if v := strings.TrimSpace(c.Query("to")); v != "" {
			if t, err := time.Parse("2006-01-02", v); err == nil {
				t2 := t.Add(24*time.Hour - time.Nanosecond)
				to = &t2
			}
		}

		d := db.DB().Model(&models.Reminder{})
		if q != "" {
			like := "%" + q + "%"
			d = d.Where("text LIKE ?", like)
		}
		if status != "" {
			d = d.Where("status = ?", status)
		}
		if from != nil {
			d = d.Where("when_at >= ?", *from)
		}
		if to != nil {
			d = d.Where("when_at <= ?", *to)
		}

		var total int64
		_ = d.Count(&total).Error

		var rows []models.Reminder
		_ = d.Order("when_at DESC").
			Limit(size).
			Offset((page - 1) * size).
			Find(&rows).Error

		items := make([]gin.H, 0, len(rows))
		for _, r := range rows {
			items = append(items, gin.H{
				"id":      r.ID,
				"text":    r.Text,
				"when_at": r.WhenAt,
				"status":  r.Status,
			})
		}
		respObj := remindersPageResp{
			Items:   items,
			Page:    page,
			Size:    size,
			Total:   total,
			HasMore: int64(page*size) < total,
		}
		c.JSON(200, resp.OK(respObj))
	})
}
