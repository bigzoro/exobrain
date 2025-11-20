package action

import (
	"context"
	"encoding/json"
	"fmt"
)

// Tool 定义执行工具的接口
type Tool interface {
	// Name 返回工具名称
	Name() string
	
	// Description 返回工具描述
	Description() string
	
	// Execute 执行工具操作
	Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error)
	
	// ValidateParams 验证参数
	ValidateParams(params map[string]interface{}) error
}

// ToolResult 工具执行结果
type ToolResult struct {
	Success bool                   `json:"success"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Message string                 `json:"message,omitempty"`
	Error   string                 `json:"error,omitempty"`
}

// ToolRegistry 工具注册表
type ToolRegistry struct {
	tools map[string]Tool
}

var globalRegistry = &ToolRegistry{
	tools: make(map[string]Tool),
}

// Register 注册工具
func Register(tool Tool) {
	globalRegistry.tools[tool.Name()] = tool
}

// Get 获取工具
func Get(name string) (Tool, error) {
	tool, ok := globalRegistry.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool %s not found", name)
	}
	return tool, nil
}

// List 列出所有工具
func List() []Tool {
	tools := make([]Tool, 0, len(globalRegistry.tools))
	for _, tool := range globalRegistry.tools {
		tools = append(tools, tool)
	}
	return tools
}

// ExecuteTool 执行工具（便捷方法）
func ExecuteTool(ctx context.Context, name string, params map[string]interface{}) (*ToolResult, error) {
	tool, err := Get(name)
	if err != nil {
		return &ToolResult{
			Success: false,
			Error:   err.Error(),
		}, err
	}
	
	if err := tool.ValidateParams(params); err != nil {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("invalid params: %v", err),
		}, err
	}
	
	return tool.Execute(ctx, params)
}

// ToolParams 工具参数辅助函数
func GetStringParam(params map[string]interface{}, key string, defaultValue string) string {
	if v, ok := params[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return defaultValue
}

func GetIntParam(params map[string]interface{}, key string, defaultValue int) int {
	if v, ok := params[key]; ok {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		case json.Number:
			if i, err := val.Int64(); err == nil {
				return int(i)
			}
		}
	}
	return defaultValue
}

func GetBoolParam(params map[string]interface{}, key string, defaultValue bool) bool {
	if v, ok := params[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return defaultValue
}

