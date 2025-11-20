package api

import (
	"bytes"
	"encoding/json"
	"fmt"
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

func setupRemindersTest(t *testing.T) *gin.Engine {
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
		Username: "testuser_reminders_" + t.Name(),
		Email:    "test_reminders_" + t.Name() + "@example.com",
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
	mountReminders(api)
	return r
}

func TestCreateReminder(t *testing.T) {
	r := setupRemindersTest(t)

	whenAt := time.Now().Add(24 * time.Hour)
	reminderReq := map[string]interface{}{
		"text": "测试提醒",
		"when": whenAt.Format(time.RFC3339),
	}
	body, _ := json.Marshal(reminderReq)
	req := httptest.NewRequest("POST", "/api/reminders", bytes.NewReader(body))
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

	var reminder models.Reminder
	if err := json.Unmarshal(resp.Data, &reminder); err != nil {
		t.Fatalf("decode reminder: %v", err)
	}

	if reminder.Text != "测试提醒" {
		t.Errorf("expected text '测试提醒', got '%s'", reminder.Text)
	}
}

func TestGetReminders(t *testing.T) {
	r := setupRemindersTest(t)

	// 清理之前的提醒（确保测试隔离）
	db.DB().Where("1 = 1").Delete(&models.Reminder{})

	// 创建测试提醒
	reminders := []models.Reminder{
		{Text: "提醒1", WhenAt: time.Now().Add(1 * time.Hour)},
		{Text: "提醒2", WhenAt: time.Now().Add(2 * time.Hour)},
		{Text: "提醒3", WhenAt: time.Now().Add(3 * time.Hour)},
	}
	for _, reminder := range reminders {
		db.DB().Create(&reminder)
	}

	req := httptest.NewRequest("GET", "/api/reminders", nil)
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

	var remindersList []models.Reminder
	json.Unmarshal(resp.Data, &remindersList)
	if len(remindersList) < 3 {
		t.Errorf("expected at least 3 reminders, got %d", len(remindersList))
	}
}

func TestUpdateReminder(t *testing.T) {
	r := setupRemindersTest(t)

	// 创建测试提醒
	reminder := models.Reminder{
		Text:    "原始提醒",
		WhenAt:  time.Now().Add(1 * time.Hour),
		Channel: "app",
		Status:  "pending",
	}
	db.DB().Create(&reminder)

	// 更新提醒
	newTime := time.Now().Add(2 * time.Hour)
	updateReq := map[string]interface{}{
		"text": "更新后的提醒",
		"when": newTime.Format(time.RFC3339),
	}
	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PATCH", fmt.Sprintf("/api/reminders/%d", reminder.ID), bytes.NewReader(body))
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

	// 验证提醒已更新
	var updatedReminder models.Reminder
	db.DB().First(&updatedReminder, reminder.ID)
	if updatedReminder.Text != "更新后的提醒" {
		t.Errorf("expected text '更新后的提醒', got '%s'", updatedReminder.Text)
	}
}

func TestUpdateReminder_NotFound(t *testing.T) {
	r := setupRemindersTest(t)

	updateReq := map[string]interface{}{
		"text": "更新后的提醒",
	}
	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PATCH", "/api/reminders/99999", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestUpdateReminder_Status(t *testing.T) {
	r := setupRemindersTest(t)

	// 创建测试提醒
	reminder := models.Reminder{
		Text:    "测试提醒",
		WhenAt:  time.Now().Add(1 * time.Hour),
		Channel: "app",
		Status:  "pending",
	}
	db.DB().Create(&reminder)

	// 更新状态
	updateReq := map[string]interface{}{
		"status": "done",
	}
	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PATCH", fmt.Sprintf("/api/reminders/%d", reminder.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	// 验证状态已更新
	var updatedReminder models.Reminder
	db.DB().First(&updatedReminder, reminder.ID)
	if updatedReminder.Status != "done" {
		t.Errorf("expected status 'done', got '%s'", updatedReminder.Status)
	}
}

func TestDeleteReminder(t *testing.T) {
	r := setupRemindersTest(t)

	// 创建测试提醒
	reminder := models.Reminder{
		Text:    "待删除的提醒",
		WhenAt:  time.Now().Add(1 * time.Hour),
		Channel: "app",
		Status:  "pending",
	}
	db.DB().Create(&reminder)
	reminderID := reminder.ID

	// 删除提醒
	req := httptest.NewRequest("DELETE", fmt.Sprintf("/api/reminders/%d", reminderID), nil)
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

	// 验证提醒已删除
	var deletedReminder models.Reminder
	err := db.DB().First(&deletedReminder, reminderID).Error
	if err == nil {
		t.Error("expected reminder to be deleted")
	}
}

func TestDeleteReminder_NotFound(t *testing.T) {
	r := setupRemindersTest(t)

	req := httptest.NewRequest("DELETE", "/api/reminders/99999", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestDoneReminder(t *testing.T) {
	r := setupRemindersTest(t)

	// 创建测试提醒
	reminder := models.Reminder{
		Text:    "测试提醒",
		WhenAt:  time.Now().Add(1 * time.Hour),
		Channel: "app",
		Status:  "pending",
	}
	db.DB().Create(&reminder)

	// 完成提醒
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/reminders/%d/done", reminder.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	// 验证状态已更新
	var updatedReminder models.Reminder
	db.DB().First(&updatedReminder, reminder.ID)
	if updatedReminder.Status != "done" {
		t.Errorf("expected status 'done', got '%s'", updatedReminder.Status)
	}
}

func TestDoneReminder_NotFound(t *testing.T) {
	r := setupRemindersTest(t)

	req := httptest.NewRequest("POST", "/api/reminders/99999/done", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d, body: %s", w.Code, w.Body.String())
	}
}

