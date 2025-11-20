package middleware

import (
	"exobrain/backend/internal/errors"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/resp"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrorHandler 统一错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 检查是否有错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			
			// 获取请求ID
			requestID := GetRequestID(c)
			
			// 如果是AppError，使用其错误码和状态码
			if appErr, ok := err.Err.(*errors.AppError); ok {
				response, status := resp.ErrorWithStatus(appErr)
				fields := []zap.Field{
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
					zap.Int("status", status),
					zap.Int("error_code", int(appErr.Code)),
					zap.String("error", appErr.Message),
					zap.String("details", appErr.Details),
				}
				if requestID != "" {
					fields = append(fields, zap.String("request_id", requestID))
				}
				logger.Error("request error", fields...)
				c.JSON(status, response)
				return
			}
			
			// 其他错误，返回500
			fields := []zap.Field{
				zap.String("path", c.Request.URL.Path),
				zap.String("method", c.Request.Method),
				zap.Error(err.Err),
			}
			if requestID != "" {
				fields = append(fields, zap.String("request_id", requestID))
			}
			logger.Error("internal error", fields...)
			response := resp.Error(errors.ErrInternal)
			c.JSON(http.StatusInternalServerError, response)
			return
		}
	}
}

// Recovery 恢复中间件（增强版）
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				requestID := GetRequestID(c)
				fields := []zap.Field{
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
					zap.Any("error", err),
				}
				if requestID != "" {
					fields = append(fields, zap.String("request_id", requestID))
				}
				logger.Error("panic recovered", fields...)
				response := resp.Error(errors.ErrInternal)
				c.JSON(http.StatusInternalServerError, response)
				c.Abort()
			}
		}()
		c.Next()
	}
}

