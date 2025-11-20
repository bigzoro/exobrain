package trigger

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/workflow"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	cron *cron.Cron
	db   *gorm.DB
}

var globalScheduler *Scheduler

// InitScheduler 初始化调度器
func InitScheduler(db *gorm.DB) error {
	s := &Scheduler{
		cron: cron.New(cron.WithSeconds()), // 支持秒级精度
		db:   db,
	}
	
	// 加载所有启用的定时触发器
	if err := s.loadTriggers(); err != nil {
		return err
	}
	
	// 启动调度器
	s.cron.Start()
	globalScheduler = s
	
	logger.Info("定时任务调度器已启动")
	return nil
}

// loadTriggers 加载所有启用的定时触发器
func (s *Scheduler) loadTriggers() error {
	var triggers []models.Trigger
	if err := s.db.Where("type = ? AND enabled = ?", "schedule", true).Find(&triggers).Error; err != nil {
		return fmt.Errorf("加载触发器失败: %w", err)
	}
	
	for _, trigger := range triggers {
		if err := s.addTrigger(trigger); err != nil {
			logger.LogWarn("add_trigger_failed", map[string]interface{}{
				"trigger_id": trigger.ID,
				"error":      err.Error(),
			})
			continue
		}
	}
	
	logger.Info("已加载定时触发器", zap.Int("count", len(triggers)))
	return nil
}

// addTrigger 添加定时触发器
func (s *Scheduler) addTrigger(trigger models.Trigger) error {
	// 解析配置
	var config map[string]interface{}
	if err := json.Unmarshal(trigger.Config, &config); err != nil {
		return fmt.Errorf("解析触发器配置失败: %w", err)
	}
	
	cronExpr, ok := config["cron"].(string)
	if !ok || cronExpr == "" {
		return fmt.Errorf("缺少cron表达式")
	}
	
	// 添加定时任务
	_, err := s.cron.AddFunc(cronExpr, func() {
		s.executeWorkflow(trigger.WorkflowID)
	})
	
	if err != nil {
		return fmt.Errorf("添加定时任务失败: %w", err)
	}
	
	logger.Info("已添加定时触发器", zap.Uint("trigger_id", trigger.ID), zap.String("cron", cronExpr))
	return nil
}

// executeWorkflow 执行工作流
func (s *Scheduler) executeWorkflow(workflowID uint) {
	engine := workflow.NewEngine(s.db)
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	
	exec, err := engine.Execute(ctx, workflowID, nil)
	if err != nil {
		logger.Error("execute_workflow_failed", zap.Uint("workflow_id", workflowID), zap.Error(err))
		return
	}
	
	logger.Info("工作流执行完成", zap.Uint("workflow_id", workflowID), zap.Uint("execution_id", exec.ID))
}

// AddTrigger 添加新的触发器（供外部调用）
func AddTrigger(trigger models.Trigger) error {
	if globalScheduler == nil {
		return fmt.Errorf("调度器未初始化")
	}
	return globalScheduler.addTrigger(trigger)
}

// RemoveTrigger 移除触发器
func RemoveTrigger(triggerID uint) error {
	if globalScheduler == nil {
		return fmt.Errorf("调度器未初始化")
	}
	// TODO: 实现移除逻辑（需要保存cron.EntryID）
	return nil
}

// Stop 停止调度器
func Stop() {
	if globalScheduler != nil && globalScheduler.cron != nil {
		globalScheduler.cron.Stop()
	}
}

