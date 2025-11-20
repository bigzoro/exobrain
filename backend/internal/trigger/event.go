package trigger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// EventTrigger 事件触发器
type EventTrigger struct {
	db        *gorm.DB
	listeners map[string][]models.Trigger
}

var globalEventTrigger *EventTrigger

// InitEventTrigger 初始化事件触发器
func InitEventTrigger(db *gorm.DB) error {
	et := &EventTrigger{
		db:        db,
		listeners: make(map[string][]models.Trigger),
	}
	
	// 加载所有启用的事件触发器
	if err := et.loadTriggers(); err != nil {
		return err
	}
	
	globalEventTrigger = et
	logger.Info("事件触发器已初始化")
	return nil
}

// loadTriggers 加载所有启用的事件触发器
func (et *EventTrigger) loadTriggers() error {
	var triggers []models.Trigger
	if err := et.db.Where("type = ? AND enabled = ?", "event", true).Find(&triggers).Error; err != nil {
		return fmt.Errorf("加载事件触发器失败: %w", err)
	}
	
	for _, trigger := range triggers {
		et.addTrigger(trigger)
	}
	
	logger.Info("已加载事件触发器", zap.Int("count", len(triggers)))
	return nil
}

// addTrigger 添加事件触发器
func (et *EventTrigger) addTrigger(trigger models.Trigger) {
	// 解析配置获取事件类型
	var config map[string]interface{}
	if err := json.Unmarshal(trigger.Config, &config); err != nil {
		logger.LogWarn("parse_event_trigger_config_failed", map[string]interface{}{
			"trigger_id": trigger.ID,
			"error":      err.Error(),
		})
		return
	}
	
	eventType, ok := config["event_type"].(string)
	if !ok || eventType == "" {
		logger.LogWarn("event_trigger_missing_type", map[string]interface{}{
			"trigger_id": trigger.ID,
		})
		return
	}
	
	// 添加到监听器列表
	et.listeners[eventType] = append(et.listeners[eventType], trigger)
	
	logger.Info("已添加事件触发器", zap.Uint("trigger_id", trigger.ID), zap.String("event_type", eventType))
}

// TriggerEvent 触发事件
func TriggerEvent(eventType string, eventData map[string]interface{}) error {
	if globalEventTrigger == nil {
		return fmt.Errorf("事件触发器未初始化")
	}
	
	triggers, ok := globalEventTrigger.listeners[eventType]
	if !ok || len(triggers) == 0 {
		return nil // 没有监听器，直接返回
	}
	
	// 执行所有相关的触发器
	for _, trigger := range triggers {
		go globalEventTrigger.executeWorkflow(trigger, eventData)
	}
	
	return nil
}

// executeWorkflow 执行工作流
// 通过HTTP调用工作流执行API，避免循环导入
func (et *EventTrigger) executeWorkflow(trigger models.Trigger, eventData map[string]interface{}) {
	// 解析配置获取事件类型
	var config map[string]interface{}
	json.Unmarshal(trigger.Config, &config)
	eventType, _ := config["event_type"].(string)
	
	logger.Info("事件触发工作流", 
		zap.Uint("trigger_id", trigger.ID), 
		zap.Uint("workflow_id", trigger.WorkflowID),
		zap.String("event_type", eventType))
	
	// 通过HTTP调用工作流执行API
	// 构建请求体
	requestBody := map[string]interface{}{
		"params": map[string]interface{}{
			"event_type": eventType,
			"event_data": eventData,
		},
	}
	
	bodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		logger.Error("marshal_workflow_request_failed", zap.Uint("trigger_id", trigger.ID), zap.Error(err))
		return
	}
	
	// 调用内部HTTP API（使用localhost，避免网络问题）
	apiURL := fmt.Sprintf("http://localhost:8080/api/workflows/%d/execute", trigger.WorkflowID)
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(bodyJSON))
	if err != nil {
		logger.Error("create_workflow_request_failed", zap.Uint("trigger_id", trigger.ID), zap.Error(err))
		return
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	// 执行HTTP请求（使用较短的超时，避免阻塞）
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("execute_workflow_http_failed", zap.Uint("trigger_id", trigger.ID), zap.Error(err))
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		logger.Warn("workflow_execution_failed", 
			zap.Uint("trigger_id", trigger.ID),
			zap.Int("status_code", resp.StatusCode))
		return
	}
	
	logger.Info("事件工作流执行完成", 
		zap.Uint("trigger_id", trigger.ID), 
		zap.Uint("workflow_id", trigger.WorkflowID))
}

// AddTrigger 添加新的触发器（供外部调用）
func AddEventTrigger(trigger models.Trigger) error {
	if globalEventTrigger == nil {
		return fmt.Errorf("事件触发器未初始化")
	}
	globalEventTrigger.addTrigger(trigger)
	return nil
}

// RemoveTrigger 移除触发器
func RemoveEventTrigger(triggerID uint) error {
	if globalEventTrigger == nil {
		return fmt.Errorf("事件触发器未初始化")
	}
	
	// 从所有事件类型的监听器中移除
	for eventType, triggers := range globalEventTrigger.listeners {
		for i, t := range triggers {
			if t.ID == triggerID {
				globalEventTrigger.listeners[eventType] = append(triggers[:i], triggers[i+1:]...)
				break
			}
		}
	}
	
	return nil
}

