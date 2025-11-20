package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupPromisesTest(t *testing.T) *gin.Engine {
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

	// 创建测试用户和人物
	user := models.User{
		Username: "testuser_promises_" + t.Name(),
		Email:    "test_promises_" + t.Name() + "@example.com",
		Password: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
		IsActive: true,
	}
	db.DB().Create(&user)

	person := models.Person{Name: "测试人物_" + t.Name()}
	db.DB().Create(&person)

	r := gin.New()
	api := r.Group("/api")
	api.Use(func(c *gin.Context) {
		c.Set("user_id", user.ID)
		c.Set("username", user.Username)
		c.Next()
	})
	mountPromises(api)
	return r
}

func TestCreatePromise(t *testing.T) {
	r := setupPromisesTest(t)

	// 获取人物 ID
	var person models.Person
	db.DB().First(&person)

	dueAt := time.Now().Add(24 * time.Hour)
	promiseReq := map[string]interface{}{
		"person_id": person.ID,
		"text":      "测试承诺",
		"due_at":    dueAt.Format(time.RFC3339),
		"status":    "pending",
	}
	body, _ := json.Marshal(promiseReq)
	req := httptest.NewRequest("POST", "/api/promises", bytes.NewReader(body))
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

	var promise models.Promise
	if err := json.Unmarshal(resp.Data, &promise); err != nil {
		t.Fatalf("decode promise: %v", err)
	}

	if promise.Text != "测试承诺" {
		t.Errorf("expected text '测试承诺', got '%s'", promise.Text)
	}
}

func TestGetPromises(t *testing.T) {
	r := setupPromisesTest(t)

	// 获取人物 ID
	var person models.Person
	db.DB().First(&person)

	// 创建测试承诺
	promises := []models.Promise{
		{PersonID: person.ID, Text: "承诺1", Status: "pending"},
		{PersonID: person.ID, Text: "承诺2", Status: "pending"},
		{PersonID: person.ID, Text: "承诺3", Status: "done"},
	}
	for _, promise := range promises {
		db.DB().Create(&promise)
	}

	req := httptest.NewRequest("GET", "/api/promises?status=pending", nil)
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

	var promisesList []models.Promise
	json.Unmarshal(resp.Data, &promisesList)
	if len(promisesList) < 2 {
		t.Errorf("expected at least 2 pending promises, got %d", len(promisesList))
	}
}

