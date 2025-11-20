package api

import (
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 挂载数据分析路由
func mountAnalytics(g *gin.RouterGroup, cfg *config.Config) {
	g.GET("/analytics/time-usage", func(c *gin.Context) {
		handleTimeUsageAnalysis(c)
	})
	g.GET("/analytics/trends", func(c *gin.Context) {
		handleTrendAnalysis(c)
	})
	g.GET("/analytics/anomalies", func(c *gin.Context) {
		handleAnomalyDetection(c)
	})
}

// 时间使用分析
func handleTimeUsageAnalysis(c *gin.Context) {
	period := c.DefaultQuery("period", "week")
	days := 7
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 {
			days = parsed
		}
	}

	analysis, err := service.AnalyzeTimeUsage(period, days)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(analysis))
}

// 趋势分析
func handleTrendAnalysis(c *gin.Context) {
	trendType := c.DefaultQuery("type", "note")
	period := c.DefaultQuery("period", "day")
	days := 30
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 {
			days = parsed
		}
	}

	analysis, err := service.AnalyzeTrend(trendType, period, days)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(analysis))
}

// 异常检测
func handleAnomalyDetection(c *gin.Context) {
	anomalies, err := service.DetectAnomalies()
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(anomalies))
}

