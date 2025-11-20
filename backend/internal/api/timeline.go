package api

import (
	"sort"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
)

type timelineItem struct {
	Type    string    `json:"type"` // note / reminder
	ID      uint      `json:"id"`
	Title   string    `json:"title"`
	Snippet string    `json:"snippet"`
	When    time.Time `json:"when"` // note=CreatedAt, reminder=WhenAt
}

func mountTimeline(g *gin.RouterGroup) {
	g.GET("/timeline", func(c *gin.Context) {
		// 时间范围：默认 [今天-3天, 明天 23:59:59]
		now := time.Now()
		start := time.Date(now.Year(), now.Month(), now.Day()-3, 0, 0, 0, 0, now.Location())
		end := time.Date(now.Year(), now.Month(), now.Day()+1, 23, 59, 59, int(time.Second-time.Nanosecond), now.Location())

		if v := strings.TrimSpace(c.Query("start")); v != "" {
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				start = t
			}
		}
		if v := strings.TrimSpace(c.Query("end")); v != "" {
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				end = t
			}
		}

		typesQ := strings.TrimSpace(c.Query("types")) // e.g. "note,reminder"
		wantNote, wantRem := true, true
		if typesQ != "" {
			wantNote, wantRem = false, false
			fs := strings.Split(typesQ, ",")
			for _, f := range fs {
				f = strings.TrimSpace(strings.ToLower(f))
				if f == "note" {
					wantNote = true
				}
				if f == "reminder" {
					wantRem = true
				}
			}
		}

		q := strings.TrimSpace(c.Query("q"))
		like := ""
		if q != "" {
			like = "%" + q + "%"
		}

		var items []timelineItem

		if wantNote {
			var list []models.Note
			d := db.DB().Model(&models.Note{}).
				Where("created_at >= ? AND created_at <= ?", start, end).
				Order("created_at DESC").
				Limit(200)
			if like != "" {
				d = d.Where("(title LIKE ? OR raw LIKE ? OR clean LIKE ?)", like, like, like)
			}
			_ = d.Find(&list).Error
			for _, it := range list {
				items = append(items, timelineItem{
					Type:    "note",
					ID:      it.ID,
					Title:   it.Title,
					Snippet: smallSnippet(firstNonEmpty(it.Clean, it.Raw), 80),
					When:    it.CreatedAt,
				})
			}
		}

		if wantRem {
			var list []models.Reminder
			d := db.DB().Model(&models.Reminder{}).
				Where("when_at >= ? AND when_at <= ?", start, end).
				Order("when_at DESC").
				Limit(200)
			if like != "" {
				d = d.Where("text LIKE ?", like)
			}
			_ = d.Find(&list).Error
			for _, it := range list {
				title := it.Text
				items = append(items, timelineItem{
					Type:    "reminder",
					ID:      it.ID,
					Title:   title,
					Snippet: smallSnippet(title, 80),
					When:    it.WhenAt,
				})
			}
		}

		sort.Slice(items, func(i, j int) bool { return items[i].When.After(items[j].When) })

		// 返回
		out := struct {
			Items []timelineItem    `json:"items"`
			Range map[string]string `json:"range"`
		}{
			Items: items,
			Range: map[string]string{
				"start": start.Format(time.RFC3339),
				"end":   end.Format(time.RFC3339),
			},
		}
		c.JSON(200, resp.OK(out))
	})
}

func smallSnippet(s string, n int) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "…"
}
