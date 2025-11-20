package util

import (
	"time"
)

// ParseWhen 解析 "2006-01-02 15:04" 或 RFC3339，缺省按本地时区解析。
// 本地时区由进程的 TZ（例如 Asia/Taipei）或你在 config.Load 中设置决定。
func ParseWhen(s string) (time.Time, error) {
	loc := time.Local
	if t, err := time.ParseInLocation("2006-01-02 15:04", s, loc); err == nil {
		return t, nil
	}
	// RFC3339 自带时区信息
	return time.Parse(time.RFC3339, s)
}

// ToUTC 将时间安全地转为 UTC（零值原样返回）
func ToUTC(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.In(time.UTC)
}

// ToLocal 将时间安全地转为本地时区（零值原样返回）
func ToLocal(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.In(time.Local)
}

// FormatRFC3339Local 以本地时区输出 RFC3339（零值返回空串）
func FormatRFC3339Local(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(time.Local).Format(time.RFC3339)
}
