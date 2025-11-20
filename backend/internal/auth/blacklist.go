package auth

import (
	"sync"
	"time"

	"github.com/patrickmn/go-cache"
)

var (
	blacklist *cache.Cache
	once      sync.Once
)

// InitBlacklist 初始化Token黑名单
func InitBlacklist() {
	once.Do(func() {
		// 默认过期时间：7天（与Token有效期一致）
		// 清理间隔：1小时
		blacklist = cache.New(7*24*time.Hour, 1*time.Hour)
	})
}

// AddToBlacklist 将Token添加到黑名单
func AddToBlacklist(token string, expiresAt time.Time) {
	InitBlacklist()
	
	// 计算过期时间
	ttl := time.Until(expiresAt)
	if ttl > 0 {
		blacklist.Set(token, true, ttl)
	}
}

// IsBlacklisted 检查Token是否在黑名单中
func IsBlacklisted(token string) bool {
	InitBlacklist()
	
	_, found := blacklist.Get(token)
	return found
}

// RemoveFromBlacklist 从黑名单中移除Token（用于测试或特殊情况）
func RemoveFromBlacklist(token string) {
	InitBlacklist()
	blacklist.Delete(token)
}

// ClearBlacklist 清空黑名单（用于测试）
func ClearBlacklist() {
	InitBlacklist()
	blacklist.Flush()
}

