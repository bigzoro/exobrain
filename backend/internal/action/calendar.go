package action

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

// CalendarTool 日历工具（基础版，支持ICS导出）
type CalendarTool struct{}

func NewCalendarTool() *CalendarTool {
	return &CalendarTool{}
}

func (t *CalendarTool) Name() string {
	return "create_calendar_event"
}

func (t *CalendarTool) Description() string {
	return "创建日历事件。目前支持导出ICS格式，可导入到Google Calendar、Apple Calendar等。"
}

func (t *CalendarTool) ValidateParams(params map[string]interface{}) error {
	title := GetStringParam(params, "title", "")
	if title == "" {
		return fmt.Errorf("参数 'title' 是必需的")
	}
	
	start := GetStringParam(params, "start", "")
	if start == "" {
		return fmt.Errorf("参数 'start' 是必需的（ISO 8601格式，如：2025-01-15T15:00:00+08:00）")
	}
	
	return nil
}

func (t *CalendarTool) Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error) {
	title := GetStringParam(params, "title", "")
	startStr := GetStringParam(params, "start", "")
	endStr := GetStringParam(params, "end", "")
	location := GetStringParam(params, "location", "")
	description := GetStringParam(params, "description", "")
	
	// 解析时间
	startTime, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("解析开始时间失败: %v，请使用ISO 8601格式", err),
		}, err
	}
	
	var endTime time.Time
	if endStr != "" {
		endTime, err = time.Parse(time.RFC3339, endStr)
		if err != nil {
			return &ToolResult{
				Success: false,
				Error:   fmt.Sprintf("解析结束时间失败: %v", err),
			}, err
		}
	} else {
		// 默认1小时
		endTime = startTime.Add(1 * time.Hour)
	}
	
	// 生成ICS格式的事件
	icsEvent := generateICSEvent(title, startTime, endTime, location, description)
	
	// 如果配置了Google Calendar API，可以尝试直接创建
	// 目前先返回ICS格式，用户可以手动导入
	googleCalendarEnabled := os.Getenv("GOOGLE_CALENDAR_ENABLED") == "true"
	if googleCalendarEnabled {
		// TODO: 实现Google Calendar API集成
		// 需要OAuth2认证和API调用
	}
	
	return &ToolResult{
		Success: true,
		Message: "日历事件已创建（ICS格式）",
		Data: map[string]interface{}{
			"title":      title,
			"start":      startTime.Format(time.RFC3339),
			"end":        endTime.Format(time.RFC3339),
			"location":   location,
			"ics":        icsEvent,
			"note":       "可以将ICS内容保存为.ics文件，然后导入到日历应用",
		},
	}, nil
}

// generateICSEvent 生成ICS格式的事件
func generateICSEvent(title string, start, end time.Time, location, description string) string {
	var buf string
	
	// ICS格式
	buf += "BEGIN:VCALENDAR\r\n"
	buf += "VERSION:2.0\r\n"
	buf += "PRODID:-//Exobrain//Calendar//CN\r\n"
	buf += "CALSCALE:GREGORIAN\r\n"
	buf += "METHOD:PUBLISH\r\n"
	buf += "BEGIN:VEVENT\r\n"
	buf += fmt.Sprintf("UID:%s@exobrain\r\n", time.Now().Format("20060102T150405Z"))
	buf += fmt.Sprintf("DTSTAMP:%s\r\n", time.Now().UTC().Format("20060102T150405Z"))
	buf += fmt.Sprintf("DTSTART:%s\r\n", start.UTC().Format("20060102T150405Z"))
	buf += fmt.Sprintf("DTEND:%s\r\n", end.UTC().Format("20060102T150405Z"))
	buf += fmt.Sprintf("SUMMARY:%s\r\n", escapeICS(title))
	if location != "" {
		buf += fmt.Sprintf("LOCATION:%s\r\n", escapeICS(location))
	}
	if description != "" {
		buf += fmt.Sprintf("DESCRIPTION:%s\r\n", escapeICS(description))
	}
	buf += "END:VEVENT\r\n"
	buf += "END:VCALENDAR\r\n"
	
	return buf
}

// escapeICS 转义ICS特殊字符
func escapeICS(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

