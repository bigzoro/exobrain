package api

import (
	"encoding/json"
	"strconv"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func mountPattern(g *gin.RouterGroup) {
	// 获取所有模式
	g.GET("/patterns", func(c *gin.Context) {
		var patterns []models.Pattern
		if err := db.DB().Where("is_active = ?", true).
			Order("frequency DESC").
			Find(&patterns).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(patterns))
	})

	// 获取模式预测
	g.GET("/patterns/predictions", func(c *gin.Context) {
		daysStr := c.DefaultQuery("days", "7")
		days, err := strconv.Atoi(daysStr)
		if err != nil || days <= 0 {
			days = 7
		}
		if days > 30 {
			days = 30
		}

		predictions, err := service.PredictPatterns(days)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(predictions))
	})

	// 生成预测
	g.POST("/patterns/generate-predictions", func(c *gin.Context) {
		var req struct {
			DaysAhead int `json:"days_ahead"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			req.DaysAhead = 7
		}
		if req.DaysAhead <= 0 || req.DaysAhead > 30 {
			req.DaysAhead = 7
		}

		predictions, err := service.GeneratePredictions(req.DaysAhead)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(map[string]interface{}{
			"count":       len(predictions),
			"predictions": predictions,
		}))
	})

	// 记录模式实际发生
	g.POST("/patterns/:id/occurred", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			c.JSON(400, resp.ERR("invalid pattern id"))
			return
		}

		var req struct {
			Occurred bool `json:"occurred"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}

		if err := service.RecordPatternOccurrence(uint(id), req.Occurred); err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(true))
	})

	// 获取模式准确率
	g.GET("/patterns/:id/accuracy", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			c.JSON(400, resp.ERR("invalid pattern id"))
			return
		}

		accuracy, err := service.GetPatternAccuracy(uint(id))
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(map[string]interface{}{
			"accuracy": accuracy,
		}))
	})

	// 创建自定义模式
	g.POST("/patterns", func(c *gin.Context) {
		var req struct {
			Type        string                 `json:"type" binding:"required"`
			Name        string                 `json:"name" binding:"required"`
			Description string                 `json:"description"`
			Keywords    []string               `json:"keywords"`
			Metadata    map[string]interface{} `json:"metadata"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}

		metadata := req.Metadata
		if metadata == nil {
			metadata = make(map[string]interface{})
		}
		if len(req.Keywords) > 0 {
			metadata["keywords"] = req.Keywords
		}

		if err := service.SavePattern(req.Type, req.Name, req.Description, 0.5, 0, metadata); err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(true))
	})

	// 更新模式
	g.PATCH("/patterns/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			c.JSON(400, resp.ERR("invalid pattern id"))
			return
		}

		var req struct {
			IsActive    *bool                  `json:"is_active"`
			Description *string                `json:"description"`
			Metadata    map[string]interface{} `json:"metadata"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}

		var pattern models.Pattern
		if err := db.DB().First(&pattern, id).Error; err != nil {
			c.JSON(404, resp.ERR("pattern not found"))
			return
		}

		updates := make(map[string]interface{})
		if req.IsActive != nil {
			updates["is_active"] = *req.IsActive
		}
		if req.Description != nil {
			updates["description"] = *req.Description
		}
		if req.Metadata != nil {
			metadataJSON, _ := json.Marshal(req.Metadata)
			updates["metadata"] = metadataJSON
		}

		if err := db.DB().Model(&pattern).Updates(updates).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(pattern))
	})

	// 删除模式
	g.DELETE("/patterns/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			c.JSON(400, resp.ERR("invalid pattern id"))
			return
		}

		if err := db.DB().Delete(&models.Pattern{}, id).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(true))
	})
}

