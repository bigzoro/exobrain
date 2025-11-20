// backend/internal/api/knowledge.go
package api

import (
	"net/http"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func mountKnowledge(r *gin.RouterGroup) {
	// 复习：某天的摘要（没有就现生成并持久化）
	r.GET("/knowledge/daily", func(c *gin.Context) {
		dayStr := c.Query("date")
		var day time.Time
		var err error
		if dayStr == "" {
			day = time.Now()
		} else {
			day, err = time.Parse("2006-01-02", dayStr)
			if err != nil {
				c.JSON(400, resp.ERR("invalid date, want YYYY-MM-DD"))
				return
			}
		}
		sum, err := service.GenerateDailySummary(day)
		if err != nil {
			c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(sum))
	})

	// 列出已保存的摘要（最近 N 条）
	r.GET("/knowledge/summaries", func(c *gin.Context) {
		var sums []models.KnowledgeSummary
		if err := db.DB().Order("start DESC").Limit(100).Find(&sums).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(sums))
	})

	// 关键字检索知识条目（notes + knowledge）
	r.GET("/knowledge/search", func(c *gin.Context) {
		q := c.Query("q")
		if q == "" {
			c.JSON(400, resp.ERR("missing q"))
			return
		}
		ctxs, _ := service.BuildContext(q, 8)
		c.JSON(200, resp.OK(gin.H{"contexts": ctxs}))
	})
}
