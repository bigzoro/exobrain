package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"exobrain/backend/internal/auth"
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// TestSetup 测试环境设置
type TestSetup struct {
	Router *gin.Engine
	Config *config.Config
	User   *models.User
	Token  string
	DB     *gorm.DB
}

// SetupTestEnv 设置测试环境（统一入口）
func SetupTestEnv(t *testing.T, options ...TestOption) *TestSetup {
	t.Helper()
	gin.SetMode(gin.TestMode)

	opts := &testOptions{
		migrateGraph:    true,
		migrateKnowledge: true,
		createUser:      true,
		useAuth:         true,
	}
	for _, opt := range options {
		opt(opts)
	}

	// 创建内存数据库
	d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetDBForTest(d)

	// 迁移表
	if err := models.AutoMigrate(db.DB()); err != nil {
		t.Fatalf("automigrate base: %v", err)
	}
	if opts.migrateGraph {
		if err := models.AutoMigrateGraph(db.DB()); err != nil {
			t.Fatalf("automigrate graph: %v", err)
		}
	}
	if opts.migrateKnowledge {
		if err := models.AutoMigrateKnowledge(db.DB()); err != nil {
			t.Fatalf("automigrate knowledge: %v", err)
		}
	}
	if err := db.DB().AutoMigrate(&models.Promise{}, &models.Contact{}, &models.Setting{}, &models.Folder{}); err != nil {
		t.Fatalf("automigrate extra: %v", err)
	}

	setup := &TestSetup{
		Router: gin.New(),
		Config: config.New(),
		DB:     d,
	}
	setup.Config.LLMEnabled = false // 测试时不使用 LLM

	// 创建测试用户
	if opts.createUser {
		user := models.User{
			Username: fmt.Sprintf("testuser_%s_%d", sanitizeTestName(t.Name()), time.Now().UnixNano()),
			Email:    fmt.Sprintf("test_%s_%d@example.com", sanitizeTestName(t.Name()), time.Now().UnixNano()),
			Password: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // password123
			IsActive: true,
		}
		if err := db.DB().Create(&user).Error; err != nil {
			t.Fatalf("create test user: %v", err)
		}
		setup.User = &user

		// 生成Token
		if token, err := auth.GenerateToken(user.ID, user.Username); err == nil {
			setup.Token = token
		}
	}

	// 设置认证中间件
	if opts.useAuth && setup.User != nil {
		setup.Router.Use(func(c *gin.Context) {
			c.Set("user_id", setup.User.ID)
			c.Set("username", setup.User.Username)
			c.Set("user", *setup.User)
			c.Next()
		})
	}

	return setup
}

// testOptions 测试选项
type testOptions struct {
	migrateGraph    bool
	migrateKnowledge bool
	createUser      bool
	useAuth         bool
}

// TestOption 测试选项函数
type TestOption func(*testOptions)

// WithoutGraphMigration 不迁移图谱表
func WithoutGraphMigration() TestOption {
	return func(o *testOptions) {
		o.migrateGraph = false
	}
}

// WithoutKnowledgeMigration 不迁移知识表
func WithoutKnowledgeMigration() TestOption {
	return func(o *testOptions) {
		o.migrateKnowledge = false
	}
}

// WithoutUser 不创建用户
func WithoutUser() TestOption {
	return func(o *testOptions) {
		o.createUser = false
	}
}

// WithoutAuth 不使用认证中间件
func WithoutAuth() TestOption {
	return func(o *testOptions) {
		o.useAuth = false
	}
}

// sanitizeTestName 清理测试名称，用于生成唯一标识符
func sanitizeTestName(name string) string {
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, " ", "_")
	return name
}

// DoJSONRequest 执行JSON请求
func (ts *TestSetup) DoJSONRequest(t *testing.T, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	return DoJSONRequest(t, ts.Router, method, path, body, ts.Token)
}

// DoJSONRequest 执行JSON请求（静态方法）
func DoJSONRequest(t *testing.T, r http.Handler, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	t.Helper()
	var buf *bytes.Reader
	if body != nil {
		bs, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		buf = bytes.NewReader(bs)
	} else {
		buf = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ParseResponse 解析响应
func ParseResponse(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("parse response: %v, body: %s", err, w.Body.String())
	}
	return resp
}

// ParseResponseEnvelope 解析响应信封
func ParseResponseEnvelope(t *testing.T, w *httptest.ResponseRecorder) ResponseEnvelope {
	t.Helper()
	var env ResponseEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("parse response envelope: %v, body: %s", err, w.Body.String())
	}
	return env
}

// ResponseEnvelope 响应信封
type ResponseEnvelope struct {
	Ok     bool            `json:"ok"`
	Data   json.RawMessage `json:"data"`
	Err    string          `json:"err"`
	Code   int             `json:"code,omitempty"`
	Details string         `json:"details,omitempty"`
}

// AssertSuccess 断言响应成功
func AssertSuccess(t *testing.T, w *httptest.ResponseRecorder, expectedCode int) {
	t.Helper()
	if w.Code != expectedCode {
		t.Errorf("expected status %d, got %d, body: %s", expectedCode, w.Code, w.Body.String())
	}
	env := ParseResponseEnvelope(t, w)
	if !env.Ok {
		t.Errorf("expected ok=true, got false, err: %s", env.Err)
	}
}

// AssertError 断言响应错误
func AssertError(t *testing.T, w *httptest.ResponseRecorder, expectedCode int) {
	t.Helper()
	if w.Code != expectedCode {
		t.Errorf("expected status %d, got %d, body: %s", expectedCode, w.Code, w.Body.String())
	}
	env := ParseResponseEnvelope(t, w)
	if env.Ok {
		t.Error("expected ok=false, got true")
	}
}

// Cleanup 清理测试数据
func (ts *TestSetup) Cleanup(t *testing.T) {
	t.Helper()
	// SQLite内存数据库会在连接关闭时自动清理
	// 这里可以添加其他清理逻辑
}

// AssertStatusCode 断言HTTP状态码
func AssertStatusCode(t *testing.T, w *httptest.ResponseRecorder, expectedCode int) {
	t.Helper()
	if w.Code != expectedCode {
		t.Errorf("expected status %d, got %d, body: %s", expectedCode, w.Code, w.Body.String())
	}
}

// AssertJSONContains 断言响应JSON包含指定字段
func AssertJSONContains(t *testing.T, w *httptest.ResponseRecorder, key string) {
	t.Helper()
	resp := ParseResponse(t, w)
	if _, exists := resp[key]; !exists {
		t.Errorf("expected response to contain key '%s', got: %v", key, resp)
	}
}

// AssertJSONValue 断言响应JSON字段值
func AssertJSONValue(t *testing.T, w *httptest.ResponseRecorder, key string, expected interface{}) {
	t.Helper()
	resp := ParseResponse(t, w)
	actual, exists := resp[key]
	if !exists {
		t.Errorf("key '%s' not found in response: %v", key, resp)
		return
	}
	if actual != expected {
		t.Errorf("expected %s=%v, got %v", key, expected, actual)
	}
}

// DoJSONRequestWithoutAuth 执行JSON请求（不使用认证）
func (ts *TestSetup) DoJSONRequestWithoutAuth(t *testing.T, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	return DoJSONRequest(t, ts.Router, method, path, body, "")
}

// DoJSONRequestWithToken 执行JSON请求（使用指定Token）
func (ts *TestSetup) DoJSONRequestWithToken(t *testing.T, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	t.Helper()
	return DoJSONRequest(t, ts.Router, method, path, body, token)
}

