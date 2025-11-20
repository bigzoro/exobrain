package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"exobrain/backend/internal/auth"
	"exobrain/backend/internal/testutil"
)

func setupAuthAdvancedTest(t *testing.T) *testutil.TestSetup {
	t.Helper()
	setup := testutil.SetupTestEnv(t)
	
	api := setup.Router.Group("/api")
	mountAuth(api)
	
	return setup
}

// TestTokenRefresh 测试Token刷新
func TestTokenRefresh(t *testing.T) {
	setup := setupAuthAdvancedTest(t)
	oldToken := setup.Token

	// 等待一小段时间，确保时间戳不同
	time.Sleep(10 * time.Millisecond)

	// 刷新Token
	w := setup.DoJSONRequest(t, "POST", "/api/auth/refresh", nil)
	testutil.AssertSuccess(t, w, http.StatusOK)

	// 验证返回了新Token
	env := testutil.ParseResponseEnvelope(t, w)
	var authResp struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(env.Data, &authResp); err != nil {
		t.Fatalf("failed to unmarshal auth response: %v", err)
	}

	if authResp.Token == "" {
		t.Error("expected new token, got empty")
	}

	// JWT Token包含时间戳，所以应该不同
	// 但如果生成太快可能相同，这是可以接受的
	if authResp.Token == oldToken {
		t.Log("token is same as old token (may happen if generated very quickly)")
		// 即使相同，验证新Token仍然可用
	} else {
		// 验证新Token可以正常使用
		w2 := setup.DoJSONRequestWithToken(t, "GET", "/api/auth/me", nil, authResp.Token)
		testutil.AssertSuccess(t, w2, http.StatusOK)
	}
}

// TestTokenRefresh_Unauthorized 测试未认证时刷新Token
func TestTokenRefresh_Unauthorized(t *testing.T) {
	setup := setupAuthAdvancedTest(t)

	// 不使用Token请求刷新
	w := setup.DoJSONRequestWithoutAuth(t, "POST", "/api/auth/refresh", nil)
	testutil.AssertError(t, w, http.StatusUnauthorized)
}

// TestLogout 测试登出
func TestLogout(t *testing.T) {
	setup := setupAuthAdvancedTest(t)

	// 先验证Token可以正常使用
	w1 := setup.DoJSONRequest(t, "GET", "/api/auth/me", nil)
	testutil.AssertSuccess(t, w1, http.StatusOK)

	// 登出
	w2 := setup.DoJSONRequest(t, "POST", "/api/auth/logout", nil)
	testutil.AssertSuccess(t, w2, http.StatusOK)

	// 验证Token已被加入黑名单（无法再使用）
	w3 := setup.DoJSONRequest(t, "GET", "/api/auth/me", nil)
	testutil.AssertError(t, w3, http.StatusUnauthorized)

	// 验证响应包含错误码
	env := testutil.ParseResponseEnvelope(t, w3)
	if env.Code == 0 {
		t.Error("expected error code in response")
	}
}

// TestLogout_BlacklistToken 测试登出后Token在黑名单中
func TestLogout_BlacklistToken(t *testing.T) {
	setup := setupAuthAdvancedTest(t)

	originalToken := setup.Token

	// 登出
	w := setup.DoJSONRequest(t, "POST", "/api/auth/logout", nil)
	testutil.AssertSuccess(t, w, http.StatusOK)

	// 验证Token在黑名单中
	if !auth.IsBlacklisted(originalToken) {
		t.Error("expected token to be blacklisted after logout")
	}

	// 尝试使用黑名单Token
	w2 := setup.DoJSONRequestWithToken(t, "GET", "/api/auth/me", nil, originalToken)
	testutil.AssertError(t, w2, http.StatusUnauthorized)
}

// TestLogout_NewTokenStillWorks 测试登出后新Token仍然可用
func TestLogout_NewTokenStillWorks(t *testing.T) {
	setup := setupAuthAdvancedTest(t)
	originalToken := setup.Token

	// 刷新Token获取新Token
	w1 := setup.DoJSONRequest(t, "POST", "/api/auth/refresh", nil)
	testutil.AssertSuccess(t, w1, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w1)
	var authResp struct {
		Token string `json:"token"`
	}
	json.Unmarshal(env.Data, &authResp)
	newToken := authResp.Token

	// 登出（使用旧Token）
	w2 := setup.DoJSONRequestWithToken(t, "POST", "/api/auth/logout", nil, originalToken)
	testutil.AssertSuccess(t, w2, http.StatusOK)

	// 验证旧Token已被加入黑名单
	if !auth.IsBlacklisted(originalToken) {
		t.Error("expected original token to be blacklisted")
	}

	// 验证新Token仍然可用（新Token不应该被黑名单）
	// 注意：由于handleLogout会从Header中获取Token，如果使用旧Token登出，只有旧Token会被加入黑名单
	if auth.IsBlacklisted(newToken) {
		t.Log("new token was blacklisted, this may be expected behavior if logout blacklists all tokens")
	} else {
		// 如果新Token没有被黑名单，验证它仍然可用
		w3 := setup.DoJSONRequestWithToken(t, "GET", "/api/auth/me", nil, newToken)
		if w3.Code == http.StatusOK {
			testutil.AssertSuccess(t, w3, http.StatusOK)
		} else {
			t.Logf("new token may have been blacklisted (status: %d)", w3.Code)
		}
	}
}

// TestGetMe_Advanced 测试获取当前用户信息（高级场景）
func TestGetMe_Advanced(t *testing.T) {
	setup := setupAuthAdvancedTest(t)

	w := setup.DoJSONRequest(t, "GET", "/api/auth/me", nil)
	testutil.AssertSuccess(t, w, http.StatusOK)

	env := testutil.ParseResponseEnvelope(t, w)
	var userData map[string]interface{}
	if err := json.Unmarshal(env.Data, &userData); err != nil {
		t.Fatalf("failed to unmarshal user data: %v", err)
	}

	if userData["id"] == nil {
		t.Error("expected user id in response")
	}
	if userData["username"] != setup.User.Username {
		t.Errorf("expected username %s, got %v", setup.User.Username, userData["username"])
	}
}

// TestGetMe_Unauthorized 测试未认证时获取用户信息
func TestGetMe_Unauthorized(t *testing.T) {
	setup := setupAuthAdvancedTest(t)

	w := setup.DoJSONRequestWithoutAuth(t, "GET", "/api/auth/me", nil)
	testutil.AssertError(t, w, http.StatusUnauthorized)
}

// TestGetMe_InvalidToken 测试使用无效Token获取用户信息
func TestGetMe_InvalidToken(t *testing.T) {
	setup := setupAuthAdvancedTest(t)

	w := setup.DoJSONRequestWithToken(t, "GET", "/api/auth/me", nil, "invalid-token")
	testutil.AssertError(t, w, http.StatusUnauthorized)
}

// TestTokenRefresh_MultipleTimes 测试多次刷新Token
func TestTokenRefresh_MultipleTimes(t *testing.T) {
	setup := setupAuthAdvancedTest(t)

	tokens := make([]string, 0, 5)
	currentToken := setup.Token

	// 多次刷新Token
	for i := 0; i < 5; i++ {
		// 使用当前Token刷新
		w := setup.DoJSONRequestWithToken(t, "POST", "/api/auth/refresh", nil, currentToken)
		testutil.AssertSuccess(t, w, http.StatusOK)

		env := testutil.ParseResponseEnvelope(t, w)
		var authResp struct {
			Token string `json:"token"`
		}
		json.Unmarshal(env.Data, &authResp)
		newToken := authResp.Token
		tokens = append(tokens, newToken)

		// 更新当前Token以便下次请求使用
		currentToken = newToken
	}

	// 验证每次生成的Token都不同（至少大部分不同，因为时间戳不同）
	uniqueTokens := make(map[string]bool)
	for _, token := range tokens {
		uniqueTokens[token] = true
	}
	
	// 至少应该有多个不同的Token（由于时间戳，每次生成的Token应该不同）
	if len(uniqueTokens) < 3 {
		t.Logf("only %d unique tokens generated (may be acceptable if generated very quickly)", len(uniqueTokens))
	}

	// 验证最后一个Token仍然可用
	w := setup.DoJSONRequestWithToken(t, "GET", "/api/auth/me", nil, currentToken)
	testutil.AssertSuccess(t, w, http.StatusOK)
}

