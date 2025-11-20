package action

import (
	"context"
	"fmt"
	"os"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/service"
)

// EmailTool 邮件工具
type EmailTool struct {
	cfg *config.Config
}

func NewEmailTool(cfg *config.Config) *EmailTool {
	return &EmailTool{cfg: cfg}
}

func (t *EmailTool) Name() string {
	return "send_email"
}

func (t *EmailTool) Description() string {
	return "发送邮件。支持纯文本和HTML格式。参数：to(必需), subject(必需), body或html_body(至少一个), attachments(可选，数组格式，每个元素包含file_path和filename)"
}

func (t *EmailTool) ValidateParams(params map[string]interface{}) error {
	to := GetStringParam(params, "to", "")
	if to == "" {
		return fmt.Errorf("参数 'to' 是必需的")
	}
	
	subject := GetStringParam(params, "subject", "")
	if subject == "" {
		return fmt.Errorf("参数 'subject' 是必需的")
	}
	
	body := GetStringParam(params, "body", "")
	htmlBody := GetStringParam(params, "html_body", "")
	if body == "" && htmlBody == "" {
		return fmt.Errorf("参数 'body' 或 'html_body' 至少需要一个")
	}
	
	return nil
}

func (t *EmailTool) Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error) {
	to := GetStringParam(params, "to", "")
	subject := GetStringParam(params, "subject", "")
	body := GetStringParam(params, "body", "")
	htmlBody := GetStringParam(params, "html_body", "")
	
	// 检查Postmark配置
	if os.Getenv("POSTMARK_SERVER_TOKEN") == "" {
		return &ToolResult{
			Success: false,
			Error:   "邮件服务未配置（POSTMARK_SERVER_TOKEN）",
		}, fmt.Errorf("邮件服务未配置")
	}
	
	mailer, err := service.NewPostmarkMailer()
	if err != nil {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("创建邮件客户端失败: %v", err),
		}, err
	}
	
	// 优先使用HTML，否则使用纯文本
	content := htmlBody
	if content == "" {
		content = body
	}
	
	// 处理附件（如果提供）
	var attachments []string
	if atts, ok := params["attachments"].([]interface{}); ok {
		for _, att := range atts {
			if attMap, ok := att.(map[string]interface{}); ok {
				if filePath, ok := attMap["file_path"].(string); ok {
					// 验证文件是否存在
					if _, err := os.Stat(filePath); err == nil {
						attachments = append(attachments, filePath)
					}
				}
			}
		}
	}
	
	// 发送邮件（支持附件）
	err = mailer.SendWithAttachments(to, subject, content, attachments)
	
	if err != nil {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("发送邮件失败: %v", err),
		}, err
	}
	
	return &ToolResult{
		Success: true,
		Message: fmt.Sprintf("邮件已发送至 %s", to),
		Data: map[string]interface{}{
			"to":          to,
			"subject":     subject,
			"attachments": len(attachments),
		},
	}, nil
}

