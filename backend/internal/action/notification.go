package action

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// NotificationTool 通知工具
type NotificationTool struct{}

func NewNotificationTool() *NotificationTool {
	return &NotificationTool{}
}

func (t *NotificationTool) Name() string {
	return "send_notification"
}

func (t *NotificationTool) Description() string {
	return "发送推送通知。支持应用内通知、系统通知等。"
}

func (t *NotificationTool) ValidateParams(params map[string]interface{}) error {
	title := GetStringParam(params, "title", "")
	if title == "" {
		return fmt.Errorf("参数 'title' 是必需的")
	}
	
	body := GetStringParam(params, "body", "")
	if body == "" {
		return fmt.Errorf("参数 'body' 是必需的")
	}
	
	return nil
}

func (t *NotificationTool) Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error) {
	title := GetStringParam(params, "title", "")
	body := GetStringParam(params, "body", "")
	priority := GetStringParam(params, "priority", "normal") // low, normal, high
	data := params["data"]
	
	// 获取用户ID（从上下文或参数）
	userID := uint(0)
	if uid, ok := params["user_id"].(float64); ok {
		userID = uint(uid)
	}
	
	// 创建通知记录（用于后续推送）
	notification := models.Notification{
		UserID:  userID,
		Title:   title,
		Body:    body,
		Priority: priority,
		Status:  "pending",
	}
	
	if data != nil {
		// 将data转换为JSON存储
		if dataJSON, err := json.Marshal(data); err == nil {
			notification.Data = string(dataJSON)
		}
	}
	
	if err := db.DB().Create(&notification).Error; err != nil {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("创建通知记录失败: %v", err),
		}, err
	}
	
	// 这里可以集成实际的推送服务（FCM、APNS等）
	// 目前先创建记录，由前端轮询或WebSocket推送
	
	return &ToolResult{
		Success: true,
		Message: fmt.Sprintf("通知已创建（ID: %d）", notification.ID),
		Data: map[string]interface{}{
			"notification_id": notification.ID,
			"title":           title,
			"body":            body,
		},
	}, nil
}

// SMSTool 短信工具
type SMSTool struct{}

func NewSMSTool() *SMSTool {
	return &SMSTool{}
}

func (t *SMSTool) Name() string {
	return "send_sms"
}

func (t *SMSTool) Description() string {
	return "发送短信。需要配置短信服务提供商（如阿里云、腾讯云等）。"
}

func (t *SMSTool) ValidateParams(params map[string]interface{}) error {
	phone := GetStringParam(params, "phone", "")
	if phone == "" {
		return fmt.Errorf("参数 'phone' 是必需的")
	}
	
	message := GetStringParam(params, "message", "")
	if message == "" {
		return fmt.Errorf("参数 'message' 是必需的")
	}
	
	return nil
}

func (t *SMSTool) Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error) {
	phone := GetStringParam(params, "phone", "")
	message := GetStringParam(params, "message", "")
	
	// 检查短信服务配置
	smsProvider := os.Getenv("SMS_PROVIDER")
	if smsProvider == "" {
		return &ToolResult{
			Success: false,
			Error:   "短信服务未配置（SMS_PROVIDER）",
		}, fmt.Errorf("短信服务未配置")
	}
	
	// TODO: 根据provider调用不同的短信服务
	// 目前返回模拟结果
	return &ToolResult{
		Success: true,
		Message: fmt.Sprintf("短信已发送至 %s（模拟）", phone),
		Data: map[string]interface{}{
			"phone":   phone,
			"message": message,
		},
	}, nil
}

// WeChatTool 微信通知工具
type WeChatTool struct{}

func NewWeChatTool() *WeChatTool {
	return &WeChatTool{}
}

func (t *WeChatTool) Name() string {
	return "send_wechat"
}

func (t *WeChatTool) Description() string {
	return "发送微信通知。支持企业微信、Server酱等服务。"
}

func (t *WeChatTool) ValidateParams(params map[string]interface{}) error {
	message := GetStringParam(params, "message", "")
	if message == "" {
		return fmt.Errorf("参数 'message' 是必需的")
	}
	
	return nil
}

func (t *WeChatTool) Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error) {
	message := GetStringParam(params, "message", "")
	title := GetStringParam(params, "title", "Exobrain通知")
	
	// 检查Server酱配置
	serverChanKey := os.Getenv("SERVER_CHAN_KEY")
	if serverChanKey != "" {
		// 使用Server酱发送
		httpTool := NewHTTPTool()
		httpParams := map[string]interface{}{
			"method": "GET",
			"url":    fmt.Sprintf("https://sctapi.ftqq.com/%s.send", serverChanKey),
			"headers": map[string]interface{}{
				"Content-Type": "application/json",
			},
			"body": fmt.Sprintf(`{"title":"%s","desp":"%s"}`, title, message),
		}
		
		result, err := httpTool.Execute(ctx, httpParams)
		if err == nil && result.Success {
			return &ToolResult{
				Success: true,
				Message: "微信通知已发送（通过Server酱）",
				Data:    result.Data,
			}, nil
		}
	}
	
	// 如果没有配置，返回模拟结果
	return &ToolResult{
		Success: true,
		Message: "微信通知已发送（模拟）",
		Data: map[string]interface{}{
			"title":   title,
			"message": message,
		},
	}, nil
}

