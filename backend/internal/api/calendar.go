package api

import (
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func mountCalendar(g *gin.RouterGroup) {
	// 导出 ICS，需要 token
	g.GET("/calendar.ics", func(c *gin.Context) {
		token := strings.TrimSpace(c.Query("token"))
		if token == "" {
			c.String(401, "missing token")
			return
		}
		var s models.Setting
		_ = db.DB().Where("key = ?", "ics_token").First(&s).Error
		if strings.TrimSpace(s.Value) == "" || s.Value != token {
			c.String(403, "forbidden")
			return
		}
		buf, _ := service.GenerateICS(time.Now())
		c.Header("Content-Type", "text/calendar; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=exobrain.ics")
		c.String(200, string(buf))
	})
}
