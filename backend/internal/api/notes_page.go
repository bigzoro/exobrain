package api

import (
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
)

type notesPageResp struct {
	Items   []gin.H `json:"items"`
	Page    int     `json:"page"`
	Size    int     `json:"size"`
	Total   int64   `json:"total"`
	HasMore bool    `json:"has_more"`
}

func mountNotesPage(g *gin.RouterGroup) {
	g.GET("/notes/page", func(c *gin.Context) {
		// params
		page := parseIntDefault(c.Query("page"), 1)
		size := parseIntDefault(c.Query("size"), 20)
		if size <= 0 || size > 200 {
			size = 20
		}
		if page <= 0 {
			page = 1
		}
		q := strings.TrimSpace(c.Query("q"))

		var from, to *time.Time
		if v := strings.TrimSpace(c.Query("from")); v != "" {
			if t, err := time.Parse("2006-01-02", v); err == nil {
				from = &t
			}
		}
		if v := strings.TrimSpace(c.Query("to")); v != "" {
			if t, err := time.Parse("2006-01-02", v); err == nil {
				// include the whole day
				t2 := t.Add(24*time.Hour - time.Nanosecond)
				to = &t2
			}
		}

		d := db.DB().Model(&models.Note{})
		if q != "" {
			like := "%" + q + "%"
			d = d.Where("(title LIKE ? OR raw LIKE ? OR clean LIKE ?)", like, like, like)
		}
		if from != nil {
			d = d.Where("created_at >= ?", *from)
		}
		if to != nil {
			d = d.Where("created_at <= ?", *to)
		}

		var total int64
		_ = d.Count(&total).Error

		var rows []models.Note
		// 使用Preload预加载Folder，避免N+1查询问题
		_ = d.Preload("Folder").
			Order("created_at DESC").
			Limit(size).
			Offset((page - 1) * size).
			Find(&rows).Error

		items := make([]gin.H, 0, len(rows))
		for _, n := range rows {
			items = append(items, gin.H{
				"id":         n.ID,
				"title":      n.Title,
				"snippet":    snippetShort(firstNonEmpty(n.Clean, n.Raw), 120),
				"created_at": n.CreatedAt,
			})
		}
		respObj := notesPageResp{
			Items:   items,
			Page:    page,
			Size:    size,
			Total:   total,
			HasMore: int64(page*size) < total,
		}
		c.JSON(200, resp.OK(respObj))
	})
}

func snippetShort(s string, n int) string {
	s = strings.TrimSpace(s)
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n]) + "…"
}
