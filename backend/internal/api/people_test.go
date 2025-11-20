package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupPeopleTest(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	// 为每个测试创建独立的数据库实例
	d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetDBForTest(d)
	
	if err := models.AutoMigrate(db.DB()); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	// 创建测试用户（使用唯一用户名和邮箱）
	user := models.User{
		Username: "testuser_people_" + t.Name(),
		Email:    "test_people_" + t.Name() + "@example.com",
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
	mountPeople(api)
	return r
}

func TestCreatePerson(t *testing.T) {
	_ = setupPeopleTest(t)

	// 直接创建人物（因为 API 中没有 POST /people 路由，人物通常通过其他方式创建）
	person := models.Person{Name: "张三"}
	if err := db.DB().Create(&person).Error; err != nil {
		t.Fatalf("create person: %v", err)
	}

	if person.ID == 0 {
		t.Error("expected person ID > 0")
	}

	if person.Name != "张三" {
		t.Errorf("expected name '张三', got '%s'", person.Name)
	}
}

func TestGetPeople(t *testing.T) {
	r := setupPeopleTest(t)

	// 清理之前的数据，确保测试隔离
	db.DB().Where("1 = 1").Delete(&models.Person{})

	// 创建测试人物（使用唯一名称）
	people := []models.Person{
		{Name: "张三_" + t.Name()},
		{Name: "李四_" + t.Name()},
		{Name: "王五_" + t.Name()},
	}
	for _, person := range people {
		db.DB().Create(&person)
	}

	// 使用搜索接口（因为 API 中没有 GET /people 路由）
	req := httptest.NewRequest("GET", "/api/people/search?q=张三", nil)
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

	// 验证搜索结果
	var peopleList []map[string]interface{}
	json.Unmarshal(resp.Data, &peopleList)
	if len(peopleList) == 0 {
		t.Errorf("expected at least 1 person in search results")
	}
}

func TestGetPersonDetail(t *testing.T) {
	r := setupPeopleTest(t)

	// 清理之前的数据
	db.DB().Where("1 = 1").Delete(&models.Person{})

	// 创建测试人物
	person := models.Person{Name: "测试人物_" + t.Name()}
	if err := db.DB().Create(&person).Error; err != nil {
		t.Fatalf("create person: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/people/"+fmt.Sprintf("%d", person.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp respEnvelope
	json.Unmarshal(w.Body.Bytes(), &resp)
	if !resp.Ok {
		t.Fatalf("expected ok=true, got false, err: %s", resp.Err)
	}
}

