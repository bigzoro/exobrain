package api

import (
	"exobrain/backend/internal/config"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
)

// buildCORSConfig 构建CORS配置
func buildCORSConfig(cfg *config.Config) cors.Config {
	c := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
		ExposeHeaders:    []string{"X-Request-ID"},
	}

	// 如果配置了CORS_ORIGINS，使用配置的源
	if len(cfg.CORSOrigins) > 0 {
		allowedOrigins := make(map[string]bool)
		for _, origin := range cfg.CORSOrigins {
			allowedOrigins[origin] = true
		}

		c.AllowOriginFunc = func(origin string) bool {
			// 检查配置的源
			if allowedOrigins[origin] {
				return true
			}

			// 允许Chrome扩展
			if strings.HasPrefix(origin, "chrome-extension://") {
				return true
			}

			// 开发环境：允许本地和局域网访问
			if cfg.AppEnv == "development" || strings.Contains(origin, "localhost") || strings.Contains(origin, "127.0.0.1") {
				// 允许本地访问
				if origin == "http://localhost:5174" || origin == "http://127.0.0.1:5174" {
					return true
				}
				// 允许局域网访问（开发环境）
				if strings.HasPrefix(origin, "http://192.168.") && strings.HasSuffix(origin, ":5174") {
					return true
				}
				if strings.HasPrefix(origin, "http://10.") && strings.HasSuffix(origin, ":5174") {
					return true
				}
				if strings.HasPrefix(origin, "http://172.") && strings.HasSuffix(origin, ":5174") {
					return true
				}
			}

			return false
		}
	} else {
		// 默认行为：允许本地和Chrome扩展
		c.AllowOriginFunc = func(origin string) bool {
			// 允许本地访问
			if origin == "http://localhost:5174" || origin == "http://127.0.0.1:5174" {
				return true
			}
			// 允许局域网访问（开发环境）
			if strings.HasPrefix(origin, "http://192.168.") && strings.HasSuffix(origin, ":5174") {
				return true
			}
			if strings.HasPrefix(origin, "http://10.") && strings.HasSuffix(origin, ":5174") {
				return true
			}
			if strings.HasPrefix(origin, "http://172.") && strings.HasSuffix(origin, ":5174") {
				return true
			}
			// 允许任意已安装的 Chrome 扩展
			return strings.HasPrefix(origin, "chrome-extension://")
		}
	}

	return c
}

