package api

import (
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 挂载用户习惯路由
func mountUserHabits(g *gin.RouterGroup, cfg *config.Config) {
	g.GET("/habits", func(c *gin.Context) {
		handleGetHabits(c)
	})
	g.GET("/habits/recommendations", func(c *gin.Context) {
		handleGetRecommendations(c)
	})
}

// 获取用户习惯
func handleGetHabits(c *gin.Context) {
	days := 30 // 默认分析最近30天
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 {
			days = parsed
		}
	}

	habits, err := service.AnalyzeUserHabits(days)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(habits))
}

// 获取个性化推荐
func handleGetRecommendations(c *gin.Context) {
	days := 30
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 {
			days = parsed
		}
	}

	// 先分析习惯
	habits, err := service.AnalyzeUserHabits(days)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	// 基于习惯生成推荐
	recommendations, err := service.GetPersonalizedRecommendations(habits)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(recommendations))
}

