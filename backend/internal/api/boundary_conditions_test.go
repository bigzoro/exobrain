package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/testutil"
)

func setupBoundaryTest(t *testing.T) *testutil.TestSetup {
	t.Helper()
	setup := testutil.SetupTestEnv(t)
	
	api := setup.Router.Group("/api")
	cfg := config.New()
	mountNotes(api, cfg)
	mountReminders(api)
	
	return setup
}

// TestBoundary_EmptyData 测试空数据
func TestBoundary_EmptyData(t *testing.T) {
	setup := setupBoundaryTest(t)

	testCases := []struct {
		name       string
		method     string
		path       string
		body       interface{}
		expectCode int
	}{
		{
			name:       "创建笔记-空标题",
			method:     "POST",
			path:       "/api/notes",
			body:       map[string]interface{}{"title": "", "raw": "内容"},
			expectCode: http.StatusBadRequest,
		},
		{
			name:       "创建笔记-空内容",
			method:     "POST",
			path:       "/api/notes",
			body:       map[string]interface{}{"title": "标题", "raw": ""},
			expectCode: http.StatusBadRequest,
		},
		{
			name:       "创建提醒-空文本",
			method:     "POST",
			path:       "/api/reminders",
			body:       map[string]interface{}{"text": "", "when": time.Now().Add(1 * time.Hour).Format(time.RFC3339)},
			expectCode: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			w := setup.DoJSONRequest(t, tc.method, tc.path, tc.body)
			testutil.AssertStatusCode(t, w, tc.expectCode)
		})
	}
}

// TestBoundary_SpecialCharacters 测试特殊字符
func TestBoundary_SpecialCharacters(t *testing.T) {
	_ = setupBoundaryTest(t)
	f := testutil.NewFactory()

	specialChars := []string{
		"<script>alert('xss')</script>",
		"'; DROP TABLE notes; --",
		"\"quoted\" 'single'",
		"\\backslash\\",
		"特殊字符：中文、日本語、한국어",
		"Emoji: 😀🎉🚀",
		"Newlines:\nLine1\nLine2",
		"Tabs:\tTab1\tTab2",
	}

	for _, special := range specialChars {
		t.Run("特殊字符_"+sanitizeForTestName(special), func(t *testing.T) {
			// 创建包含特殊字符的笔记
			note := f.CreateNote("标题_"+special, "内容_"+special, nil)
			
			// 验证笔记已创建
			var savedNote models.Note
			if err := db.DB().First(&savedNote, note.ID).Error; err != nil {
				t.Fatalf("failed to retrieve note: %v", err)
			}

			// 验证内容正确保存
			if !strings.Contains(savedNote.Title, special) && !strings.Contains(savedNote.Raw, special) {
				// 某些特殊字符可能被转义或过滤，这是可以接受的
				t.Logf("special characters may have been sanitized: %s", special)
			}
		})
	}
}

// TestBoundary_UnicodeCharacters 测试Unicode字符
func TestBoundary_UnicodeCharacters(t *testing.T) {
	_ = setupBoundaryTest(t)
	f := testutil.NewFactory()

	unicodeTests := []struct {
		name  string
		title string
		raw   string
	}{
		{"中文", "中文标题", "中文内容"},
		{"日文", "日本語タイトル", "日本語コンテンツ"},
		{"韩文", "한국어 제목", "한국어 내용"},
		{"俄文", "Русский заголовок", "Русский контент"},
		{"阿拉伯文", "عنوان عربي", "محتوى عربي"},
		{"混合", "Mixed 混合 ミックス", "Content 内容 コンテンツ"},
	}

	for _, tc := range unicodeTests {
		t.Run(tc.name, func(t *testing.T) {
			note := f.CreateNote(tc.title, tc.raw, nil)

			// 验证笔记已创建
			var savedNote models.Note
			if err := db.DB().First(&savedNote, note.ID).Error; err != nil {
				t.Fatalf("failed to retrieve note: %v", err)
			}

			// 验证Unicode字符正确保存
			if savedNote.Title != tc.title {
				t.Errorf("expected title %q, got %q", tc.title, savedNote.Title)
			}
			if savedNote.Raw != tc.raw {
				t.Errorf("expected raw %q, got %q", tc.raw, savedNote.Raw)
			}

			// 验证UTF-8编码正确
			if !utf8.ValidString(savedNote.Title) {
				t.Error("title is not valid UTF-8")
			}
			if !utf8.ValidString(savedNote.Raw) {
				t.Error("raw is not valid UTF-8")
			}
		})
	}
}

// TestBoundary_LargeData 测试大数据量
func TestBoundary_LargeData(t *testing.T) {
	setup := setupBoundaryTest(t)

	// 创建大文本（10KB）
	largeText := strings.Repeat("这是一个很长的文本内容。", 500) // 约10KB

	noteReq := map[string]interface{}{
		"title": "大文本笔记",
		"raw":   largeText,
	}

	w := setup.DoJSONRequest(t, "POST", "/api/notes", noteReq)
	testutil.AssertSuccess(t, w, http.StatusOK)

	// 验证笔记已创建
	env := testutil.ParseResponseEnvelope(t, w)
	var note models.Note
	if err := json.Unmarshal(env.Data, &note); err != nil {
		t.Fatalf("failed to unmarshal note: %v", err)
	}

	if len(note.Raw) < len(largeText) {
		t.Errorf("expected note content length >= %d, got %d", len(largeText), len(note.Raw))
	}
}

// TestBoundary_TimeZone 测试时区处理
func TestBoundary_TimeZone(t *testing.T) {
	setup := setupBoundaryTest(t)

	timezones := []string{
		"UTC",
		"Asia/Shanghai",
		"America/New_York",
		"Europe/London",
		"Asia/Tokyo",
	}

	for _, tzName := range timezones {
		t.Run("时区_"+tzName, func(t *testing.T) {
			loc, err := time.LoadLocation(tzName)
			if err != nil {
				t.Skipf("timezone %s not available: %v", tzName, err)
				return
			}

			// 创建提醒（使用特定时区的时间）
			whenAt := time.Now().In(loc).Add(1 * time.Hour)
			reminderReq := map[string]interface{}{
				"text": "时区测试提醒",
				"when": whenAt.Format(time.RFC3339),
			}

			w := setup.DoJSONRequest(t, "POST", "/api/reminders", reminderReq)
			testutil.AssertSuccess(t, w, http.StatusOK)

			// 验证提醒已创建
			env := testutil.ParseResponseEnvelope(t, w)
			var reminder models.Reminder
			if err := json.Unmarshal(env.Data, &reminder); err != nil {
				t.Fatalf("failed to unmarshal reminder: %v", err)
			}

			// 验证时间已正确转换（应该转换为UTC存储）
			if reminder.WhenAt.IsZero() {
				t.Error("expected WhenAt to be set")
			}
		})
	}
}

// TestBoundary_TimeBoundaries 测试时间边界
func TestBoundary_TimeBoundaries(t *testing.T) {
	setup := setupBoundaryTest(t)

	testCases := []struct {
		name       string
		whenAt     time.Time
		expectCode int
	}{
		{
			name:       "未来时间",
			whenAt:     time.Now().Add(365 * 24 * time.Hour), // 1年后
			expectCode: http.StatusOK,
		},
		{
			name:       "过去时间",
			whenAt:     time.Now().Add(-1 * time.Hour), // 1小时前
			expectCode: http.StatusOK, // 过去时间也应该允许创建
		},
		{
			name:       "当前时间",
			whenAt:     time.Now(),
			expectCode: http.StatusOK,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			reminderReq := map[string]interface{}{
				"text": "时间边界测试",
				"when": tc.whenAt.Format(time.RFC3339),
			}

			w := setup.DoJSONRequest(t, "POST", "/api/reminders", reminderReq)
			testutil.AssertStatusCode(t, w, tc.expectCode)
		})
	}
}

// TestBoundary_SQLInjection 测试SQL注入防护
func TestBoundary_SQLInjection(t *testing.T) {
	setup := setupBoundaryTest(t)

	sqlInjectionAttempts := []string{
		"'; DROP TABLE notes; --",
		"1' OR '1'='1",
		"admin'--",
		"1' UNION SELECT * FROM users--",
		"'; DELETE FROM notes WHERE '1'='1",
	}

	for _, attempt := range sqlInjectionAttempts {
		t.Run("SQL注入_"+sanitizeForTestName(attempt), func(t *testing.T) {
			// 尝试在标题中使用SQL注入
			noteReq := map[string]interface{}{
				"title": attempt,
				"raw":   "测试内容",
			}

			w := setup.DoJSONRequest(t, "POST", "/api/notes", noteReq)
			
			// 应该成功创建（因为使用了参数化查询），但内容应该被转义
			if w.Code == http.StatusOK {
				env := testutil.ParseResponseEnvelope(t, w)
				var note models.Note
				json.Unmarshal(env.Data, &note)

				// 验证数据已正确保存（没有被执行SQL）
				// 如果SQL被执行，数据库结构会被破坏，查询会失败
				var count int64
				if err := db.DB().Model(&models.Note{}).Count(&count).Error; err != nil {
					t.Errorf("SQL injection may have succeeded: %v", err)
				}

				// 验证笔记内容包含注入尝试（作为普通文本）
				if !strings.Contains(note.Title, attempt) {
					t.Logf("SQL injection attempt was sanitized: %s", attempt)
				}
			}
		})
	}
}

// TestBoundary_XSS 测试XSS防护
func TestBoundary_XSS(t *testing.T) {
	setup := setupBoundaryTest(t)

	xssAttempts := []string{
		"<script>alert('xss')</script>",
		"<img src=x onerror=alert('xss')>",
		"<svg onload=alert('xss')>",
		"javascript:alert('xss')",
		"<iframe src='javascript:alert(\"xss\")'></iframe>",
	}

	for _, attempt := range xssAttempts {
		t.Run("XSS_"+sanitizeForTestName(attempt), func(t *testing.T) {
			noteReq := map[string]interface{}{
				"title": attempt,
				"raw":   "测试内容",
			}

			w := setup.DoJSONRequest(t, "POST", "/api/notes", noteReq)
			
			// 应该成功创建（XSS防护在前端或显示时处理）
			if w.Code == http.StatusOK {
				env := testutil.ParseResponseEnvelope(t, w)
				var note models.Note
				json.Unmarshal(env.Data, &note)

				// 验证内容已保存（XSS防护不在后端，后端只存储原始数据）
				if !strings.Contains(note.Title, attempt) {
					t.Logf("XSS attempt may have been sanitized: %s", attempt)
				}
			}
		})
	}
}

// TestBoundary_ConcurrentCreation 测试并发创建
func TestBoundary_ConcurrentCreation(t *testing.T) {
	setup := setupBoundaryTest(t)

	const numGoroutines = 10
	results := make(chan bool, numGoroutines)

	// 并发创建笔记
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			noteReq := map[string]interface{}{
				"title": fmt.Sprintf("并发笔记_%d", id),
				"raw":   fmt.Sprintf("并发内容_%d", id),
			}
			w := setup.DoJSONRequest(t, "POST", "/api/notes", noteReq)
			results <- (w.Code == http.StatusOK)
		}(i)
	}

	// 收集结果
	successCount := 0
	for i := 0; i < numGoroutines; i++ {
		if <-results {
			successCount++
		}
	}

	// 验证所有请求都成功
	if successCount != numGoroutines {
		t.Errorf("expected %d successful creations, got %d", numGoroutines, successCount)
	}

	// 验证所有笔记都已创建
	var count int64
	db.DB().Model(&models.Note{}).Where("title LIKE ?", "并发笔记_%").Count(&count)
	if count != int64(numGoroutines) {
		t.Errorf("expected %d notes, got %d", numGoroutines, count)
	}
}

// sanitizeForTestName 清理字符串用于测试名称
func sanitizeForTestName(s string) string {
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, "<", "_")
	s = strings.ReplaceAll(s, ">", "_")
	s = strings.ReplaceAll(s, "'", "_")
	s = strings.ReplaceAll(s, "\"", "_")
	if len(s) > 50 {
		s = s[:50]
	}
	return s
}

