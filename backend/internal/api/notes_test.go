package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupNotesTest(t *testing.T) (*gin.Engine, string) {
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

	// 创建测试用户并获取Token
	user := models.User{
		Username: "testuser",
		Password: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // password123
		IsActive: true,
	}
	db.DB().Create(&user)

	// 生成Token（简化版，实际应该使用auth包）
	token := "test-token-123"

	r := gin.New()
	api := r.Group("/api")
	api.Use(func(c *gin.Context) {
		c.Set("user_id", user.ID)
		c.Set("username", user.Username)
		c.Next()
	})
	cfg := config.New()
	mountNotes(api, cfg)
	return r, token
}

func TestCreateNote(t *testing.T) {
	r, _ := setupNotesTest(t)

	noteReq := map[string]interface{}{
		"title":  "测试笔记",
		"raw":    "这是一条测试笔记内容",
		"source": "text",
	}
	body, _ := json.Marshal(noteReq)
	req := httptest.NewRequest("POST", "/api/notes", bytes.NewReader(body))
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

	var note models.Note
	if err := json.Unmarshal(resp.Data, &note); err != nil {
		t.Fatalf("decode note: %v", err)
	}

	if note.Title != "测试笔记" {
		t.Errorf("expected title '测试笔记', got '%s'", note.Title)
	}
}

func TestGetNotes(t *testing.T) {
	r, _ := setupNotesTest(t)

	// 创建几条测试笔记
	notes := []models.Note{
		{Title: "笔记1", Raw: "内容1", Source: "text"},
		{Title: "笔记2", Raw: "内容2", Source: "text"},
		{Title: "笔记3", Raw: "内容3", Source: "text"},
	}
	for _, note := range notes {
		db.DB().Create(&note)
	}

	req := httptest.NewRequest("GET", "/api/notes", nil)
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

	var notesList []models.Note
	json.Unmarshal(resp.Data, &notesList)
	if len(notesList) != 3 {
		t.Errorf("expected 3 notes, got %d", len(notesList))
	}
}

func TestSearchNotes(t *testing.T) {
	r, _ := setupNotesTest(t)

	// 创建测试笔记
	db.DB().Create(&models.Note{
		Title:  "项目笔记",
		Raw:    "关于项目的详细内容",
		Source: "text",
	})

	req := httptest.NewRequest("GET", "/api/search?q=项目", nil)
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

func TestUpdateNote(t *testing.T) {
	r, _ := setupNotesTest(t)

	// 创建测试笔记
	note := models.Note{
		Title:  "原始标题",
		Raw:    "原始内容",
		Source: "text",
	}
	db.DB().Create(&note)

	// 更新笔记
	updateReq := map[string]interface{}{
		"title": "更新后的标题",
		"raw":   "更新后的内容",
	}
	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PATCH", "/api/notes/"+fmt.Sprintf("%d", note.ID), bytes.NewReader(body))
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

	var updatedNote models.Note
	if err := json.Unmarshal(resp.Data, &updatedNote); err != nil {
		t.Fatalf("decode note: %v", err)
	}

	if updatedNote.Title != "更新后的标题" {
		t.Errorf("expected title '更新后的标题', got '%s'", updatedNote.Title)
	}
	if updatedNote.Raw != "更新后的内容" {
		t.Errorf("expected raw '更新后的内容', got '%s'", updatedNote.Raw)
	}
}

func TestUpdateNote_NotFound(t *testing.T) {
	r, _ := setupNotesTest(t)

	updateReq := map[string]interface{}{
		"title": "更新后的标题",
	}
	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PATCH", "/api/notes/99999", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestUpdateNote_Archive(t *testing.T) {
	r, _ := setupNotesTest(t)

	// 创建测试笔记
	note := models.Note{
		Title:      "测试笔记",
		Raw:        "测试内容",
		Source:     "text",
		IsArchived: false,
	}
	db.DB().Create(&note)

	// 归档笔记
	updateReq := map[string]interface{}{
		"is_archived": true,
	}
	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PATCH", "/api/notes/"+fmt.Sprintf("%d", note.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	// 验证笔记已归档
	var updatedNote models.Note
	db.DB().First(&updatedNote, note.ID)
	if !updatedNote.IsArchived {
		t.Error("expected note to be archived")
	}
}

func TestUpdateNote_Pin(t *testing.T) {
	r, _ := setupNotesTest(t)

	// 创建测试笔记
	note := models.Note{
		Title:    "测试笔记",
		Raw:      "测试内容",
		Source:   "text",
		IsPinned: false,
	}
	db.DB().Create(&note)

	// 置顶笔记
	updateReq := map[string]interface{}{
		"is_pinned": true,
	}
	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PATCH", "/api/notes/"+fmt.Sprintf("%d", note.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	// 验证笔记已置顶
	var updatedNote models.Note
	db.DB().First(&updatedNote, note.ID)
	if !updatedNote.IsPinned {
		t.Error("expected note to be pinned")
	}
}

func TestDeleteNote(t *testing.T) {
	r, _ := setupNotesTest(t)

	// 创建测试笔记
	note := models.Note{
		Title:  "待删除的笔记",
		Raw:    "测试内容",
		Source: "text",
	}
	db.DB().Create(&note)
	noteID := note.ID

	// 删除笔记
	req := httptest.NewRequest("DELETE", "/api/notes/"+fmt.Sprintf("%d", noteID), nil)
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

	// 验证笔记已删除
	var deletedNote models.Note
	err := db.DB().First(&deletedNote, noteID).Error
	if err == nil {
		t.Error("expected note to be deleted")
	}
}

func TestDeleteNote_NotFound(t *testing.T) {
	r, _ := setupNotesTest(t)

	req := httptest.NewRequest("DELETE", "/api/notes/99999", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestGetNote(t *testing.T) {
	r, _ := setupNotesTest(t)

	// 创建测试笔记
	note := models.Note{
		Title:  "测试笔记",
		Raw:    "测试内容",
		Source: "text",
	}
	db.DB().Create(&note)

	req := httptest.NewRequest("GET", "/api/notes/"+fmt.Sprintf("%d", note.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp respEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if !resp.Ok {
		t.Fatalf("expected ok=true, got false")
	}
}

func TestGetNote_NotFound(t *testing.T) {
	r, _ := setupNotesTest(t)

	req := httptest.NewRequest("GET", "/api/notes/99999", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}
