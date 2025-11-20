package api

import (
	"net/http"
	"strconv"
	"strings"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
)

// 批量查询人物（用于把 Promise 上的 person_id 显示成名字）
// GET /people/batch?ids=1,2,3
func mountPeopleExtra(g *gin.RouterGroup) {
	g.GET("/people/batch", func(c *gin.Context) {
		raw := strings.TrimSpace(c.Query("ids"))
		if raw == "" {
			c.JSON(http.StatusOK, resp.OK(gin.H{"list": []any{}, "map": gin.H{}}))
			return
		}
		var ids []uint
		for _, s := range strings.Split(raw, ",") {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			if v, err := strconv.ParseUint(s, 10, 64); err == nil && v > 0 {
				ids = append(ids, uint(v))
			}
		}
		if len(ids) == 0 {
			c.JSON(http.StatusOK, resp.OK(gin.H{"list": []any{}, "map": gin.H{}}))
			return
		}
		var people []models.Person
		_ = db.DB().Where("id IN ?", ids).Find(&people).Error
		nameMap := gin.H{}
		for _, p := range people {
			name := p.Name
			if strings.TrimSpace(name) == "" {
				name = "未命名"
			}
			nameMap[strconv.Itoa(int(p.ID))] = name
		}
		c.JSON(http.StatusOK, resp.OK(gin.H{"list": people, "map": nameMap}))
	})
}
