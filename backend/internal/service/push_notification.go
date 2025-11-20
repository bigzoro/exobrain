package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// PushService 推送服务接口
type PushService interface {
	SendNotification(ctx context.Context, userID uint, deviceID *uint, title, body string, data map[string]interface{}, priority string) error
	RegisterDevice(userID uint, platform, token, deviceID, appVersion string) (*models.PushDevice, error)
	UnregisterDevice(token string) error
}

// FCMPushService FCM推送服务实现
type FCMPushService struct {
	apiKey string
}

// NewFCMPushService 创建FCM推送服务
func NewFCMPushService() (*FCMPushService, error) {
	apiKey := os.Getenv("FCM_SERVER_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("FCM_SERVER_KEY not configured")
	}
	return &FCMPushService{apiKey: apiKey}, nil
}

// SendNotification 发送推送通知
func (s *FCMPushService) SendNotification(ctx context.Context, userID uint, deviceID *uint, title, body string, data map[string]interface{}, priority string) error {
	// 查询目标设备
	var devices []models.PushDevice
	query := db.DB().Where("user_id = ? AND is_active = ?", userID, true)
	if deviceID != nil {
		query = query.Where("id = ?", *deviceID)
	}
	if err := query.Find(&devices).Error; err != nil {
		return fmt.Errorf("查询设备失败: %w", err)
	}

	if len(devices) == 0 {
		logger.Warn("没有找到可用的推送设备", zap.Uint("user_id", userID))
		return nil
	}

	// 创建通知记录
	notification := models.PushNotification{
		UserID:   userID,
		DeviceID: deviceID,
		Title:    title,
		Body:     body,
		Priority: priority,
		Status:   "pending",
	}

	if data != nil {
		if dataJSON, err := json.Marshal(data); err == nil {
			notification.Data = string(dataJSON)
		}
	}

	if err := db.DB().Create(&notification).Error; err != nil {
		return fmt.Errorf("创建通知记录失败: %w", err)
	}

	// 发送到所有设备
	var lastErr error
	successCount := 0

	for _, device := range devices {
		if device.Platform != "android" && device.Platform != "web" {
			// 跳过非FCM平台
			continue
		}

		err := s.sendFCMNotification(ctx, device.Token, title, body, data, priority)
		if err != nil {
			logger.Error("发送FCM通知失败", 
				zap.Uint("device_id", device.ID),
				zap.String("token", device.Token[:20]+"..."),
				zap.Error(err))
			lastErr = err
			// 标记设备为不活跃（如果token无效）
			if isInvalidToken(err) {
				db.DB().Model(&device).Update("is_active", false)
			}
		} else {
			successCount++
			// 更新设备最后使用时间
			now := time.Now()
			db.DB().Model(&device).Update("last_used_at", now)
		}
	}

	// 更新通知状态
	now := time.Now()
	updates := map[string]interface{}{
		"status": "sent",
		"sent_at": &now,
	}
	if lastErr != nil && successCount == 0 {
		updates["status"] = "failed"
		updates["error"] = lastErr.Error()
	}
	db.DB().Model(&notification).Updates(updates)

	if successCount > 0 {
		return nil
	}
	return lastErr
}

// sendFCMNotification 发送FCM通知
func (s *FCMPushService) sendFCMNotification(ctx context.Context, token, title, body string, data map[string]interface{}, priority string) error {
	// 构建FCM消息
	message := map[string]interface{}{
		"to": token,
		"notification": map[string]interface{}{
			"title": title,
			"body":  body,
		},
		"data": data,
		"priority": priority,
	}

	// 调用FCM API
	// 这里使用HTTP请求，实际可以使用firebase-admin SDK
	// 为了简化，先实现基础版本
	return s.sendFCMHTTP(ctx, message)
}

// sendFCMHTTP 通过HTTP发送FCM通知
func (s *FCMPushService) sendFCMHTTP(ctx context.Context, message map[string]interface{}) error {
	// FCM HTTP API endpoint
	url := "https://fcm.googleapis.com/fcm/send"
	
	// 序列化消息
	bodyJSON, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}
	
	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyJSON))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	
	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "key="+s.apiKey)
	
	// 发送请求
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()
	
	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		var errorResp map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err == nil {
			return fmt.Errorf("FCM API错误: %v", errorResp)
		}
		return fmt.Errorf("FCM API返回错误状态: %d", resp.StatusCode)
	}
	
	// 解析响应
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}
	
	// 检查是否有错误
	if failure, ok := result["failure"].(float64); ok && failure > 0 {
		// 有部分或全部失败
		if results, ok := result["results"].([]interface{}); ok {
			for i, r := range results {
				if res, ok := r.(map[string]interface{}); ok {
					if err, exists := res["error"]; exists {
						logger.Warn("FCM推送失败", 
							zap.Int("index", i),
							zap.Any("error", err))
					}
				}
			}
		}
		// 如果全部失败，返回错误
		if success, ok := result["success"].(float64); ok && success == 0 {
			return fmt.Errorf("所有推送都失败")
		}
	}
	
	logger.Info("FCM通知发送成功", zap.Any("result", result))
	return nil
}

// isInvalidToken 检查是否是无效token错误
func isInvalidToken(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	// FCM返回的无效token错误通常包含这些关键词
	return containsString(errStr, "InvalidRegistration") || 
		   containsString(errStr, "NotRegistered") ||
		   containsString(errStr, "MismatchSenderId")
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && 
		   (s == substr || 
		    (len(s) > len(substr) && 
		     (s[:len(substr)] == substr || 
		      s[len(s)-len(substr):] == substr ||
		      indexOfString(s, substr) >= 0)))
}

func indexOfString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// RegisterDevice 注册设备
func (s *FCMPushService) RegisterDevice(userID uint, platform, token, deviceID, appVersion string) (*models.PushDevice, error) {
	// 检查设备是否已存在
	var device models.PushDevice
	err := db.DB().Where("token = ?", token).First(&device).Error
	
	if err == gorm.ErrRecordNotFound {
		// 创建新设备
		device = models.PushDevice{
			UserID:     userID,
			Platform:   platform,
			Token:      token,
			DeviceID:   deviceID,
			AppVersion: appVersion,
			IsActive:   true,
		}
		if err := db.DB().Create(&device).Error; err != nil {
			return nil, fmt.Errorf("创建设备失败: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("查询设备失败: %w", err)
	} else {
		// 更新现有设备
		now := time.Now()
		updates := map[string]interface{}{
			"user_id":     userID,
			"platform":    platform,
			"device_id":   deviceID,
			"app_version": appVersion,
			"is_active":   true,
			"last_used_at": &now,
		}
		if err := db.DB().Model(&device).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("更新设备失败: %w", err)
		}
	}

	return &device, nil
}

// UnregisterDevice 注销设备
func (s *FCMPushService) UnregisterDevice(token string) error {
	return db.DB().Model(&models.PushDevice{}).
		Where("token = ?", token).
		Update("is_active", false).Error
}

// GetNotificationPushService 获取推送通知服务实例
var notificationPushServiceInstance PushService

func GetNotificationPushService() PushService {
	if notificationPushServiceInstance == nil {
		// 尝试创建FCM服务
		if fcm, err := NewFCMPushService(); err == nil {
			notificationPushServiceInstance = fcm
		} else {
			logger.Warn("FCM服务未配置，使用模拟服务", zap.Error(err))
			// 返回模拟服务
			notificationPushServiceInstance = &MockPushService{}
		}
	}
	return notificationPushServiceInstance
}

// MockPushService 模拟推送服务（用于开发测试）
type MockPushService struct{}

func (s *MockPushService) SendNotification(ctx context.Context, userID uint, deviceID *uint, title, body string, data map[string]interface{}, priority string) error {
	logger.Info("模拟发送推送通知", 
		zap.Uint("user_id", userID),
		zap.String("title", title),
		zap.String("body", body))
	return nil
}

func (s *MockPushService) RegisterDevice(userID uint, platform, token, deviceID, appVersion string) (*models.PushDevice, error) {
	// 直接使用FCMPushService的方法
	fcm, _ := NewFCMPushService()
	if fcm != nil {
		return fcm.RegisterDevice(userID, platform, token, deviceID, appVersion)
	}
	// 如果FCM未配置，创建一个模拟设备
	device := &models.PushDevice{
		UserID:     userID,
		Platform:   platform,
		Token:      token,
		DeviceID:   deviceID,
		AppVersion: appVersion,
		IsActive:   true,
	}
	return device, nil
}

func (s *MockPushService) UnregisterDevice(token string) error {
	// 直接使用FCMPushService的方法
	fcm, _ := NewFCMPushService()
	if fcm != nil {
		return fcm.UnregisterDevice(token)
	}
	return nil
}

