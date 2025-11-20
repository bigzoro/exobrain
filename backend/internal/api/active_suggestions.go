package api

import (
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// 挂载主动建议路由
func mountActiveSuggestions(g *gin.RouterGroup, cfg *config.Config) {
	g.GET("/suggestions/active", func(c *gin.Context) {
		handleGetActiveSuggestions(c, cfg)
	})
	g.POST("/suggestions/active/generate", func(c *gin.Context) {
		handleGenerateActiveSuggestions(c, cfg)
	})
}

// 获取主动建议
func handleGetActiveSuggestions(c *gin.Context, cfg *config.Config) {
	// 获取用户上下文（可以从请求参数或用户信息中获取）
	userContext := make(map[string]interface{})
	
	// 可以添加更多上下文信息
	userContext["current_time"] = c.Query("time")
	userContext["location"] = c.Query("location")

	suggestions, err := service.GenerateActiveSuggestions(cfg, userContext)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(suggestions))
}

// 生成主动建议（手动触发）
func handleGenerateActiveSuggestions(c *gin.Context, cfg *config.Config) {
	var req struct {
		Context map[string]interface{} `json:"context"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	userContext := req.Context
	if userContext == nil {
		userContext = make(map[string]interface{})
	}

	suggestions, err := service.GenerateActiveSuggestions(cfg, userContext)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(suggestions))
}

