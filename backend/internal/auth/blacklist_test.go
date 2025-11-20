package auth

import (
	"testing"
	"time"
)

func TestAddToBlacklist(t *testing.T) {
	ClearBlacklist()

	token := "test-token-123"
	expiresAt := time.Now().Add(1 * time.Hour)

	AddToBlacklist(token, expiresAt)

	if !IsBlacklisted(token) {
		t.Error("token should be blacklisted")
	}
}

func TestIsBlacklisted_NotBlacklisted(t *testing.T) {
	ClearBlacklist()

	token := "test-token-456"

	if IsBlacklisted(token) {
		t.Error("token should not be blacklisted")
	}
}

func TestIsBlacklisted_Expired(t *testing.T) {
	ClearBlacklist()

	token := "test-token-789"
	// 使用已过期的时间
	expiresAt := time.Now().Add(-1 * time.Hour)

	AddToBlacklist(token, expiresAt)

	// 等待一下，让缓存过期
	time.Sleep(100 * time.Millisecond)

	// 由于TTL为负，token不会被添加到黑名单
	// 或者如果被添加了，应该很快过期
	if IsBlacklisted(token) {
		// 如果还在黑名单中，等待更长时间
		time.Sleep(2 * time.Second)
		if IsBlacklisted(token) {
			t.Error("expired token should not be blacklisted")
		}
	}
}

func TestRemoveFromBlacklist(t *testing.T) {
	ClearBlacklist()

	token := "test-token-remove"
	expiresAt := time.Now().Add(1 * time.Hour)

	AddToBlacklist(token, expiresAt)

	if !IsBlacklisted(token) {
		t.Error("token should be blacklisted")
	}

	RemoveFromBlacklist(token)

	if IsBlacklisted(token) {
		t.Error("token should not be blacklisted after removal")
	}
}

func TestClearBlacklist(t *testing.T) {
	ClearBlacklist()

	// 添加多个token
	tokens := []string{"token1", "token2", "token3"}
	expiresAt := time.Now().Add(1 * time.Hour)

	for _, token := range tokens {
		AddToBlacklist(token, expiresAt)
	}

	// 验证都在黑名单中
	for _, token := range tokens {
		if !IsBlacklisted(token) {
			t.Errorf("token %s should be blacklisted", token)
		}
	}

	// 清空黑名单
	ClearBlacklist()

	// 验证都不在黑名单中
	for _, token := range tokens {
		if IsBlacklisted(token) {
			t.Errorf("token %s should not be blacklisted after clear", token)
		}
	}
}

func TestBlacklist_MultipleTokens(t *testing.T) {
	ClearBlacklist()

	tokens := []string{"token1", "token2", "token3"}
	expiresAt := time.Now().Add(1 * time.Hour)

	for _, token := range tokens {
		AddToBlacklist(token, expiresAt)
	}

	// 验证所有token都在黑名单中
	for _, token := range tokens {
		if !IsBlacklisted(token) {
			t.Errorf("token %s should be blacklisted", token)
		}
	}
}

