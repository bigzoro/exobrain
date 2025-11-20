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

func setupReviewTest(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetDBForTest(d)
	
	if err := models.AutoMigrate(db.DB()); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	// 创建测试用户
	user := models.User{
		Username: "testuser_review_" + t.Name(),
		Email:    "test_review_" + t.Name() + "@example.com",
		Password: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
		IsActive: true,
	}
	db.DB().Create(&user)

	r := gin.New()
	api := r.Group("/api")
	api.Use(func(c *gin.Context) {
		c.Set("user_id", user.ID)
		c.Set("username", user.Username)
		c.Next()
	})
	mountReview(api)
	return r
}

func TestCreateReviewCard(t *testing.T) {
	r := setupReviewTest(t)

	// 创建测试笔记
	note := models.Note{
		Title: "测试笔记",
		Raw:   "这是测试内容",
	}
	db.DB().Create(&note)

	cardReq := map[string]interface{}{
		"note_id": note.ID,
		"front":   "问题：什么是测试？",
		"back":    "答案：测试是验证功能的过程",
	}
	body, _ := json.Marshal(cardReq)
	req := httptest.NewRequest("POST", "/api/review/cards", bytes.NewReader(body))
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
}

func TestGetReviewCards(t *testing.T) {
	r := setupReviewTest(t)

	// 创建测试笔记和卡片
	note := models.Note{Title: "测试笔记", Raw: "内容"}
	db.DB().Create(&note)

	card := models.ReviewCard{
		Front: "问题",
		Back:  "答案",
	}
	db.DB().Create(&card)

	req := httptest.NewRequest("GET", "/api/review/cards", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp respEnvelope
	json.Unmarshal(w.Body.Bytes(), &resp)
	if !resp.Ok {
		t.Fatalf("expected ok=true, got false")
	}
}

