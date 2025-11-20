package api

import (
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// 挂载传感器相关路由
func mountSensor(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/sensor/data", func(c *gin.Context) {
		handleSaveSensorData(c)
	})
	g.GET("/sensor/data", func(c *gin.Context) {
		handleGetSensorData(c)
	})
	g.GET("/sensor/stats", func(c *gin.Context) {
		handleGetSensorStats(c)
	})
}

// 保存传感器数据
func handleSaveSensorData(c *gin.Context) {
	var req struct {
		Type     string                 `json:"type" binding:"required"`     // step/health/environment
		Value    float64                `json:"value" binding:"required"`
		Unit     string                 `json:"unit"`
		Metadata map[string]interface{} `json:"metadata"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	data, err := service.SaveSensorData(req.Type, req.Value, req.Unit, req.Metadata)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(data))
}

// 获取传感器数据
func handleGetSensorData(c *gin.Context) {
	dataType := c.Query("type")
	if dataType == "" {
		c.JSON(400, resp.ERR("type is required"))
		return
	}

	days := 7
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 {
			days = parsed
		}
	}

	limit := 100
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	now := time.Now()
	startDate := now.AddDate(0, 0, -days)

	data, err := service.GetSensorData(dataType, startDate, now, limit)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(data))
}

// 获取传感器统计
func handleGetSensorStats(c *gin.Context) {
	dataType := c.Query("type")
	if dataType == "" {
		c.JSON(400, resp.ERR("type is required"))
		return
	}

	days := 7
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 {
			days = parsed
		}
	}

	stats, err := service.GetSensorStats(dataType, days)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(stats))
}

