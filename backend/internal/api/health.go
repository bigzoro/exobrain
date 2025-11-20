package api

import (
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/resp"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// HealthStatus 健康检查状态
type HealthStatus struct {
	Status    string                 `json:"status"`    // "healthy", "degraded", "unhealthy"
	Timestamp time.Time              `json:"timestamp"`
	Version   string                 `json:"version"`
	Checks    map[string]CheckResult `json:"checks"`
}

// CheckResult 检查结果
type CheckResult struct {
	Status      string        `json:"status"`       // "ok", "fail"
	Message     string        `json:"message,omitempty"`
	ResponseTime time.Duration `json:"response_time,omitempty"`
}

// handleHealth 处理健康检查请求
func handleHealth(c *gin.Context) {
	checks := make(map[string]CheckResult)
	
	// 检查数据库
	dbCheck := checkDatabase()
	checks["database"] = dbCheck
	
	// 检查向量库（如果启用）
	// TODO: 添加向量库健康检查
	// if vec.IsEnabled() {
	// 	vecCheck := checkVectorDB()
	// 	checks["vectordb"] = vecCheck
	// }
	
	// 确定整体状态
	status := "healthy"
	for _, check := range checks {
		if check.Status == "fail" {
			status = "degraded"
			break
		}
	}
	
	// 如果有任何关键检查失败，状态为unhealthy
	if dbCheck.Status == "fail" {
		status = "unhealthy"
	}
	
	healthStatus := HealthStatus{
		Status:    status,
		Timestamp: time.Now(),
		Version:   "1.0.0", // TODO: 从构建信息获取
		Checks:    checks,
	}
	
	// 根据状态返回HTTP状态码
	var httpStatus int
	switch status {
	case "healthy":
		httpStatus = 200
	case "degraded":
		httpStatus = 200 // 仍然返回200，但状态为degraded
	case "unhealthy":
		httpStatus = 503 // Service Unavailable
	default:
		httpStatus = 200
	}
	
	c.JSON(httpStatus, resp.OK(healthStatus))
}

// checkDatabase 检查数据库连接
func checkDatabase() CheckResult {
	start := time.Now()
	
	sqlDB, err := db.DB().DB()
	if err != nil {
		logger.Error("health check: database connection failed",
			logger.ErrorField(err),
		)
		return CheckResult{
			Status:  "fail",
			Message: "cannot get database connection: " + err.Error(),
		}
	}
	
	// 执行简单查询测试连接
	if err := sqlDB.Ping(); err != nil {
		logger.Error("health check: database ping failed",
			logger.ErrorField(err),
		)
		return CheckResult{
			Status:      "fail",
			Message:     "database ping failed: " + err.Error(),
			ResponseTime: time.Since(start),
		}
	}
	
	// 检查数据库统计信息（简单查询测试）
	if err := db.DB().Exec("SELECT 1").Error; err != nil {
		logger.Error("health check: database query failed",
			logger.ErrorField(err),
		)
		return CheckResult{
			Status:      "fail",
			Message:     "database query failed: " + err.Error(),
			ResponseTime: time.Since(start),
		}
	}
	
	return CheckResult{
		Status:       "ok",
		ResponseTime: time.Since(start),
	}
}

// 移除未使用的导入
var _ = zap.String
var _ = logger.Info

