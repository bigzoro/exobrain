package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	apperrors "exobrain/backend/internal/errors"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
)

// TestErrorHandler_AppError 测试错误处理中间件处理AppError
func TestErrorHandler_AppError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorHandler())

	r.GET("/test", func(c *gin.Context) {
		c.Error(apperrors.NewAppError(apperrors.ErrCodeNotFound, "资源不存在", "笔记ID: 123"))
		c.Abort()
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}

	var response resp.R
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Ok {
		t.Error("expected ok=false")
	}
	if response.Err != "资源不存在" {
		t.Errorf("expected error message '资源不存在', got '%s'", response.Err)
	}
	if response.Code != int(apperrors.ErrCodeNotFound) {
		t.Errorf("expected error code %d, got %d", apperrors.ErrCodeNotFound, response.Code)
	}
}

// TestErrorHandler_GenericError 测试错误处理中间件处理通用错误
func TestErrorHandler_GenericError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorHandler())

	r.GET("/test", func(c *gin.Context) {
		c.Error(errors.New("generic error"))
		c.Abort()
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}

	var response resp.R
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Ok {
		t.Error("expected ok=false")
	}
	if response.Code != int(apperrors.ErrCodeInternal) {
		t.Errorf("expected error code %d, got %d", apperrors.ErrCodeInternal, response.Code)
	}
}

// TestErrorHandler_NoError 测试错误处理中间件处理无错误情况
func TestErrorHandler_NoError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorHandler())

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, resp.OK(map[string]string{"message": "success"}))
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response resp.R
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if !response.Ok {
		t.Error("expected ok=true")
	}
}

// TestRecovery_Panic 测试恢复中间件处理panic
func TestRecovery_Panic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Recovery())

	r.GET("/test", func(c *gin.Context) {
		panic("test panic")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}

	var response resp.R
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.Ok {
		t.Error("expected ok=false")
	}
}

// TestRecovery_NoPanic 测试恢复中间件处理正常情况
func TestRecovery_NoPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Recovery())

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, resp.OK(map[string]string{"message": "success"}))
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

// TestRateLimit_WithinLimit 测试限流中间件在限制内
func TestRateLimit_WithinLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimit(5, 1*time.Minute))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, resp.OK(map[string]string{"message": "success"}))
	})

	// 发送5个请求（在限制内）
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "127.0.0.1:12345"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("request %d: expected status 200, got %d", i+1, w.Code)
		}
	}
}

// TestRateLimit_ExceedLimit 测试限流中间件超过限制
func TestRateLimit_ExceedLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimit(3, 1*time.Minute))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, resp.OK(map[string]string{"message": "success"}))
	})

	// 发送4个请求（超过限制）
	allowedCount := 0
	blockedCount := 0

	for i := 0; i < 4; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "127.0.0.1:12346"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code == http.StatusOK {
			allowedCount++
		} else if w.Code == http.StatusTooManyRequests {
			blockedCount++
		}
	}

	if allowedCount != 3 {
		t.Errorf("expected 3 allowed requests, got %d", allowedCount)
	}
	if blockedCount != 1 {
		t.Errorf("expected 1 blocked request, got %d", blockedCount)
	}
}

// TestRateLimit_ResetAfterWindow 测试限流中间件在时间窗口后重置
func TestRateLimit_ResetAfterWindow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// 使用很短的时间窗口进行测试
	r.Use(RateLimit(2, 100*time.Millisecond))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, resp.OK(map[string]string{"message": "success"}))
	})

	// 发送2个请求（在限制内）
	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "127.0.0.1:12347"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("request 1: expected status 200, got %d", w.Code)
	}

	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "127.0.0.1:12347"
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("request 2: expected status 200, got %d", w2.Code)
	}

	// 第三个请求应该被限流
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.RemoteAddr = "127.0.0.1:12347"
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusTooManyRequests {
		t.Errorf("request 3: expected status 429, got %d", w3.Code)
	}

	// 等待时间窗口过去
	time.Sleep(150 * time.Millisecond)

	// 第四个请求应该被允许（窗口已重置）
	req4 := httptest.NewRequest("GET", "/test", nil)
	req4.RemoteAddr = "127.0.0.1:12347"
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != http.StatusOK {
		t.Errorf("request 4: expected status 200 after window reset, got %d", w4.Code)
	}
}

// TestAuthRateLimit 测试认证限流中间件
func TestAuthRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(AuthRateLimit())

	r.POST("/auth/login", func(c *gin.Context) {
		c.JSON(200, resp.OK(map[string]string{"token": "test"}))
	})

	// 发送6个请求（超过认证限流的5次限制）
	allowedCount := 0
	blockedCount := 0

	for i := 0; i < 6; i++ {
		req := httptest.NewRequest("POST", "/auth/login", bytes.NewReader([]byte(`{"username":"test","password":"test"}`)))
		req.RemoteAddr = "127.0.0.1:12348"
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code == http.StatusOK {
			allowedCount++
		} else if w.Code == http.StatusTooManyRequests {
			blockedCount++
		}
	}

	if allowedCount != 5 {
		t.Errorf("expected 5 allowed requests, got %d", allowedCount)
	}
	if blockedCount != 1 {
		t.Errorf("expected 1 blocked request, got %d", blockedCount)
	}
}

// TestRateLimit_DifferentIPs 测试限流中间件对不同IP的独立限制
func TestRateLimit_DifferentIPs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimit(2, 1*time.Minute))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, resp.OK(map[string]string{"message": "success"}))
	})

	// IP1发送2个请求（在限制内）
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "127.0.0.1:12349"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("IP1 request %d: expected status 200, got %d", i+1, w.Code)
		}
	}

	// IP2发送2个请求（应该也被允许，因为限流是按IP的）
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "127.0.0.2:12350"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("IP2 request %d: expected status 200, got %d", i+1, w.Code)
		}
	}
}

