package middleware

import (
	"exobrain/backend/internal/errors"
	"exobrain/backend/internal/resp"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter 简单的内存限流器
type RateLimiter struct {
	visitors map[string]*visitor
	mu       sync.RWMutex
	rate     int           // 每分钟允许的请求数
	window   time.Duration // 时间窗口
}

type visitor struct {
	count    int
	lastSeen time.Time
}

// NewRateLimiter 创建限流器
func NewRateLimiter(rate int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		rate:     rate,
		window:   window,
	}
	
	// 定期清理过期访问记录
	go rl.cleanup()
	
	return rl
}

// cleanup 清理过期的访问记录
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, v := range rl.visitors {
			if now.Sub(v.lastSeen) > rl.window {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// Allow 检查是否允许请求
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	v, exists := rl.visitors[ip]
	
	if !exists {
		rl.visitors[ip] = &visitor{
			count:    1,
			lastSeen: now,
		}
		return true
	}
	
	// 如果超过时间窗口，重置计数
	if now.Sub(v.lastSeen) > rl.window {
		v.count = 1
		v.lastSeen = now
		return true
	}
	
	// 检查是否超过限制
	if v.count >= rl.rate {
		return false
	}
	
	v.count++
	v.lastSeen = now
	return true
}

// 全局限流器实例
var (
	defaultLimiter *RateLimiter
	limiterOnce    sync.Once
)

// getDefaultLimiter 获取默认限流器
func getDefaultLimiter() *RateLimiter {
	limiterOnce.Do(func() {
		// 默认：每分钟60个请求
		defaultLimiter = NewRateLimiter(60, 1*time.Minute)
	})
	return defaultLimiter
}

// RateLimit 限流中间件
func RateLimit(rate int, window time.Duration) gin.HandlerFunc {
	var limiter *RateLimiter
	if rate > 0 {
		limiter = NewRateLimiter(rate, window)
	} else {
		limiter = getDefaultLimiter()
	}
	
	return func(c *gin.Context) {
		ip := c.ClientIP()
		
		if !limiter.Allow(ip) {
			response := resp.Error(errors.NewAppError(
				errors.ErrCodeTooManyRequests,
				"请求过于频繁，请稍后再试",
			))
			c.JSON(http.StatusTooManyRequests, response)
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// AuthRateLimit 认证接口专用限流（更严格）
func AuthRateLimit() gin.HandlerFunc {
	// 认证接口：每分钟5次
	return RateLimit(5, 1*time.Minute)
}

