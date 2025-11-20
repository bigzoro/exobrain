package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/service"
	"exobrain/backend/internal/util"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupChatAskTest(t *testing.T) (*gin.Engine, *config.Config) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	// 创建内存数据库
	d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetDBForTest(d)

	// 迁移所有表
	if err := models.AutoMigrate(db.DB()); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	if err := models.AutoMigrateGraph(db.DB()); err != nil {
		t.Fatalf("graph migrate: %v", err)
	}
	if err := models.AutoMigrateKnowledge(db.DB()); err != nil {
		t.Fatalf("knowledge migrate: %v", err)
	}

	// 创建测试用户
	user := models.User{
		Username: "testuser_chat_" + strings.ReplaceAll(t.Name(), "/", "_"),
		Email:    "test_chat_" + strings.ReplaceAll(t.Name(), "/", "_") + "@example.com",
		Password: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
		IsActive: true,
	}
	db.DB().Create(&user)

	// 创建路由
	r := gin.New()
	api := r.Group("/api")
	api.Use(func(c *gin.Context) {
		c.Set("user_id", user.ID)
		c.Set("username", user.Username)
		c.Next()
	})

	cfg := config.New()
	cfg.LLMEnabled = false // 测试时不使用 LLM
	mountChatAsk(api, cfg)

	return r, cfg
}

// TestPersonExtractionFromReminder 测试从提醒文本中提取人物
func TestPersonExtractionFromReminder(t *testing.T) {
	setupChatAskTest(t)

	testCases := []struct {
		name           string
		reminderText   string
		expectedPeople []string
		notExpected    []string // 不应该提取的人物
	}{
		{
			name:           "基本人物提取-给小李打电话",
			reminderText:   "给小李打电话",
			expectedPeople: []string{"小李"},
			notExpected:    []string{"电话", "给小李打", "打", "给"},
		},
		{
			name:           "多个人物-和张三李四开会",
			reminderText:   "和张三、李四开会",
			expectedPeople: []string{"张三", "李四"},
			notExpected:    []string{"开会", "和", "李四开会"},
		},
		{
			name:           "带动作词-给王五发邮件",
			reminderText:   "给王五发邮件",
			expectedPeople: []string{"王五"},
			notExpected:    []string{"发邮件", "邮件", "发", "给王五发"},
		},
		{
			name:           "复杂句式-和小赵小钱小孙见面",
			reminderText:   "和小赵、小钱、小孙见面",
			expectedPeople: []string{"小赵", "小钱", "小孙"},
			notExpected:    []string{"见面", "和", "小赵小钱"},
		},
		{
			name:           "包含时间-明天给小李打电话",
			reminderText:   "明天给小李打电话",
			expectedPeople: []string{"小李"},
			notExpected:    []string{"明天", "电话", "给小李打"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 清空 people 表
			db.DB().Where("1 = 1").Delete(&models.Person{})

			// 创建提醒
			reminder := &models.Reminder{
				Text:    tc.reminderText,
				WhenAt:  time.Now().Add(24 * time.Hour),
				Channel: "app",
				Status:  "pending",
			}
			if err := db.DB().Create(reminder).Error; err != nil {
				t.Fatalf("create reminder failed: %v", err)
			}

			// 调用 AutoEdgesForReminder
			service.AutoEdgesForReminder(reminder.ID, nil, tc.reminderText)

			// 检查提取的人物
			var people []models.Person
			if err := db.DB().Find(&people).Error; err != nil {
				t.Fatalf("query people failed: %v", err)
			}

			// 验证预期的人物都被提取
			peopleMap := make(map[string]bool)
			for _, p := range people {
				peopleMap[p.Name] = true
			}

			for _, expected := range tc.expectedPeople {
				if !peopleMap[expected] {
					t.Errorf("expected person '%s' not found. Found: %v", expected, getPeopleNames(people))
				}
			}

			// 验证不应该提取的人物
			for _, notExpected := range tc.notExpected {
				if peopleMap[notExpected] {
					t.Errorf("unexpected person '%s' was extracted. Found: %v", notExpected, getPeopleNames(people))
				}
			}

			// 验证人物数量
			if len(people) != len(tc.expectedPeople) {
				t.Errorf("expected %d people, got %d. Found: %v", len(tc.expectedPeople), len(people), getPeopleNames(people))
			}
		})
	}
}

// TestExtractReminderFromText 测试提醒内容提取
func TestExtractReminderFromText(t *testing.T) {
	loc := time.Local
	now := time.Now().In(loc)

	testCases := []struct {
		name           string
		input          string
		expectedText   string // 期望提取的文本（部分匹配即可）
		shouldHaveTime bool
		shouldNotHave  []string // 不应该包含的文本
	}{
		{
			name:           "基本提取-给小李打电话",
			input:          "帮我记一下后天晚上 8 点给小李打电话",
			expectedText:   "给小李打电话",
			shouldHaveTime: true,
			shouldNotHave:  []string{"电话", "帮我记一", "后天晚上"},
		},
		{
			name:           "复杂时间-下周一上午9点开会",
			input:          "下周一上午 9 点开会",
			expectedText:   "开会",
			shouldHaveTime: true,
			shouldNotHave:  []string{"下周一", "上午", "9点"},
		},
		{
			name:           "多个动作-给客户发邮件",
			input:          "明天下午 2 点给客户发邮件",
			expectedText:   "给客户发邮件",
			shouldHaveTime: true,
			shouldNotHave:  []string{"邮件", "明天下午"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			when, text, found := extractReminderFromText(tc.input, now, loc)

			if tc.shouldHaveTime && (when == nil || !found) {
				t.Errorf("expected to extract time, but got when=%v, found=%v", when, found)
			}

			if !found {
				return
			}

			// 检查文本是否包含预期内容
			if tc.expectedText != "" && !strings.Contains(text, tc.expectedText) {
				t.Errorf("expected text to contain '%s', got '%s'", tc.expectedText, text)
			}

			// 检查不应该包含的内容
			for _, notHave := range tc.shouldNotHave {
				if strings.Contains(text, notHave) {
					t.Errorf("text should not contain '%s', but got '%s'", notHave, text)
				}
			}

			// 检查是否有乱码（包含非打印字符或乱码）
			if hasInvalidChars(text) {
				t.Errorf("text contains invalid characters: %q", text)
			}
		})
	}
}

// TestChatAskCreateReminder 测试通过聊天创建提醒
func TestChatAskCreateReminder(t *testing.T) {
	r, _ := setupChatAskTest(t)

	testCases := []struct {
		name           string
		query          string
		useLLM         bool
		shouldCreate   bool
		expectedPeople []string
		notExpected    []string
	}{
		{
			name:           "不使用LLM-给小李打电话",
			query:          "帮我记一下后天晚上 8 点给小李打电话",
			useLLM:         false,
			shouldCreate:   true,
			expectedPeople: []string{"小李"},
			notExpected:    []string{"电话", "给小李打", "帮我记一"},
		},
		{
			name:           "不使用LLM-和多人开会",
			query:          "明天下午 3 点和张三、李四开会",
			useLLM:         false,
			shouldCreate:   true,
			expectedPeople: []string{"张三", "李四"},
			notExpected:    []string{"开会", "明天下午"},
		},
		{
			name:         "查询日程-不应创建",
			query:        "明天有什么安排？",
			useLLM:       false,
			shouldCreate: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 清空数据
			db.DB().Where("1 = 1").Delete(&models.Reminder{})
			db.DB().Where("1 = 1").Delete(&models.Person{})
			db.DB().Where("1 = 1").Delete(&models.ChatThread{})
			db.DB().Where("1 = 1").Delete(&models.ChatMessage{})

			// 发送请求
			reqBody := map[string]interface{}{
				"query":   tc.query,
				"use_llm": tc.useLLM,
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest("POST", "/api/chat/ask", bytes.NewReader(body))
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

			// 检查是否创建了提醒
			var reminders []models.Reminder
			db.DB().Find(&reminders)

			if tc.shouldCreate {
				if len(reminders) == 0 {
					t.Error("expected reminder to be created, but none found")
				} else {
					// 检查提醒文本
					reminderText := reminders[0].Text
					if reminderText == "" {
						t.Error("reminder text is empty")
					}

					// 检查是否有乱码
					if hasInvalidChars(reminderText) {
						t.Errorf("reminder text contains invalid characters: %q", reminderText)
					}

					// 检查人物提取
					if len(tc.expectedPeople) > 0 {
						var people []models.Person
						db.DB().Find(&people)
						peopleMap := make(map[string]bool)
						for _, p := range people {
							peopleMap[p.Name] = true
						}

						for _, expected := range tc.expectedPeople {
							if !peopleMap[expected] {
								t.Errorf("expected person '%s' not found. Found: %v", expected, getPeopleNames(people))
							}
						}

						for _, notExpected := range tc.notExpected {
							if peopleMap[notExpected] {
								t.Errorf("unexpected person '%s' was extracted. Found: %v", notExpected, getPeopleNames(people))
							}
						}
					}
				}
			} else {
				if len(reminders) > 0 {
					t.Errorf("expected no reminder to be created, but found %d", len(reminders))
				}
			}
		})
	}
}

// TestExtractPeopleAll 测试人物提取函数
func TestExtractPeopleAll(t *testing.T) {
	testCases := []struct {
		name           string
		input          string
		expectedPeople []string
		notExpected    []string
	}{
		{
			name:           "给小李打电话",
			input:          "给小李打电话",
			expectedPeople: []string{"小李"},
			notExpected:    []string{"电话", "给小李打", "打", "给"},
		},
		{
			name:           "和多人开会",
			input:          "和张三、李四开会",
			expectedPeople: []string{"张三", "李四"},
			notExpected:    []string{"开会", "和"},
		},
		{
			name:           "给王五发邮件",
			input:          "给王五发邮件",
			expectedPeople: []string{"王五"},
			notExpected:    []string{"发邮件", "邮件", "发"},
		},
		{
			name:           "复杂句式",
			input:          "和小赵、小钱、小孙见面",
			expectedPeople: []string{"小赵", "小钱", "小孙"},
			notExpected:    []string{"见面", "和"},
		},
		{
			name:           "包含时间词",
			input:          "明天给小李打电话",
			expectedPeople: []string{"小李"},
			notExpected:    []string{"明天", "电话"},
		},
		{
			name:           "不应提取动作词",
			input:          "打电话给客户",
			expectedPeople: []string{}, // "客户"是泛称，不应该提取
			notExpected:    []string{"电话", "打", "客户"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := util.ExtractPeopleAll(tc.input)

			// 转换为 map 方便查找
			resultMap := make(map[string]bool)
			for _, name := range result {
				resultMap[name] = true
			}

			// 验证预期的人物
			for _, expected := range tc.expectedPeople {
				if !resultMap[expected] {
					t.Errorf("expected person '%s' not found. Got: %v", expected, result)
				}
			}

			// 验证不应该提取的人物
			for _, notExpected := range tc.notExpected {
				if resultMap[notExpected] {
					t.Errorf("unexpected person '%s' was extracted. Got: %v", notExpected, result)
				}
			}
		})
	}
}

// TestReminderContentExtraction 测试提醒内容提取的完整性
func TestReminderContentExtraction(t *testing.T) {
	loc := time.Local
	now := time.Now().In(loc)

	testCases := []struct {
		name         string
		input        string
		shouldContain string
		shouldNotContain []string
	}{
		{
			name:          "完整短语提取",
			input:         "帮我记一下后天晚上 8 点给小李打电话",
			shouldContain: "给小李打电话",
			shouldNotContain: []string{"电话", "帮我记一", "后天晚上 8 点"},
		},
		{
			name:          "多个动作",
			input:         "明天下午 2 点给客户发邮件，然后 4 点开会",
			shouldContain: "给客户发邮件",
			shouldNotContain: []string{"明天下午", "2点", "然后"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, text, found := extractReminderFromText(tc.input, now, loc)

			if !found {
				t.Skip("time not extracted, skipping content test")
				return
			}

			// 检查应该包含的内容
			if tc.shouldContain != "" && !strings.Contains(text, tc.shouldContain) {
				t.Errorf("expected text to contain '%s', got '%s'", tc.shouldContain, text)
			}

			// 检查不应该包含的内容
			for _, notContain := range tc.shouldNotContain {
				if strings.Contains(text, notContain) {
					t.Errorf("text should not contain '%s', but got '%s'", notContain, text)
				}
			}

			// 检查乱码
			if hasInvalidChars(text) {
				t.Errorf("text contains invalid characters: %q", text)
			}
		})
	}
}

// 辅助函数

func getPeopleNames(people []models.Person) []string {
	names := make([]string, len(people))
	for i, p := range people {
		names[i] = p.Name
	}
	return names
}

// hasInvalidChars 检查字符串是否包含无效字符（乱码）
func hasInvalidChars(s string) bool {
	for _, r := range s {
		// 检查是否是乱码字符（替换字符或控制字符，但排除常见的空白字符）
		if r == 0xFFFD || (r < 32 && r != '\n' && r != '\r' && r != '\t') {
			return true
		}
		// 检查是否包含明显的乱码模式（如连续的非中文字符和特殊符号）
	}
	return false
}

