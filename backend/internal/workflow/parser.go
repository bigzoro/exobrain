package workflow

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ExpressionParser 表达式解析器
type ExpressionParser struct {
	variables map[string]interface{}
}

// NewExpressionParser 创建表达式解析器
func NewExpressionParser(variables map[string]interface{}) *ExpressionParser {
	return &ExpressionParser{
		variables: variables,
	}
}

// ResolveExpression 解析表达式，支持变量替换和简单运算
func (p *ExpressionParser) ResolveExpression(expr string) (interface{}, error) {
	if expr == "" {
		return nil, nil
	}
	
	// 如果是纯变量引用 ${variable}
	if strings.HasPrefix(expr, "${") && strings.HasSuffix(expr, "}") {
		path := strings.TrimPrefix(strings.TrimSuffix(expr, "}"), "${")
		return p.resolveVariable(path)
	}
	
	// 如果包含变量引用，进行替换
	if strings.Contains(expr, "${") {
		return p.replaceVariables(expr)
	}
	
	// 否则直接返回
	return expr, nil
}

// resolveVariable 解析变量路径，支持嵌套访问
// 例如：step1.result.data.field
func (p *ExpressionParser) resolveVariable(path string) (interface{}, error) {
	parts := strings.Split(path, ".")
	
	var current interface{} = p.variables
	
	for _, part := range parts {
		switch v := current.(type) {
		case map[string]interface{}:
			if val, ok := v[part]; ok {
				current = val
			} else {
				return nil, fmt.Errorf("变量 %s 不存在", path)
			}
		case []interface{}:
			// 尝试作为索引访问
			if idx, err := strconv.Atoi(part); err == nil && idx >= 0 && idx < len(v) {
				current = v[idx]
			} else {
				return nil, fmt.Errorf("数组索引 %s 无效", part)
			}
		default:
			return nil, fmt.Errorf("无法访问 %s，类型不匹配", part)
		}
	}
	
	return current, nil
}

// replaceVariables 替换字符串中的变量引用
func (p *ExpressionParser) replaceVariables(expr string) (string, error) {
	// 匹配 ${variable} 或 ${variable.field}
	re := regexp.MustCompile(`\$\{([^}]+)\}`)
	
	result := re.ReplaceAllStringFunc(expr, func(match string) string {
		path := strings.TrimPrefix(strings.TrimSuffix(match, "}"), "${")
		val, err := p.resolveVariable(path)
		if err != nil {
			return match // 如果解析失败，保留原样
		}
		return fmt.Sprintf("%v", val)
	})
	
	return result, nil
}

// EvaluateCondition 评估条件表达式
// 支持简单的比较运算：==, !=, >, <, >=, <=
// 支持逻辑运算：&&, ||, !
func (p *ExpressionParser) EvaluateCondition(condition string) (bool, error) {
	if condition == "" {
		return true, nil
	}
	
	// 先替换变量
	condition, err := p.replaceVariables(condition)
	if err != nil {
		return false, err
	}
	
	// 解析条件表达式
	return p.parseCondition(condition)
}

// parseCondition 解析条件表达式
func (p *ExpressionParser) parseCondition(expr string) (bool, error) {
	expr = strings.TrimSpace(expr)
	
	// 处理逻辑非
	if strings.HasPrefix(expr, "!") {
		subExpr := strings.TrimSpace(strings.TrimPrefix(expr, "!"))
		result, err := p.parseCondition(subExpr)
		return !result, err
	}
	
	// 处理逻辑或
	if strings.Contains(expr, "||") {
		parts := strings.Split(expr, "||")
		for _, part := range parts {
			result, err := p.parseCondition(strings.TrimSpace(part))
			if err != nil {
				return false, err
			}
			if result {
				return true, nil
			}
		}
		return false, nil
	}
	
	// 处理逻辑与
	if strings.Contains(expr, "&&") {
		parts := strings.Split(expr, "&&")
		for _, part := range parts {
			result, err := p.parseCondition(strings.TrimSpace(part))
			if err != nil {
				return false, err
			}
			if !result {
				return false, nil
			}
		}
		return true, nil
	}
	
	// 处理比较运算
	operators := []string{"!=", "==", ">=", "<=", ">", "<"}
	for _, op := range operators {
		if strings.Contains(expr, op) {
			parts := strings.Split(expr, op)
			if len(parts) != 2 {
				continue
			}
			left := strings.TrimSpace(parts[0])
			right := strings.TrimSpace(parts[1])
			
			return p.compareValues(left, op, right)
		}
	}
	
	// 如果没有运算符，尝试作为布尔值解析
	if expr == "true" {
		return true, nil
	}
	if expr == "false" {
		return false, nil
	}
	
	return false, fmt.Errorf("无法解析条件表达式: %s", expr)
}

// compareValues 比较两个值
func (p *ExpressionParser) compareValues(left, op, right string) (bool, error) {
	// 尝试解析为数字
	leftNum, leftIsNum := parseNumber(left)
	rightNum, rightIsNum := parseNumber(right)
	
	if leftIsNum && rightIsNum {
		// 数字比较
		switch op {
		case "==":
			return leftNum == rightNum, nil
		case "!=":
			return leftNum != rightNum, nil
		case ">":
			return leftNum > rightNum, nil
		case "<":
			return leftNum < rightNum, nil
		case ">=":
			return leftNum >= rightNum, nil
		case "<=":
			return leftNum <= rightNum, nil
		}
	}
	
	// 字符串比较
	switch op {
	case "==":
		return left == right, nil
	case "!=":
		return left != right, nil
	default:
		return false, fmt.Errorf("字符串不支持 %s 运算符", op)
	}
}

// parseNumber 尝试解析为数字
func parseNumber(s string) (float64, bool) {
	// 移除引号
	s = strings.Trim(s, `"'`)
	
	// 尝试解析为整数
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return float64(i), true
	}
	
	// 尝试解析为浮点数
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, true
	}
	
	return 0, false
}

// ResolveParams 解析参数，支持变量替换
func (p *ExpressionParser) ResolveParams(params map[string]interface{}) (map[string]interface{}, error) {
	resolved := make(map[string]interface{})
	
	for k, v := range params {
		switch val := v.(type) {
		case string:
			// 尝试解析表达式
			resolvedVal, err := p.ResolveExpression(val)
			if err != nil {
				// 如果解析失败，使用原值
				resolved[k] = val
			} else {
				resolved[k] = resolvedVal
			}
		case map[string]interface{}:
			// 递归处理嵌套对象
			nested, err := p.ResolveParams(val)
			if err != nil {
				return nil, err
			}
			resolved[k] = nested
		case []interface{}:
			// 处理数组
			arr := make([]interface{}, len(val))
			for i, item := range val {
				if str, ok := item.(string); ok {
					resolvedItem, err := p.ResolveExpression(str)
					if err != nil {
						arr[i] = str
					} else {
						arr[i] = resolvedItem
					}
				} else {
					arr[i] = item
				}
			}
			resolved[k] = arr
		default:
			resolved[k] = v
		}
	}
	
	return resolved, nil
}

