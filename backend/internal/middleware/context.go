package middleware

import (
	"time"

	"exobrain/backend/internal/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	// RequestIDKey 请求ID的上下文键
	RequestIDKey = "request_id"
	// RequestIDHeader 请求ID的HTTP头
	RequestIDHeader = "X-Request-ID"
)

// RequestID 请求ID中间件
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 尝试从请求头获取Request ID
		requestID := c.GetHeader(RequestIDHeader)
		
		// 如果没有，生成一个新的Request ID
		if requestID == "" {
			requestID = uuid.New().String()
		}
		
		// 设置到上下文
		c.Set(RequestIDKey, requestID)
		
		// 添加到响应头
		c.Header(RequestIDHeader, requestID)
		
		// 将request ID添加到logger上下文中
		c.Next()
	}
}

// GetRequestID 从上下文中获取Request ID
func GetRequestID(c *gin.Context) string {
	if id, exists := c.Get(RequestIDKey); exists {
		if str, ok := id.(string); ok {
			return str
		}
	}
	return ""
}

// Logger 带Request ID的日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 开始时间
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		
		// 处理请求
		c.Next()
		
		// 计算耗时
		latency := time.Since(start)
		
		// 如果查询字符串不为空，添加到path
		if raw != "" {
			path = path + "?" + raw
		}
		
		// 获取请求ID
		requestID := GetRequestID(c)
		
		// 构建日志字段
		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", c.Writer.Status()),
			zap.Int("size", c.Writer.Size()),
			zap.Duration("latency", latency),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		}
		
		if requestID != "" {
			fields = append(fields, zap.String("request_id", requestID))
		}
		
		// 根据状态码选择日志级别
		status := c.Writer.Status()
		if status >= 500 {
			logger.Error("request completed", fields...)
		} else if status >= 400 {
			logger.Warn("request completed", fields...)
		} else {
			logger.Info("request completed", fields...)
		}
	}
}

