package trigger

import (
	"encoding/json"
	"fmt"
	"time"

	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ConditionTrigger 条件触发器
type ConditionTrigger struct {
	db        *gorm.DB
	checkers  map[uint]*ConditionChecker
	ticker    *time.Ticker
	stopChan  chan bool
}

// ConditionChecker 条件检查器
type ConditionChecker struct {
	Trigger   models.Trigger
	Config    ConditionConfig
	LastCheck time.Time
}

// ConditionConfig 条件配置
type ConditionConfig struct {
	Condition string `json:"condition"` // 条件表达式
	Interval  int    `json:"interval"`  // 检查间隔（秒），默认60
}

var globalConditionTrigger *ConditionTrigger

// InitConditionTrigger 初始化条件触发器
func InitConditionTrigger(db *gorm.DB) error {
	ct := &ConditionTrigger{
		db:       db,
		checkers: make(map[uint]*ConditionChecker),
		ticker:   time.NewTicker(60 * time.Second), // 默认60秒检查一次
		stopChan: make(chan bool),
	}
	
	// 加载所有启用的条件触发器
	if err := ct.loadTriggers(); err != nil {
		return err
	}
	
	globalConditionTrigger = ct
	
	// 启动检查循环
	go ct.checkLoop()
	
	logger.Info("条件触发器已初始化")
	return nil
}

// loadTriggers 加载所有启用的条件触发器
func (ct *ConditionTrigger) loadTriggers() error {
	var triggers []models.Trigger
	if err := ct.db.Where("type = ? AND enabled = ?", "condition", true).Find(&triggers).Error; err != nil {
		return fmt.Errorf("加载条件触发器失败: %w", err)
	}
	
	for _, trigger := range triggers {
		ct.addTrigger(trigger)
	}
	
	logger.Info("已加载条件触发器", zap.Int("count", len(triggers)))
	return nil
}

// addTrigger 添加条件触发器
func (ct *ConditionTrigger) addTrigger(trigger models.Trigger) {
	// 解析配置
	var config ConditionConfig
	if err := json.Unmarshal(trigger.Config, &config); err != nil {
		logger.LogWarn("parse_condition_trigger_config_failed", map[string]interface{}{
			"trigger_id": trigger.ID,
			"error":      err.Error(),
		})
		return
	}
	
	// 设置默认检查间隔
	if config.Interval <= 0 {
		config.Interval = 60
	}
	
	checker := &ConditionChecker{
		Trigger:   trigger,
		Config:    config,
		LastCheck: time.Now(),
	}
	
	ct.checkers[trigger.ID] = checker
	
	logger.Info("已添加条件触发器", zap.Uint("trigger_id", trigger.ID))
}

// checkLoop 检查循环
func (ct *ConditionTrigger) checkLoop() {
	for {
		select {
		case <-ct.ticker.C:
			ct.checkAllConditions()
		case <-ct.stopChan:
			return
		}
	}
}

// checkAllConditions 检查所有条件
func (ct *ConditionTrigger) checkAllConditions() {
	for _, checker := range ct.checkers {
		// 检查是否到了检查时间
		if time.Since(checker.LastCheck) < time.Duration(checker.Config.Interval)*time.Second {
			continue
		}
		
		checker.LastCheck = time.Now()
		
		// 评估条件
		met, err := ct.evaluateCondition(checker.Config.Condition)
		if err != nil {
			logger.LogWarn("evaluate_condition_failed", map[string]interface{}{
				"trigger_id": checker.Trigger.ID,
				"condition":  checker.Config.Condition,
				"error":      err.Error(),
			})
			continue
		}
		
		// 如果条件满足，执行工作流
		if met {
			logger.Info("条件满足，触发工作流", 
				zap.Uint("trigger_id", checker.Trigger.ID),
				zap.Uint("workflow_id", checker.Trigger.WorkflowID))
			
			// 通过HTTP调用工作流执行API
			go ct.executeWorkflow(checker.Trigger, map[string]interface{}{
				"condition": checker.Config.Condition,
				"triggered_at": time.Now(),
			})
		}
	}
}

// evaluateCondition 评估条件表达式
// 支持简单的条件表达式，如：
// - count(promises where status='pending' and due_at < now()) > 3
// - count(reminders where status='pending') > 5
func (ct *ConditionTrigger) evaluateCondition(condition string) (bool, error) {
	// 简化的条件评估（实际应该使用更强大的表达式引擎）
	// 目前支持基本的计数和比较
	
	// 示例：count(promises where status='pending' and due_at < now()) > 3
	if contains(condition, "count(promises") && contains(condition, "status='pending'") {
		var count int64
		now := time.Now()
		if err := ct.db.Model(&models.Promise{}).
			Where("status = ? AND due_at < ?", "pending", now).
			Count(&count).Error; err != nil {
			return false, err
		}
		
		// 提取比较值
		threshold := extractThreshold(condition)
		return count > int64(threshold), nil
	}
	
	// 示例：count(reminders where status='pending') > 5
	if contains(condition, "count(reminders") && contains(condition, "status='pending'") {
		var count int64
		if err := ct.db.Model(&models.Reminder{}).
			Where("status = ?", "pending").
			Count(&count).Error; err != nil {
			return false, err
		}
		
		threshold := extractThreshold(condition)
		return count > int64(threshold), nil
	}
	
	// 默认返回false（条件不满足）
	return false, fmt.Errorf("unsupported condition: %s", condition)
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

// indexOf 查找子串位置
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// extractThreshold 从条件表达式中提取阈值
func extractThreshold(condition string) int {
	// 简单的提取，如 "> 3" 或 ">= 5"
	// 查找数字
	threshold := 0
	for i := 0; i < len(condition); i++ {
		if condition[i] >= '0' && condition[i] <= '9' {
			// 提取数字
			num := 0
			for i < len(condition) && condition[i] >= '0' && condition[i] <= '9' {
				num = num*10 + int(condition[i]-'0')
				i++
			}
			if num > threshold {
				threshold = num
			}
		}
	}
	return threshold
}

// executeWorkflow 执行工作流（通过HTTP调用）
func (ct *ConditionTrigger) executeWorkflow(trigger models.Trigger, eventData map[string]interface{}) {
	// 使用与事件触发器相同的方法
	if globalEventTrigger != nil {
		globalEventTrigger.executeWorkflow(trigger, eventData)
	}
}

// AddConditionTrigger 添加新的条件触发器
func AddConditionTrigger(trigger models.Trigger) error {
	if globalConditionTrigger == nil {
		return fmt.Errorf("条件触发器未初始化")
	}
	globalConditionTrigger.addTrigger(trigger)
	return nil
}

// RemoveConditionTrigger 移除条件触发器
func RemoveConditionTrigger(triggerID uint) error {
	if globalConditionTrigger == nil {
		return fmt.Errorf("条件触发器未初始化")
	}
	delete(globalConditionTrigger.checkers, triggerID)
	return nil
}

// Stop 停止条件触发器
func StopConditionTrigger() {
	if globalConditionTrigger != nil {
		globalConditionTrigger.ticker.Stop()
		globalConditionTrigger.stopChan <- true
	}
}

