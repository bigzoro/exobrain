package service

import (
	"sync"
	"time"
)

// SuggestionPushService 建议推送服务
type SuggestionPushService struct {
	clients map[uint]chan Suggestion // 用户ID -> 推送通道
	mu      sync.RWMutex
	stopCh  chan struct{}
}

var pushService = &SuggestionPushService{
	clients: make(map[uint]chan Suggestion),
	stopCh:  make(chan struct{}),
}

// RegisterClient 注册客户端
func (s *SuggestionPushService) RegisterClient(userID uint) chan Suggestion {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan Suggestion, 10) // 缓冲10个建议
	s.clients[userID] = ch
	return ch
}

// UnregisterClient 注销客户端
func (s *SuggestionPushService) UnregisterClient(userID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if ch, ok := s.clients[userID]; ok {
		close(ch)
		delete(s.clients, userID)
	}
}

// PushSuggestion 推送建议给指定用户
func (s *SuggestionPushService) PushSuggestion(userID uint, suggestion Suggestion) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if ch, ok := s.clients[userID]; ok {
		select {
		case ch <- suggestion:
			// 成功推送
		default:
			// 通道已满，跳过（避免阻塞）
		}
	}
}

// PushSuggestionToAll 推送建议给所有在线用户
func (s *SuggestionPushService) PushSuggestionToAll(suggestion Suggestion) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for userID := range s.clients {
		s.PushSuggestion(userID, suggestion)
	}
}

// GetClientCount 获取当前在线客户端数量
func (s *SuggestionPushService) GetClientCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.clients)
}

// StartBackgroundChecker 启动后台检查器
func StartBackgroundChecker() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute) // 每5分钟检查一次
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				checkAndPushSuggestions()
			case <-pushService.stopCh:
				return
			}
		}
	}()
}

// StopBackgroundChecker 停止后台检查器
func StopBackgroundChecker() {
	close(pushService.stopCh)
}

// checkAndPushSuggestions 检查并推送建议
func checkAndPushSuggestions() {
	// 获取所有活跃用户（有在线客户端的用户）
	pushService.mu.RLock()
	userIDs := make([]uint, 0, len(pushService.clients))
	for userID := range pushService.clients {
		userIDs = append(userIDs, userID)
	}
	pushService.mu.RUnlock()

	if len(userIDs) == 0 {
		return // 没有在线用户
	}

	// 为每个用户检查并推送高优先级建议
	for _, userID := range userIDs {
		ctx, err := BuildContextForUser(userID)
		if err != nil {
			continue
		}

		// 获取高优先级建议（priority >= 4）
		suggestions, err := GetContextualSuggestions(ctx, true, true, 20)
		if err != nil {
			continue
		}

		// 获取个性化建议
		personalizedSuggestions, err2 := GetPersonalizedSuggestions(userID, ctx)
		if err2 == nil {
			suggestions = append(suggestions, personalizedSuggestions...)
		}

		// 重新排序
		SortSuggestionsByPriority(suggestions)

		// 限制数量
		if len(suggestions) > 20 {
			suggestions = suggestions[:20]
		}

		// 只推送高优先级建议
		for _, sug := range suggestions {
			if sug.Priority >= 4 {
				// 检查是否应该推送（根据用户偏好）
				prefs, err := GetUserSuggestionPreferences(userID)
				if err == nil {
					// 如果用户偏好是quiet，只推送优先级5的建议
					if prefs.NotificationPref == "quiet" && sug.Priority < 5 {
						continue
					}
					// 如果用户偏好是active，推送所有优先级>=4的建议
					// normal模式推送优先级>=4的建议（默认行为）
				}

				pushService.PushSuggestion(userID, sug)
			}
		}
	}
}

// CheckAndPushForUser 为指定用户检查并推送建议（立即推送）
func CheckAndPushForUser(userID uint) {
	ctx, err := BuildContextForUser(userID)
	if err != nil {
		return
	}

	// 获取高优先级建议
	suggestions, err := GetContextualSuggestions(ctx, true, true, 20)
	if err != nil {
		return
	}

	// 获取个性化建议
	personalizedSuggestions, err2 := GetPersonalizedSuggestions(userID, ctx)
	if err2 == nil {
		suggestions = append(suggestions, personalizedSuggestions...)
	}

	// 重新排序
	SortSuggestionsByPriority(suggestions)

	// 限制数量
	if len(suggestions) > 20 {
		suggestions = suggestions[:20]
	}

	// 获取用户偏好
	prefs, _ := GetUserSuggestionPreferences(userID)

	// 推送高优先级建议
	for _, sug := range suggestions {
		if sug.Priority >= 4 {
			// 根据用户偏好过滤
			if prefs.NotificationPref == "quiet" && sug.Priority < 5 {
				continue
			}
			pushService.PushSuggestion(userID, sug)
		}
	}
}

// TriggerCheckForUser 触发指定用户的建议检查（用于事件触发）
func TriggerCheckForUser(userID uint) {
	// 延迟1秒检查，避免频繁触发
	go func() {
		time.Sleep(1 * time.Second)
		CheckAndPushForUser(userID)
	}()
}

// GetPushService 获取推送服务实例（用于外部调用）
func GetPushService() *SuggestionPushService {
	return pushService
}

