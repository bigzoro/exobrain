package util

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxStringLength 最大字符串长度
	MaxStringLength = 10000
	
	// MaxTitleLength 最大标题长度
	MaxTitleLength = 500
	
	// MaxURLLength 最大URL长度
	MaxURLLength = 2048
)

var (
	// 危险字符模式
	dangerousChars = regexp.MustCompile(`[\x00-\x08\x0B-\x0C\x0E-\x1F\x7F]`)
	
	// SQL注入常见模式（用于检测，不是完全防护）
	sqlInjectionPattern = regexp.MustCompile(`(?i)(union\s+select|drop\s+table|delete\s+from|insert\s+into|update\s+set|exec\s*\(|script\s*>)`)
)

// SanitizeString 清理和验证字符串
func SanitizeString(s string, maxLen int) string {
	// 移除前后空白
	s = strings.TrimSpace(s)
	
	// 限制长度
	if maxLen > 0 && len(s) > maxLen {
		// 按UTF-8字符截断，避免截断多字节字符
		for len(s) > maxLen {
			_, size := utf8.DecodeLastRuneInString(s)
			s = s[:len(s)-size]
		}
	}
	
	// 移除危险字符
	s = dangerousChars.ReplaceAllString(s, "")
	
	return s
}

// SanitizeInput 清理用户输入（通用方法）
func SanitizeInput(s string, maxLen int) string {
	return SanitizeString(s, maxLen)
}

// SanitizeTitle 清理标题
func SanitizeTitle(title string) string {
	return SanitizeString(title, MaxTitleLength)
}

// SanitizeURL 清理URL
func SanitizeURL(url string) string {
	url = SanitizeString(url, MaxURLLength)
	// 移除控制字符但保留URL有效字符
	url = strings.TrimSpace(url)
	return url
}

// SanitizeText 清理文本内容
func SanitizeText(text string) string {
	return SanitizeString(text, MaxStringLength)
}

// ValidateLength 验证长度
func ValidateLength(s string, min, max int) bool {
	length := utf8.RuneCountInString(s)
	return length >= min && length <= max
}

// ValidateNotEmpty 验证非空
func ValidateNotEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

// ContainsDangerousChars 检查是否包含危险字符
func ContainsDangerousChars(s string) bool {
	return dangerousChars.MatchString(s)
}

// ContainsSQLInjection 检查是否包含SQL注入模式（简单检测）
func ContainsSQLInjection(s string) bool {
	return sqlInjectionPattern.MatchString(s)
}

// SanitizeFilename 清理文件名
func SanitizeFilename(filename string) string {
	// 移除路径分隔符和危险字符
	filename = strings.ReplaceAll(filename, "/", "_")
	filename = strings.ReplaceAll(filename, "\\", "_")
	filename = strings.ReplaceAll(filename, "..", "_")
	filename = strings.ReplaceAll(filename, "\x00", "")
	
	// 移除控制字符
	var result strings.Builder
	for _, r := range filename {
		if unicode.IsPrint(r) || unicode.IsSpace(r) {
			result.WriteRune(r)
		} else {
			result.WriteRune('_')
		}
	}
	
	filename = result.String()
	
	// 限制长度
	if len(filename) > 255 {
		filename = filename[:255]
	}
	
	return strings.TrimSpace(filename)
}

// ValidateEmail 简单邮箱验证
func ValidateEmail(email string) bool {
	email = strings.TrimSpace(email)
	if email == "" {
		return false
	}
	// 简单验证：包含@和.
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// ValidateURL 简单URL验证
func ValidateURL(url string) bool {
	url = strings.TrimSpace(url)
	if url == "" {
		return false
	}
	// 简单验证：以http://或https://开头
	return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

