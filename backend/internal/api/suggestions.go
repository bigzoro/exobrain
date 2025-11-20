package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func mountSuggestions(g *gin.RouterGroup) {
	// 获取建议列表
	g.GET("/suggestions", func(c *gin.Context) {
		limitStr := c.DefaultQuery("limit", "10")
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 {
			limit = 10
		}
		if limit > 50 {
			limit = 50
		}

		suggestions, err := service.GetSuggestions(limit)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(suggestions))
	})

	// 获取上下文感知的建议
	g.GET("/suggestions/contextual", AuthMiddleware(), func(c *gin.Context) {
		userID := getUserID(c)
		if userID == 0 {
			c.JSON(401, resp.ERR("未认证"))
			return
		}

		limitStr := c.DefaultQuery("limit", "10")
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 {
			limit = 10
		}
		if limit > 50 {
			limit = 50
		}

		includeAnomalies := c.DefaultQuery("include_anomalies", "true") == "true"
		includePredictions := c.DefaultQuery("include_predictions", "true") == "true"

		// 构建上下文信息
		ctx, err := service.BuildContextForUser(userID)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		// 获取上下文感知的建议
		suggestions, err := service.GetContextualSuggestions(ctx, includeAnomalies, includePredictions, limit)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		// 获取个性化建议
		personalizedSuggestions, err := service.GetPersonalizedSuggestions(userID, ctx)
		if err == nil {
			suggestions = append(suggestions, personalizedSuggestions...)
		}

		// 重新排序
		service.SortSuggestionsByPriority(suggestions)

		// 限制数量
		if limit > 0 && len(suggestions) > limit {
			suggestions = suggestions[:limit]
		}

		c.JSON(200, resp.OK(gin.H{
			"suggestions": suggestions,
			"context":     ctx,
		}))
	})

	// 获取上下文信息
	g.GET("/suggestions/context", AuthMiddleware(), func(c *gin.Context) {
		userID := getUserID(c)
		if userID == 0 {
			c.JSON(401, resp.ERR("未认证"))
			return
		}

		ctx, err := service.BuildContextForUser(userID)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(ctx))
	})

	// 获取用户偏好设置
	g.GET("/suggestions/preferences", AuthMiddleware(), func(c *gin.Context) {
		userID := getUserID(c)
		if userID == 0 {
			c.JSON(401, resp.ERR("未认证"))
			return
		}

		prefs, err := service.GetUserSuggestionPreferences(userID)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(prefs))
	})

	// 更新用户偏好设置
	g.PUT("/suggestions/preferences", AuthMiddleware(), func(c *gin.Context) {
		userID := getUserID(c)
		if userID == 0 {
			c.JSON(401, resp.ERR("未认证"))
			return
		}

		var prefs service.UserPrefs
		if err := c.ShouldBindJSON(&prefs); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}

		// 验证数据
		if prefs.WorkHours.StartHour < 0 || prefs.WorkHours.StartHour > 23 {
			c.JSON(400, resp.ERR("工作开始时间必须在0-23之间"))
			return
		}
		if prefs.WorkHours.EndHour < 0 || prefs.WorkHours.EndHour > 23 {
			c.JSON(400, resp.ERR("工作结束时间必须在0-23之间"))
			return
		}
		if prefs.NotificationPref != "quiet" && prefs.NotificationPref != "normal" && prefs.NotificationPref != "active" {
			c.JSON(400, resp.ERR("通知偏好必须是 quiet/normal/active 之一"))
			return
		}

		err := service.SaveUserSuggestionPreferences(userID, prefs)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK("偏好设置已保存"))
	})

	// 建议流（SSE）
	g.GET("/suggestions/stream", AuthMiddleware(), handleSuggestionsStream)
}

// handleSuggestionsStream 处理建议流（SSE）
func handleSuggestionsStream(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(401, resp.ERR("未认证"))
		return
	}

	// 设置SSE响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // 禁用Nginx缓冲
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Credentials", "true")

	// 注册客户端
	ch := service.GetPushService().RegisterClient(userID)
	defer service.GetPushService().UnregisterClient(userID)

	// 发送初始连接成功消息
	sendSSESuggestion(c, "connected", map[string]interface{}{
		"user_id": userID,
		"message": "已连接到建议推送服务",
	})

	// 发送初始建议（高优先级）
	ctx, err := service.BuildContextForUser(userID)
	if err == nil {
		suggestions, err := service.GetContextualSuggestions(ctx, true, true, 10)
		if err == nil {
			// 只发送高优先级建议
			for _, sug := range suggestions {
				if sug.Priority >= 4 {
					// 检查用户偏好
					prefs, _ := service.GetUserSuggestionPreferences(userID)
					if prefs.NotificationPref == "quiet" && sug.Priority < 5 {
						continue
					}
					sendSSESuggestion(c, "suggestion", sug)
				}
			}
		}
	}

	// 监听推送
	for {
		select {
		case suggestion, ok := <-ch:
			if !ok {
				// 通道已关闭
				return
			}
			sendSSESuggestion(c, "suggestion", suggestion)
		case <-c.Request.Context().Done():
			// 客户端断开连接
			return
		}
	}
}

// sendSSESuggestion 发送SSE事件（用于建议推送）
func sendSSESuggestion(c *gin.Context, event string, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return
	}

	// SSE格式：event: <event>\ndata: <json>\n\n
	message := fmt.Sprintf("event: %s\ndata: %s\n\n", event, string(jsonData))

	// 写入并刷新
	if _, err := c.Writer.WriteString(message); err != nil {
		return
	}

	if flusher, ok := c.Writer.(http.Flusher); ok {
		flusher.Flush()
	} else {
		c.Writer.Flush()
	}
}

// getUserID 从上下文获取用户ID
func getUserID(c *gin.Context) uint {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	if id, ok := userID.(uint); ok {
		return id
	}
	return 0
}

