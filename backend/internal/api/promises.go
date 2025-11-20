package api

import (
	"net/http"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"
	"exobrain/backend/internal/trigger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func mountPromises(g *gin.RouterGroup) {
	// 创建承诺
	g.POST("/promises", func(c *gin.Context) {
		var req struct {
			PersonID   uint       `json:"person_id" binding:"required"`
			AssigneeID *uint      `json:"assignee_id"`
			Text       string     `json:"text" binding:"required"`
			DueAt      *time.Time `json:"due_at"`
			Status     string     `json:"status"` // 默认 pending
			SourceNote *uint      `json:"source_note_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
			return
		}
		status := strings.ToLower(strings.TrimSpace(req.Status))
		if status == "" {
			status = "pending"
		}
		row := models.Promise{
			PersonID: req.PersonID, AssigneeID: req.AssigneeID,
			Text: strings.TrimSpace(req.Text), DueAt: req.DueAt,
			Status: status, SourceNote: req.SourceNote,
		}
		if err := db.DB().Create(&row).Error; err != nil {
			c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
			return
		}
		// 🔗 创建后联动提醒
		_ = service.EnsureReminderForPromise(db.DB(), &row)
		
		// 触发承诺创建事件
		_ = trigger.TriggerEvent("promise.created", map[string]interface{}{
			"promise_id": row.ID,
			"text":       row.Text,
			"person_id":  row.PersonID,
			"due_at":     row.DueAt,
			"status":     row.Status,
		})
		
		c.JSON(http.StatusOK, resp.OK(row))
	})

	// 列表（筛选）
	g.GET("/promises", func(c *gin.Context) {
		q := db.DB().Model(&models.Promise{})
		if v := strings.TrimSpace(c.Query("status")); v != "" {
			q = q.Where("status = ?", v)
		}
		if v := strings.TrimSpace(c.Query("person_id")); v != "" {
			q = q.Where("person_id = ?", v)
		}
		if v := strings.TrimSpace(c.Query("q")); v != "" {
			q = q.Where("text LIKE ?", "%"+v+"%")
		}
		// due 范围
		if v := strings.TrimSpace(c.Query("from")); v != "" {
			if t, err := time.Parse("2006-01-02", v); err == nil {
				q = q.Where("due_at >= ?", t)
			}
		}
		if v := strings.TrimSpace(c.Query("to")); v != "" {
			if t, err := time.Parse("2006-01-02", v); err == nil {
				t2 := t.Add(24*time.Hour - time.Nanosecond)
				q = q.Where("due_at <= ?", t2)
			}
		}
		var list []models.Promise
		_ = q.Order(db.OrderByDueAt()).Limit(500).Find(&list).Error
		c.JSON(http.StatusOK, resp.OK(list))
	})

	// 更新（状态/文本/截止）
	g.PATCH("/promises/:id", func(c *gin.Context) {
		id := parseIntDefault(c.Param("id"), 0)
		if id <= 0 {
			c.JSON(400, resp.ERR("invalid id"))
			return
		}
		var row models.Promise
		if err := db.DB().First(&row, id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(404, resp.ERR("not found"))
				return
			}
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		var req struct {
			Text   *string    `json:"text"`
			Status *string    `json:"status"`
			DueAt  *time.Time `json:"due_at"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}
		up := map[string]any{}
		if req.Text != nil {
			up["text"] = strings.TrimSpace(*req.Text)
		}
		if req.Status != nil {
			up["status"] = strings.ToLower(strings.TrimSpace(*req.Status))
		}
		if req.DueAt != nil {
			up["due_at"] = *req.DueAt
		}
		if len(up) != 0 {
			if err := db.DB().Model(&row).Updates(up).Error; err != nil {
				c.JSON(500, resp.ERR(err.Error()))
				return
			}
			_ = db.DB().First(&row, id).Error
		}
		// 🔗 同步提醒
		if req.Status != nil && strings.ToLower(*req.Status) != "pending" {
			_ = service.SyncReminderStatusByPromise(db.DB(), &row)
		} else {
			_ = service.EnsureReminderForPromise(db.DB(), &row)
		}
		c.JSON(200, resp.OK(row))
	})

	// 重新抽取（可指定 note_id，否则重跑最近 N 条）
	g.POST("/promises/rebuild", func(c *gin.Context) {
		noteID := parseIntDefault(c.Query("note_id"), 0)
		N := parseIntDefault(c.Query("limit"), 100)
		if N <= 0 || N > 1000 {
			N = 100
		}
		if noteID > 0 {
			var n models.Note
			if err := db.DB().First(&n, noteID).Error; err != nil {
				c.JSON(404, resp.ERR("note not found"))
				return
			}
			if err := service.ExtractAndCreatePromisesForNote(db.DB(), &n); err != nil {
				c.JSON(500, resp.ERR(err.Error()))
				return
			}
			c.JSON(200, resp.OK(gin.H{"rebuild": 1}))
			return
		}
		var notes []models.Note
		_ = db.DB().Order("id DESC").Limit(N).Find(&notes).Error
		cnt := 0
		for i := range notes {
			_ = service.ExtractAndCreatePromisesForNote(db.DB(), &notes[i])
			cnt++
		}
		c.JSON(200, resp.OK(gin.H{"rebuild": cnt}))
	})

	// 手动同步某个 Promise 的提醒
	g.POST("/promises/:id/sync-reminder", func(c *gin.Context) {
		id := parseIntDefault(c.Param("id"), 0)
		if id <= 0 {
			c.JSON(400, resp.ERR("invalid id"))
			return
		}
		var row models.Promise
		if err := db.DB().First(&row, id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(404, resp.ERR("not found"))
				return
			}
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		if strings.ToLower(row.Status) != "pending" {
			_ = service.SyncReminderStatusByPromise(db.DB(), &row)
		} else {
			_ = service.EnsureReminderForPromise(db.DB(), &row)
		}
		c.JSON(200, resp.OK(row))
	})

	// 概览（按时间分组）
	g.GET("/promises/overview", func(c *gin.Context) {
		now := time.Now()
		today0 := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		weekEnd := today0.Add(7 * 24 * time.Hour)

		type Out struct {
			Today   []models.Promise `json:"today"`
			Week    []models.Promise `json:"week"`
			Overdue []models.Promise `json:"overdue"`
			Future  []models.Promise `json:"future"`
			NoDue   []models.Promise `json:"nodue"`
		}
		out := Out{}
		var list []models.Promise
		_ = db.DB().Where("status = ?", "pending").Order(db.OrderByDueAt()).Find(&list).Error
		for _, p := range list {
			if p.DueAt == nil {
				out.NoDue = append(out.NoDue, p)
				continue
			}
			due0 := time.Date(p.DueAt.Year(), p.DueAt.Month(), p.DueAt.Day(), 0, 0, 0, 0, p.DueAt.Location())
			if due0.Before(today0) {
				out.Overdue = append(out.Overdue, p)
			} else if due0.Equal(today0) {
				out.Today = append(out.Today, p)
			} else if due0.After(today0) && !due0.After(weekEnd) {
				out.Week = append(out.Week, p)
			} else {
				out.Future = append(out.Future, p)
			}
		}
		c.JSON(200, resp.OK(out))
	})
}
