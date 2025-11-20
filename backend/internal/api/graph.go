package api

import (
	"net/http"
	"strconv"
	"strings"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type edgeReq struct {
	FromType string  `json:"from_type" binding:"required"`
	FromID   uint    `json:"from_id"   binding:"required"`
	ToType   string  `json:"to_type"   binding:"required"`
	ToID     uint    `json:"to_id"     binding:"required"`
	Label    string  `json:"label"     binding:"required"`
	Weight   float64 `json:"weight"`
}

func mountGraph(g *gin.RouterGroup) {
	// 手动加边
	g.POST("/graph/edge", func(c *gin.Context) {
		var req edgeReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
			return
		}
		if err := service.EnsureEdge(req.FromType, req.FromID, req.ToType, req.ToID, req.Label, req.Weight); err != nil {
			c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
			return
		}
		c.JSON(http.StatusOK, resp.OK(gin.H{
			"from_type": req.FromType, "from_id": req.FromID,
			"to_type": req.ToType, "to_id": req.ToID,
			"label": req.Label, "weight": req.Weight,
		}))
	})

	// Ego 网络
	g.GET("/graph/ego", func(c *gin.Context) {
		typ := strings.TrimSpace(c.Query("type"))
		idStr := c.Query("id")
		if typ == "" || idStr == "" {
			c.JSON(http.StatusBadRequest, resp.ERR("type and id are required"))
			return
		}
		id64, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id64 == 0 {
			c.JSON(http.StatusBadRequest, resp.ERR("invalid id"))
			return
		}
		depth := 2
		if v := strings.TrimSpace(c.Query("depth")); v != "" {
			if d, e := strconv.Atoi(v); e == nil && d >= 1 && d <= 6 {
				depth = d
			}
		}
		limit := 800
		if v := strings.TrimSpace(c.Query("limit")); v != "" {
			if L, e := strconv.Atoi(v); e == nil && L > 0 && L <= 5000 {
				limit = L
			}
		}
		nodes, edges, err := service.EgoNetwork(typ, uint(id64), depth, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
			return
		}
		c.JSON(http.StatusOK, resp.OK(gin.H{
			"nodes": nodes,
			"edges": edges,
		}))
	})

	// 精确查人：/graph/person?name=张三
	g.GET("/graph/person", func(c *gin.Context) {
		name := strings.TrimSpace(c.Query("name"))
		if name == "" {
			c.JSON(http.StatusBadRequest, resp.ERR("name is empty"))
			return
		}
		var row models.Person
		if err := db.DB().Where("name = ?", name).First(&row).Error; err != nil || row.ID == 0 {
			c.JSON(http.StatusNotFound, resp.ERR("not found"))
			return
		}
		c.JSON(http.StatusOK, resp.OK(gin.H{"id": row.ID, "name": row.Name}))
	})

	// 模糊找人：/graph/search_person?q=小红&limit=10
	g.GET("/graph/search_person", func(c *gin.Context) {
		q := strings.TrimSpace(c.Query("q"))
		limit := 10
		if v := strings.TrimSpace(c.Query("limit")); v != "" {
			if L, e := strconv.Atoi(v); e == nil && L > 0 && L <= 100 {
				limit = L
			}
		}
		if q == "" {
			c.JSON(http.StatusOK, resp.OK([]any{}))
			return
		}
		var items []models.Person
		_ = db.DB().Where("name LIKE ?", "%"+q+"%").Order("id DESC").Limit(limit).Find(&items).Error
		out := make([]gin.H, 0, len(items))
		for _, p := range items {
			out = append(out, gin.H{"id": p.ID, "name": p.Name})
		}
		c.JSON(http.StatusOK, resp.OK(out))
	})
}
