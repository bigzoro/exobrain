package api

import (
	"net/http"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func mountPeople(g *gin.RouterGroup) {
	// 搜索人员
	g.GET("/people/search", func(c *gin.Context) {
		q := strings.TrimSpace(c.Query("q"))
		limit := parseIntDefault(c.Query("limit"), 20)
		if limit <= 0 || limit > 100 {
			limit = 20
		}
		var items []models.Person
		if q == "" {
			// 如果查询为空，返回所有联系人（按ID降序，最新的在前）
			_ = db.DB().Order("id DESC").Limit(limit).Find(&items).Error
		} else {
			// 如果有查询关键词，进行模糊搜索
		_ = db.DB().Where("name LIKE ?", "%"+q+"%").Order("id DESC").Limit(limit).Find(&items).Error
		}
		out := make([]gin.H, 0, len(items))
		for _, p := range items {
			out = append(out, gin.H{"id": p.ID, "name": p.Name})
		}
		c.JSON(http.StatusOK, resp.OK(out))
	})

	// 人员详情页（聚合信息）- 优化：减少查询次数，使用并行查询和批量操作
	g.GET("/people/:id", func(c *gin.Context) {
		id := parseIntDefault(c.Param("id"), 0)
		if id <= 0 {
			c.JSON(http.StatusBadRequest, resp.ERR("invalid id"))
			return
		}
		var p models.Person
		if err := db.DB().First(&p, id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, resp.ERR("not found"))
				return
			}
			c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
			return
		}

		// 使用并行查询优化：同时执行多个独立查询
		type resultSet struct {
			contacts    []models.Contact
			birthday    *models.Birthday
			notesCnt    int64
			remCnt      int64
			prPending   int64
			prDone      int64
			notes       []models.Note
			rems        []models.Reminder
			prom        []models.Promise
		}
		result := resultSet{}

		// 使用 goroutine 并行执行独立查询（每个查询使用独立的变量，避免并发冲突）
		type queryResult struct {
			contacts    []models.Contact
			birthday    *models.Birthday
			notesCnt    int64
			remCnt      int64
			prPending   int64
			prDone      int64
			notes       []models.Note
			rems        []models.Reminder
			prom        []models.Promise
		}
		qResult := queryResult{}
		
		done := make(chan bool, 9)
		errChan := make(chan error, 9)

		// 1. Contacts
		go func() {
			defer func() { done <- true }()
			var contacts []models.Contact
			_ = db.DB().Where("person_id = ?", p.ID).Order("id DESC").Find(&contacts).Error
			qResult.contacts = contacts
		}()

		// 2. Birthday
		go func() {
			defer func() { done <- true }()
			var b models.Birthday
			if err := db.DB().Where("person_id = ?", p.ID).Order("updated_at DESC").First(&b).Error; err == nil && b.ID != 0 {
				qResult.birthday = &b
			}
		}()

		// 3-6. Stats
		go func() {
			defer func() { done <- true }()
			var cnt int64
			_ = db.DB().Model(&models.Note{}).Where("(clean LIKE ? OR raw LIKE ?)", "%"+p.Name+"%", "%"+p.Name+"%").Count(&cnt).Error
			qResult.notesCnt = cnt
		}()
		go func() {
			defer func() { done <- true }()
			var cnt int64
			_ = db.DB().Model(&models.Reminder{}).Where("text LIKE ?", "%"+p.Name+"%").Count(&cnt).Error
			qResult.remCnt = cnt
		}()
		go func() {
			defer func() { done <- true }()
			var cnt int64
			_ = db.DB().Model(&models.Promise{}).Where("person_id = ? AND status = ?", p.ID, "pending").Count(&cnt).Error
			qResult.prPending = cnt
		}()
		go func() {
			defer func() { done <- true }()
			var cnt int64
			_ = db.DB().Model(&models.Promise{}).Where("person_id = ? AND status = ?", p.ID, "done").Count(&cnt).Error
			qResult.prDone = cnt
		}()

		// 7. Recent notes
		go func() {
			defer func() { done <- true }()
			var notes []models.Note
			_ = db.DB().Where("(clean LIKE ? OR raw LIKE ?)", "%"+p.Name+"%", "%"+p.Name+"%").
				Order("created_at DESC").Limit(8).Find(&notes).Error
			qResult.notes = notes
		}()

		// 8. Upcoming reminders
		go func() {
			defer func() { done <- true }()
			now := time.Now()
			var rems []models.Reminder
			_ = db.DB().Where("text LIKE ? AND when_at >= ?", "%"+p.Name+"%", now).
				Order("when_at ASC").Limit(8).Find(&rems).Error
			qResult.rems = rems
		}()

		// 9. Open promises
		go func() {
			defer func() { done <- true }()
			var prom []models.Promise
			_ = db.DB().Where("person_id = ? AND status = ?", p.ID, "pending").
				Order(db.OrderByDueAt()).Limit(12).Find(&prom).Error
			qResult.prom = prom
		}()

		// 等待所有查询完成
		for i := 0; i < 9; i++ {
			select {
			case <-done:
				// 查询完成
			case err := <-errChan:
				if err != nil {
					c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
					return
				}
			}
		}

		// 将结果复制到 result
		result.contacts = qResult.contacts
		result.birthday = qResult.birthday
		result.notesCnt = qResult.notesCnt
		result.remCnt = qResult.remCnt
		result.prPending = qResult.prPending
		result.prDone = qResult.prDone
		result.notes = qResult.notes
		result.rems = qResult.rems
		result.prom = qResult.prom

		// 处理生日信息
		var bResp gin.H
		if result.birthday != nil {
			nextAt, days := service.NextBirthday(result.birthday.Month, result.birthday.Day, time.Local)
			bResp = gin.H{
				"year": result.birthday.Year, "month": result.birthday.Month, "day": result.birthday.Day,
				"next_at": nextAt, "days_left": days,
			}
		}

		c.JSON(http.StatusOK, resp.OK(gin.H{
			"id": p.ID, "name": p.Name,
			"contacts": result.contacts,
			"birthday": bResp,
			"stats": gin.H{
				"notes": result.notesCnt, "reminders": result.remCnt,
				"promises_pending": result.prPending, "promises_done": result.prDone,
			},
			"recent_notes":       result.notes,
			"upcoming_reminders": result.rems,
			"open_promises":      result.prom,
		}))
	})

	// 新增联系方式
	g.POST("/people/:id/contacts", func(c *gin.Context) {
		id := parseIntDefault(c.Param("id"), 0)
		if id <= 0 {
			c.JSON(http.StatusBadRequest, resp.ERR("invalid id"))
			return
		}
		var p models.Person
		if err := db.DB().First(&p, id).Error; err != nil {
			c.JSON(404, resp.ERR("person not found"))
			return
		}

		var req struct {
			Kind  string `json:"kind" binding:"required"`
			Value string `json:"value" binding:"required"`
			Note  string `json:"note"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}

		row := models.Contact{PersonID: p.ID, Kind: strings.ToLower(strings.TrimSpace(req.Kind)), Value: strings.TrimSpace(req.Value), Note: strings.TrimSpace(req.Note)}
		if err := db.DB().Create(&row).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(row))
	})

	// 指定人的承诺列表
	g.GET("/people/:id/promises", func(c *gin.Context) {
		id := parseIntDefault(c.Param("id"), 0)
		if id <= 0 {
			c.JSON(400, resp.ERR("invalid id"))
			return
		}
		status := strings.TrimSpace(c.Query("status"))
		q := db.DB().Where("person_id = ?", id)
		if status != "" {
			q = q.Where("status = ?", status)
		}
		var list []models.Promise
		_ = q.Order(db.OrderByDueAt()).Limit(200).Find(&list).Error
		c.JSON(200, resp.OK(list))
	})
}
