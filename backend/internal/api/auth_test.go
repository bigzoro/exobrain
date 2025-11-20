package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupAuthTest(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	// 使用内存数据库
	d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetDBForTest(d)
	
	// 迁移表
	if err := models.AutoMigrate(db.DB()); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	r := gin.New()
	api := r.Group("/api")
	mountAuth(api)
	return r
}

func TestRegister(t *testing.T) {
	r := setupAuthTest(t)

	// 测试正常注册
	registerReq := map[string]interface{}{
		"username": "testuser",
		"email":    "test@example.com",
		"password": "password123",
	}
	body, _ := json.Marshal(registerReq)
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp respEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if !resp.Ok {
		t.Fatalf("expected ok=true, got false, err: %s", resp.Err)
	}

	// 解析 data
	var authData map[string]interface{}
	if err := json.Unmarshal(resp.Data, &authData); err != nil {
		t.Fatalf("decode auth data: %v", err)
	}

	if authData["token"] == nil {
		t.Error("expected token in response")
	}

	// 测试用户名已存在
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for duplicate username, got %d", w2.Code)
	}

	var resp2 respEnvelope
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	if resp2.Ok {
		t.Error("expected ok=false for duplicate username")
	}
}

func TestLogin(t *testing.T) {
	r := setupAuthTest(t)

	// 先注册一个用户
	registerReq := map[string]interface{}{
		"username": "testuser",
		"password": "password123",
	}
	body, _ := json.Marshal(registerReq)
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 测试正常登录
	loginReq := map[string]interface{}{
		"username": "testuser",
		"password": "password123",
	}
	body2, _ := json.Marshal(loginReq)
	req2 := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w2.Code, w2.Body.String())
	}

	var resp respEnvelope
	if err := json.Unmarshal(w2.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if !resp.Ok {
		t.Fatalf("expected ok=true, got false, err: %s", resp.Err)
	}

	// 测试错误密码
	loginReq3 := map[string]interface{}{
		"username": "testuser",
		"password": "wrongpassword",
	}
	body3, _ := json.Marshal(loginReq3)
	req3 := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body3))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 for wrong password, got %d", w3.Code)
	}
}

func TestAuthMiddleware(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	
	// 创建新的路由，避免重复注册
	d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetDBForTest(d)
	if err := models.AutoMigrate(db.DB()); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	r := gin.New()
	api := r.Group("/api")
	// 不在这里注册 auth，避免重复
	api.GET("/protected", AuthMiddleware(), func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		c.JSON(200, gin.H{"user_id": userID})
	})

	// 测试无Token访问
	req := httptest.NewRequest("GET", "/api/protected", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}

	// 注册并获取Token
	registerReq := map[string]interface{}{
		"username": "testuser",
		"password": "password123",
	}
	body, _ := json.Marshal(registerReq)
	req2 := httptest.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	var resp respEnvelope
	if err := json.Unmarshal(w2.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Ok {
		t.Fatalf("expected ok=true, got false, err: %s", resp.Err)
	}
	
	var authData map[string]interface{}
	if err := json.Unmarshal(resp.Data, &authData); err != nil {
		t.Fatalf("decode auth data: %v", err)
	}
	
	token, ok := authData["token"].(string)
	if !ok || token == "" {
		t.Fatalf("expected token in response")
	}

	// 使用Token访问受保护路由
	req3 := httptest.NewRequest("GET", "/api/protected", nil)
	req3.Header.Set("Authorization", "Bearer "+token)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != http.StatusOK {
		t.Fatalf("expected status 200 with valid token, got %d, body: %s", w3.Code, w3.Body.String())
	}
}

func TestGetMe(t *testing.T) {
	r := setupAuthTest(t)

	// 注册并获取Token
	registerReq := map[string]interface{}{
		"username": "testuser2",
		"email":    "test2@example.com",
		"password": "password123",
	}
	body, _ := json.Marshal(registerReq)
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 for register, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp respEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Ok {
		t.Fatalf("expected ok=true, got false, err: %s", resp.Err)
	}
	
	var authData map[string]interface{}
	if err := json.Unmarshal(resp.Data, &authData); err != nil {
		t.Fatalf("decode auth data: %v", err)
	}
	
	token, ok := authData["token"].(string)
	if !ok || token == "" {
		t.Fatalf("expected token in response")
	}

	// 获取用户信息（需要认证中间件）
	req2 := httptest.NewRequest("GET", "/api/auth/me", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w2.Code, w2.Body.String())
	}

	var resp2 respEnvelope
	if err := json.Unmarshal(w2.Body.Bytes(), &resp2); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp2.Ok {
		t.Fatalf("expected ok=true, got false, err: %s", resp2.Err)
	}
}

