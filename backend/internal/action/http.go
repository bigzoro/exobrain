package action

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// HTTPTool HTTP工具
type HTTPTool struct {
	client *http.Client
}

func NewHTTPTool() *HTTPTool {
	return &HTTPTool{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (t *HTTPTool) Name() string {
	return "http_request"
}

func (t *HTTPTool) Description() string {
	return "发送HTTP请求。支持GET、POST、PUT、DELETE等方法，可设置请求头、请求体。"
}

func (t *HTTPTool) ValidateParams(params map[string]interface{}) error {
	method := GetStringParam(params, "method", "")
	if method == "" {
		return fmt.Errorf("参数 'method' 是必需的（GET、POST、PUT、DELETE等）")
	}
	
	url := GetStringParam(params, "url", "")
	if url == "" {
		return fmt.Errorf("参数 'url' 是必需的")
	}
	
	return nil
}

func (t *HTTPTool) Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error) {
	method := GetStringParam(params, "method", "GET")
	url := GetStringParam(params, "url", "")
	headers := make(map[string]string)
	body := GetStringParam(params, "body", "")
	timeout := GetIntParam(params, "timeout", 30)
	
	// 解析请求头
	if headersParam, ok := params["headers"].(map[string]interface{}); ok {
		for k, v := range headersParam {
			if str, ok := v.(string); ok {
				headers[k] = str
			}
		}
	}
	
	// 如果body是对象，转换为JSON
	var bodyReader io.Reader
	if body != "" {
		// 尝试解析为JSON对象
		var bodyObj map[string]interface{}
		if err := json.Unmarshal([]byte(body), &bodyObj); err == nil {
			// 是JSON对象，重新序列化
			bodyBytes, _ := json.Marshal(bodyObj)
			bodyReader = bytes.NewReader(bodyBytes)
			if _, ok := headers["Content-Type"]; !ok {
				headers["Content-Type"] = "application/json"
			}
		} else {
			// 是普通字符串
			bodyReader = bytes.NewReader([]byte(body))
		}
	}
	
	// 创建请求
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("创建请求失败: %v", err),
		}, err
	}
	
	// 设置请求头
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	
	// 设置超时
	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}
	
	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("请求失败: %v", err),
		}, err
	}
	defer resp.Body.Close()
	
	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("读取响应失败: %v", err),
		}, err
	}
	
	// 尝试解析为JSON
	var respJSON interface{}
	if err := json.Unmarshal(respBody, &respJSON); err == nil {
		return &ToolResult{
			Success: true,
			Data: map[string]interface{}{
				"status_code": resp.StatusCode,
				"headers":     resp.Header,
				"body":         respJSON,
			},
			Message: fmt.Sprintf("请求成功，状态码: %d", resp.StatusCode),
		}, nil
	}
	
	// 不是JSON，返回文本
	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"status_code": resp.StatusCode,
			"headers":     resp.Header,
			"body":        string(respBody),
		},
		Message: fmt.Sprintf("请求成功，状态码: %d", resp.StatusCode),
	}, nil
}

// WebhookTool Webhook工具（HTTP工具的简化版）
type WebhookTool struct {
	httpTool *HTTPTool
}

func NewWebhookTool() *WebhookTool {
	return &WebhookTool{
		httpTool: NewHTTPTool(),
	}
}

func (t *WebhookTool) Name() string {
	return "call_webhook"
}

func (t *WebhookTool) Description() string {
	return "调用Webhook。发送POST请求到指定URL，通常用于触发外部服务。"
}

func (t *WebhookTool) ValidateParams(params map[string]interface{}) error {
	url := GetStringParam(params, "url", "")
	if url == "" {
		return fmt.Errorf("参数 'url' 是必需的")
	}
	return nil
}

func (t *WebhookTool) Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error) {
	url := GetStringParam(params, "url", "")
	payload := params["payload"]
	
	// 构建请求参数
	httpParams := map[string]interface{}{
		"method": "POST",
		"url":    url,
		"headers": map[string]interface{}{
			"Content-Type": "application/json",
		},
	}
	
	// 将payload转换为JSON字符串
	if payload != nil {
		payloadJSON, err := json.Marshal(payload)
		if err != nil {
			return &ToolResult{
				Success: false,
				Error:   fmt.Sprintf("序列化payload失败: %v", err),
			}, err
		}
		httpParams["body"] = string(payloadJSON)
	}
	
	// 使用HTTP工具执行
	return t.httpTool.Execute(ctx, httpParams)
}

