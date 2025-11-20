package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"exobrain/backend/internal/action"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"

	"gorm.io/gorm"
)

// Workflow 工作流定义
type Workflow struct {
	ID          uint                   `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Definition  map[string]interface{} `json:"definition"`
	Enabled     bool                   `json:"enabled"`
	UserID      uint                   `json:"user_id"`
}

// Step 工作流步骤
type Step struct {
	ID       string                 `json:"id"`
	Action   string                 `json:"action"`
	Params   map[string]interface{} `json:"params"`
	OnError  string                 `json:"on_error,omitempty"` // continue, stop, retry
	Retry    int                    `json:"retry,omitempty"`
	Next     string                 `json:"next,omitempty"` // 下一步ID（条件分支）
	Condition string                `json:"condition,omitempty"` // 条件表达式
}

// Execution 工作流执行实例
type Execution struct {
	ID         uint
	WorkflowID uint
	Status     string // pending, running, success, failed
	StartedAt  time.Time
	CompletedAt *time.Time
	Result     map[string]interface{}
	Error      string
	Steps      []StepExecution
}

// StepExecution 步骤执行结果
type StepExecution struct {
	StepID    string
	Status    string
	Result    map[string]interface{}
	Error     string
	StartedAt time.Time
	Duration  time.Duration
}

// Engine 工作流执行引擎
type Engine struct {
	db *gorm.DB
}

func NewEngine(db *gorm.DB) *Engine {
	return &Engine{db: db}
}

// Execute 执行工作流
func (e *Engine) Execute(ctx context.Context, workflowID uint, inputParams map[string]interface{}) (*Execution, error) {
	// 加载工作流定义
	var wf models.Workflow
	if err := e.db.First(&wf, workflowID).Error; err != nil {
		return nil, fmt.Errorf("工作流不存在: %w", err)
	}
	
	if !wf.Enabled {
		return nil, fmt.Errorf("工作流已禁用")
	}
	
	// 解析工作流定义
	var definition map[string]interface{}
	if err := json.Unmarshal(wf.Definition, &definition); err != nil {
		return nil, fmt.Errorf("解析工作流定义失败: %w", err)
	}
	steps, err := e.parseSteps(definition)
	if err != nil {
		return nil, fmt.Errorf("解析工作流定义失败: %w", err)
	}
	
	// 创建执行实例
	exec := &Execution{
		WorkflowID: workflowID,
		Status:     "running",
		StartedAt:  time.Now(),
		Steps:      make([]StepExecution, 0),
	}
	
	// 保存执行记录
	if err := e.saveExecution(exec); err != nil {
		return nil, fmt.Errorf("保存执行记录失败: %w", err)
	}
	
	// 执行步骤
	stepResults := make(map[string]interface{})
	stepResults["input"] = inputParams
	
	// 创建步骤索引，用于快速查找
	stepIndex := make(map[string]int)
	for i, step := range steps {
		stepIndex[step.ID] = i
	}
	
	// 记录已执行的步骤，避免循环
	executedSteps := make(map[string]bool)
	
	// 从第一个步骤开始执行
	currentIndex := 0
	for currentIndex < len(steps) {
		step := steps[currentIndex]
		
		// 检查是否已执行过（防止循环）
		if executedSteps[step.ID] {
			logger.LogWarn("workflow_step_loop_detected", map[string]interface{}{
				"step_id": step.ID,
			})
			break
		}
		executedSteps[step.ID] = true
		
		stepExec := e.executeStep(ctx, step, stepResults)
		exec.Steps = append(exec.Steps, stepExec)
		
		// 保存步骤结果
		stepResults[step.ID] = stepExec.Result
		
		// 处理错误
		if stepExec.Status == "failed" {
			if step.OnError == "stop" {
				exec.Status = "failed"
				exec.Error = stepExec.Error
				break
			} else if step.OnError == "continue" {
				// 继续执行下一步
				currentIndex++
				continue
			} else if step.OnError == "retry" && step.Retry > 0 {
				// 重试逻辑
				retrySuccess := false
				for i := 0; i < step.Retry; i++ {
					time.Sleep(time.Second * time.Duration(i+1))
					retryExec := e.executeStep(ctx, step, stepResults)
					if retryExec.Status == "success" {
						stepExec = retryExec
						stepResults[step.ID] = stepExec.Result
						retrySuccess = true
						break
					}
				}
				if !retrySuccess {
					// 重试失败，根据配置决定是否继续
					if step.OnError == "continue" {
						currentIndex++
						continue
					} else {
						exec.Status = "failed"
						exec.Error = stepExec.Error
						break
					}
				}
			}
		}
		
		// 条件分支和跳转逻辑
		if step.Next != "" {
			// 如果有条件，先评估条件
			if step.Condition != "" {
				parser := NewExpressionParser(stepResults)
				conditionMet, err := parser.EvaluateCondition(step.Condition)
				if err != nil {
					logger.LogWarn("evaluate_condition_failed", map[string]interface{}{
						"step_id":   step.ID,
						"condition": step.Condition,
						"error":     err.Error(),
					})
					// 条件评估失败，继续执行下一步
					currentIndex++
					continue
				}
				
				// 如果条件不满足，继续执行下一步
				if !conditionMet {
					currentIndex++
					continue
				}
			}
			
			// 条件满足或无条件，跳转到指定步骤
			if nextIndex, ok := stepIndex[step.Next]; ok {
				currentIndex = nextIndex
			} else {
				logger.LogWarn("workflow_step_not_found", map[string]interface{}{
					"step_id": step.ID,
					"next":    step.Next,
				})
				// 找不到下一步，继续执行下一个步骤
				currentIndex++
			}
		} else {
			// 没有指定下一步，继续执行下一个步骤
			currentIndex++
		}
	}
	
	// 更新执行状态
	if exec.Status == "running" {
		exec.Status = "success"
	}
	now := time.Now()
	exec.CompletedAt = &now
	exec.Result = stepResults
	
	// 更新执行记录
	if err := e.updateExecution(exec); err != nil {
		logger.LogWarn("update_execution_failed", map[string]interface{}{
			"execution_id": exec.ID,
			"error":        err.Error(),
		})
	}
	
	return exec, nil
}

// executeStep 执行单个步骤
func (e *Engine) executeStep(ctx context.Context, step Step, stepResults map[string]interface{}) StepExecution {
	startTime := time.Now()
	
	// 解析参数（支持变量替换）
	params, err := e.resolveParams(step.Params, stepResults)
	if err != nil {
		return StepExecution{
			StepID:    step.ID,
			Status:    "failed",
			Error:     fmt.Sprintf("解析参数失败: %v", err),
			StartedAt: startTime,
			Duration:  time.Since(startTime),
		}
	}
	
	// 执行工具
	result, err := action.ExecuteTool(ctx, step.Action, params)
	
	duration := time.Since(startTime)
	
	stepExec := StepExecution{
		StepID:    step.ID,
		StartedAt: startTime,
		Duration:  duration,
	}
	
	if err != nil || !result.Success {
		stepExec.Status = "failed"
		if err != nil {
			stepExec.Error = err.Error()
		} else {
			stepExec.Error = result.Error
		}
	} else {
		stepExec.Status = "success"
		stepExec.Result = result.Data
	}
	
	return stepExec
}

// resolveParams 解析参数（支持变量替换）
func (e *Engine) resolveParams(params map[string]interface{}, stepResults map[string]interface{}) (map[string]interface{}, error) {
	parser := NewExpressionParser(stepResults)
	return parser.ResolveParams(params)
}

// parseSteps 解析工作流步骤
func (e *Engine) parseSteps(definition map[string]interface{}) ([]Step, error) {
	stepsData, ok := definition["steps"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("工作流定义中缺少 'steps'")
	}
	
	steps := make([]Step, 0, len(stepsData))
	for _, stepData := range stepsData {
		stepMap, ok := stepData.(map[string]interface{})
		if !ok {
			continue
		}
		
		step := Step{}
		if id, ok := stepMap["id"].(string); ok {
			step.ID = id
		}
		if action, ok := stepMap["action"].(string); ok {
			step.Action = action
		}
		if params, ok := stepMap["params"].(map[string]interface{}); ok {
			step.Params = params
		}
		if onError, ok := stepMap["on_error"].(string); ok {
			step.OnError = onError
		}
		if retry, ok := stepMap["retry"].(float64); ok {
			step.Retry = int(retry)
		}
		if next, ok := stepMap["next"].(string); ok {
			step.Next = next
		}
		if condition, ok := stepMap["condition"].(string); ok {
			step.Condition = condition
		}
		
		steps = append(steps, step)
	}
	
	return steps, nil
}

// saveExecution 保存执行记录
func (e *Engine) saveExecution(exec *Execution) error {
	execModel := models.WorkflowExecution{
		WorkflowID: exec.WorkflowID,
		Status:     exec.Status,
		StartedAt:  exec.StartedAt,
	}
	
	if err := e.db.Create(&execModel).Error; err != nil {
		return err
	}
	
	exec.ID = execModel.ID
	return nil
}

// updateExecution 更新执行记录
func (e *Engine) updateExecution(exec *Execution) error {
	resultJSON, _ := json.Marshal(exec.Result)
	
	updates := map[string]interface{}{
		"status":       exec.Status,
		"completed_at": exec.CompletedAt,
		"result":       string(resultJSON),
		"error":        exec.Error,
	}
	
	return e.db.Model(&models.WorkflowExecution{}).
		Where("id = ?", exec.ID).
		Updates(updates).Error
}

