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

func setupGraphTest(t *testing.T) *gin.Engine {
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
		Username: "testuser_graph_" + t.Name(),
		Email:    "test_graph_" + t.Name() + "@example.com",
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
	mountGraph(api)
	return r
}

func TestGetGraph(t *testing.T) {
	r := setupGraphTest(t)

	// 创建测试人物和关系
	person1 := models.Person{Name: "人物1_" + t.Name()}
	person2 := models.Person{Name: "人物2_" + t.Name()}
	db.DB().Create(&person1)
	db.DB().Create(&person2)

	edge := models.Edge{
		FromType: "person",
		FromID:   person1.ID,
		ToType:   "person",
		ToID:     person2.ID,
		Label:    "knows",
	}
	db.DB().Create(&edge)

	req := httptest.NewRequest("GET", "/api/graph", nil)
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

func TestGetEgoNetwork(t *testing.T) {
	r := setupGraphTest(t)

	// 创建测试人物和关系
	person1 := models.Person{Name: "中心人物_" + t.Name()}
	person2 := models.Person{Name: "关联人物1_" + t.Name()}
	person3 := models.Person{Name: "关联人物2_" + t.Name()}
	db.DB().Create(&person1)
	db.DB().Create(&person2)
	db.DB().Create(&person3)

	edge1 := models.Edge{FromType: "person", FromID: person1.ID, ToType: "person", ToID: person2.ID, Label: "knows"}
	edge2 := models.Edge{FromType: "person", FromID: person1.ID, ToType: "person", ToID: person3.ID, Label: "knows"}
	db.DB().Create(&edge1)
	db.DB().Create(&edge2)

	req := httptest.NewRequest("GET", "/api/graph/ego/"+fmt.Sprintf("%d", person1.ID), nil)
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

