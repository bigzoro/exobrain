package api

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/testutil"
)

// TestConcurrentCreateNotes 测试并发创建笔记
func TestConcurrentCreateNotes(t *testing.T) {
	setup := testutil.SetupTestEnv(t)
	api := setup.Router.Group("/api")
	cfg := setup.Config
	mountNotes(api, cfg)

	var wg sync.WaitGroup
	successCount := 0
	errorCount := 0
	var mu sync.Mutex

	// 并发创建10个笔记
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			req := map[string]interface{}{
				"title":  fmt.Sprintf("并发笔记%d", id),
				"raw":    fmt.Sprintf("并发内容%d", id),
				"source": "test",
			}
			w := setup.DoJSONRequest(t, "POST", "/api/notes", req)

			mu.Lock()
			if w.Code == http.StatusOK {
				successCount++
			} else {
				errorCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	if successCount != 10 {
		t.Errorf("expected 10 successful creations, got %d (errors: %d)", successCount, errorCount)
	}

	// 验证所有笔记都已创建
	var notes []models.Note
	db.DB().Find(&notes)
	if len(notes) != 10 {
		t.Errorf("expected 10 notes in database, got %d", len(notes))
	}
}

// TestConcurrentUpdateNote 测试并发更新笔记
func TestConcurrentUpdateNote(t *testing.T) {
	setup := testutil.SetupTestEnv(t)
	api := setup.Router.Group("/api")
	cfg := setup.Config
	mountNotes(api, cfg)

	// 先创建一个笔记
	factory := testutil.NewFactory()
	note := factory.CreateNote("原始标题", "原始内容", nil)

	var wg sync.WaitGroup
	updateCount := 0
	var mu sync.Mutex

	// 并发更新10次
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			req := map[string]interface{}{
				"title": fmt.Sprintf("更新标题%d", id),
			}
			w := setup.DoJSONRequest(t, "PATCH", fmt.Sprintf("/api/notes/%d", note.ID), req)

			mu.Lock()
			if w.Code == http.StatusOK {
				updateCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	// 所有更新应该都成功（虽然最终状态取决于最后一次更新）
	if updateCount != 10 {
		t.Errorf("expected 10 successful updates, got %d", updateCount)
	}

	// 验证笔记已更新（最终状态）
	var updatedNote models.Note
	db.DB().First(&updatedNote, note.ID)
	if updatedNote.Title == "原始标题" {
		t.Error("note should be updated")
	}
}

// TestConcurrentCreateReminders 测试并发创建提醒
func TestConcurrentCreateReminders(t *testing.T) {
	setup := testutil.SetupTestEnv(t)
	api := setup.Router.Group("/api")
	mountReminders(api)

	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex

	// 并发创建10个提醒
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			req := map[string]interface{}{
				"text": fmt.Sprintf("并发提醒%d", id),
				"when": time.Now().Add(time.Duration(id) * time.Hour).Format(time.RFC3339),
			}
			w := setup.DoJSONRequest(t, "POST", "/api/reminders", req)

			mu.Lock()
			if w.Code == http.StatusOK {
				successCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	if successCount != 10 {
		t.Errorf("expected 10 successful creations, got %d", successCount)
	}

	// 验证所有提醒都已创建
	var reminders []models.Reminder
	db.DB().Find(&reminders)
	if len(reminders) != 10 {
		t.Errorf("expected 10 reminders in database, got %d", len(reminders))
	}
}

// TestConcurrentUpdateReminder 测试并发更新提醒
func TestConcurrentUpdateReminder(t *testing.T) {
	setup := testutil.SetupTestEnv(t)
	api := setup.Router.Group("/api")
	mountReminders(api)

	// 先创建一个提醒
	factory := testutil.NewFactory()
	reminder := factory.CreateReminder("原始提醒", time.Now().Add(1*time.Hour))

	var wg sync.WaitGroup
	updateCount := 0
	var mu sync.Mutex

	// 并发更新10次
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			req := map[string]interface{}{
				"text": fmt.Sprintf("更新提醒%d", id),
			}
			w := setup.DoJSONRequest(t, "PATCH", fmt.Sprintf("/api/reminders/%d", reminder.ID), req)

			mu.Lock()
			if w.Code == http.StatusOK {
				updateCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	if updateCount != 10 {
		t.Errorf("expected 10 successful updates, got %d", updateCount)
	}
}

// TestConcurrentDeleteNote 测试并发删除笔记（应该只有一个成功）
func TestConcurrentDeleteNote(t *testing.T) {
	setup := testutil.SetupTestEnv(t)
	api := setup.Router.Group("/api")
	cfg := setup.Config
	mountNotes(api, cfg)

	// 创建10个笔记
	factory := testutil.NewFactory()
	noteIDs := make([]uint, 10)
	for i := 0; i < 10; i++ {
		note := factory.CreateNote(fmt.Sprintf("笔记%d", i), "内容", nil)
		noteIDs[i] = note.ID
	}

	var wg sync.WaitGroup
	deleteCount := 0
	var mu sync.Mutex

	// 并发删除同一个笔记（应该只有一个成功）
	noteID := noteIDs[0]
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := setup.DoJSONRequest(t, "DELETE", fmt.Sprintf("/api/notes/%d", noteID), nil)

			mu.Lock()
			if w.Code == http.StatusOK {
				deleteCount++
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	// 应该只有一个删除成功
	if deleteCount != 1 {
		t.Errorf("expected 1 successful deletion, got %d", deleteCount)
	}
}

// TestConcurrentReadWrite 测试并发读写
func TestConcurrentReadWrite(t *testing.T) {
	setup := testutil.SetupTestEnv(t)
	api := setup.Router.Group("/api")
	cfg := setup.Config
	mountNotes(api, cfg)

	// 创建一个笔记
	factory := testutil.NewFactory()
	note := factory.CreateNote("测试笔记", "测试内容", nil)

	var wg sync.WaitGroup
	readCount := 0
	writeCount := 0
	var mu sync.Mutex

	// 5个读操作
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := setup.DoJSONRequest(t, "GET", fmt.Sprintf("/api/notes/%d", note.ID), nil)

			mu.Lock()
			if w.Code == http.StatusOK {
				readCount++
			}
			mu.Unlock()
		}()
	}

	// 5个写操作
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			req := map[string]interface{}{
				"title": fmt.Sprintf("更新标题%d", id),
			}
			w := setup.DoJSONRequest(t, "PATCH", fmt.Sprintf("/api/notes/%d", note.ID), req)

			mu.Lock()
			if w.Code == http.StatusOK {
				writeCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	// 所有读操作应该成功
	if readCount != 5 {
		t.Errorf("expected 5 successful reads, got %d", readCount)
	}

	// 所有写操作应该成功
	if writeCount != 5 {
		t.Errorf("expected 5 successful writes, got %d", writeCount)
	}
}

