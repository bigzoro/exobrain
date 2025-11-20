package api

import (
	"context"
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 挂载AI增强路由
func mountAIEnhanced(g *gin.RouterGroup, cfg *config.Config) {
	// 多模态分析
	g.POST("/ai/multimodal/analyze", func(c *gin.Context) {
		handleMultimodalAnalyze(c, cfg)
	})

	// 主动建议
	g.GET("/ai/suggestions/proactive", func(c *gin.Context) {
		handleProactiveSuggestions(c, cfg)
	})

	// 增强摘要
	g.POST("/ai/summary/enhanced", func(c *gin.Context) {
		handleEnhancedSummary(c, cfg)
	})

	// 上下文理解
	g.POST("/ai/context/understand", func(c *gin.Context) {
		handleContextUnderstanding(c, cfg)
	})

	// 个性化推荐
	g.GET("/ai/recommendations/personalized", func(c *gin.Context) {
		handlePersonalizedRecommendations(c, cfg)
	})
}

// 处理多模态分析
func handleMultimodalAnalyze(c *gin.Context, cfg *config.Config) {
	var req struct {
		Content     string `json:"content" binding:"required"`
		ContentType string `json:"content_type" binding:"required"` // image/document/audio
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	ctx := context.Background()
	result, err := service.AnalyzeMultimodal(ctx, cfg, req.Content, req.ContentType)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(result))
}

// 处理主动建议
func handleProactiveSuggestions(c *gin.Context, cfg *config.Config) {
	// 获取用户上下文
	userContext := make(map[string]interface{})
	userContext["current_time"] = c.Query("time")
	userContext["location"] = c.Query("location")
	userContext["activity"] = c.Query("activity")

	suggestions, err := service.GenerateProactiveSuggestions(cfg, userContext)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(suggestions))
}

// 处理增强摘要
func handleEnhancedSummary(c *gin.Context, cfg *config.Config) {
	var req struct {
		Content     string `json:"content" binding:"required"`
		SummaryType string `json:"summary_type"` // note/meeting/document
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	if req.SummaryType == "" {
		req.SummaryType = "note"
	}

	ctx := context.Background()
	summary, err := service.GenerateEnhancedSummary(ctx, cfg, req.Content, req.SummaryType)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(summary))
}

// 处理上下文理解
func handleContextUnderstanding(c *gin.Context, cfg *config.Config) {
	var req struct {
		Query              string   `json:"query" binding:"required"`
		ConversationHistory []string `json:"conversation_history"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	ctx := context.Background()
	understanding, err := service.UnderstandContext(ctx, cfg, req.Query, req.ConversationHistory)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(understanding))
}

// 处理个性化推荐
func handlePersonalizedRecommendations(c *gin.Context, cfg *config.Config) {
	// 获取参数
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

