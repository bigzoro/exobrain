package service

import (
	"fmt"
	"time"
)

// SortSuggestionsByPriority 按优先级排序建议（导出函数）
func SortSuggestionsByPriority(suggestions []Suggestion) {
	// 简单的冒泡排序（按优先级降序）
	for i := 0; i < len(suggestions); i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if suggestions[i].Priority < suggestions[j].Priority {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}
}

// formatTimeUntil 格式化时间差
func formatTimeUntil(target, now time.Time) string {
	diff := target.Sub(now)
	if diff.Hours() < 1 {
		return fmt.Sprintf("%.0f 分钟后", diff.Minutes())
	} else if diff.Hours() < 24 {
		return fmt.Sprintf("%.0f 小时后", diff.Hours())
	} else {
		days := int(diff.Hours() / 24)
		return fmt.Sprintf("%d 天后", days)
	}
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || 
		s[len(s)-len(substr):] == substr || 
		containsMiddle(s, substr))))
}

// containsMiddle 检查字符串中间是否包含子串
func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

