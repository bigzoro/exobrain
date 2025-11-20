package testutil

import (
	"testing"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// CleanupTestData 清理测试数据（按表清理）
func CleanupTestData(t *testing.T, tables ...string) {
	t.Helper()
	for _, table := range tables {
		if err := db.DB().Exec("DELETE FROM " + table).Error; err != nil {
			t.Logf("failed to cleanup table %s: %v", table, err)
		}
	}
}

// CleanupAllTestData 清理所有测试数据
func CleanupAllTestData(t *testing.T) {
	t.Helper()
	tables := []string{
		"edges", "reminders", "notes", "folders", "people", 
		"promises", "review_cards", "chat_messages", "chat_threads",
		"note_links", "note_versions",
	}
	CleanupTestData(t, tables...)
}

// WaitForDB 等待数据库操作完成（用于测试异步操作）
func WaitForDB(t *testing.T, maxWait time.Duration, checkFunc func() bool) {
	t.Helper()
	deadline := time.Now().Add(maxWait)
	for time.Now().Before(deadline) {
		if checkFunc() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("wait timeout after %v", maxWait)
}

// AssertNoteExists 断言笔记存在
func AssertNoteExists(t *testing.T, noteID uint) *models.Note {
	t.Helper()
	var note models.Note
	if err := db.DB().First(&note, noteID).Error; err != nil {
		t.Fatalf("note %d does not exist: %v", noteID, err)
	}
	return &note
}

// AssertReminderExists 断言提醒存在
func AssertReminderExists(t *testing.T, reminderID uint) *models.Reminder {
	t.Helper()
	var reminder models.Reminder
	if err := db.DB().First(&reminder, reminderID).Error; err != nil {
		t.Fatalf("reminder %d does not exist: %v", reminderID, err)
	}
	return &reminder
}

// AssertPersonExists 断言人物存在
func AssertPersonExists(t *testing.T, personID uint) *models.Person {
	t.Helper()
	var person models.Person
	if err := db.DB().First(&person, personID).Error; err != nil {
		t.Fatalf("person %d does not exist: %v", personID, err)
	}
	return &person
}

// AssertNoteNotExists 断言笔记不存在
func AssertNoteNotExists(t *testing.T, noteID uint) {
	t.Helper()
	var note models.Note
	if err := db.DB().First(&note, noteID).Error; err == nil {
		t.Errorf("note %d should not exist", noteID)
	}
}

// AssertReminderNotExists 断言提醒不存在
func AssertReminderNotExists(t *testing.T, reminderID uint) {
	t.Helper()
	var reminder models.Reminder
	if err := db.DB().First(&reminder, reminderID).Error; err == nil {
		t.Errorf("reminder %d should not exist", reminderID)
	}
}

// GetNoteCount 获取笔记数量
func GetNoteCount(t *testing.T) int64 {
	t.Helper()
	var count int64
	db.DB().Model(&models.Note{}).Count(&count)
	return count
}

// GetReminderCount 获取提醒数量
func GetReminderCount(t *testing.T) int64 {
	t.Helper()
	var count int64
	db.DB().Model(&models.Reminder{}).Count(&count)
	return count
}

// GetPersonCount 获取人物数量
func GetPersonCount(t *testing.T) int64 {
	t.Helper()
	var count int64
	db.DB().Model(&models.Person{}).Count(&count)
	return count
}

