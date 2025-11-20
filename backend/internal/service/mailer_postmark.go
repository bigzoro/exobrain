package service

import (
	"encoding/base64"
	"errors"
	"os"
	"strings"

	"github.com/keighl/postmark"
)

type PostmarkMailer struct {
	Client *postmark.Client
	From   string
}

func NewPostmarkMailer() (*PostmarkMailer, error) {
	token := strings.TrimSpace(os.Getenv("POSTMARK_SERVER_TOKEN"))
	from := strings.TrimSpace(os.Getenv("POSTMARK_FROM"))
	if token == "" || from == "" {
		return nil, errors.New("postmark is not configured: POSTMARK_SERVER_TOKEN/POSTMARK_FROM")
	}
	cl := postmark.NewClient("", token)
	return &PostmarkMailer{Client: cl, From: from}, nil
}

func (m *PostmarkMailer) Send(to, subject, html string) error {
	return m.SendWithAttachments(to, subject, html, nil)
}

// SendWithAttachments 发送带附件的邮件
func (m *PostmarkMailer) SendWithAttachments(to, subject, html string, attachments []string) error {
	if m == nil || m.Client == nil {
		return errors.New("mailer not initialized")
	}
	
	email := postmark.Email{
		From:     m.From,
		To:       to,
		Subject:  subject,
		HtmlBody: html,
	}
	
	// 添加附件
	if len(attachments) > 0 {
		email.Attachments = make([]postmark.Attachment, 0, len(attachments))
		for _, filePath := range attachments {
			// 读取文件内容
			fileContent, err := os.ReadFile(filePath)
			if err != nil {
				continue // 跳过无法读取的文件
			}
			
			// 获取文件名
			filename := filePath
			if lastSlash := strings.LastIndex(filePath, "/"); lastSlash >= 0 {
				filename = filePath[lastSlash+1:]
			} else if lastBackslash := strings.LastIndex(filePath, "\\"); lastBackslash >= 0 {
				filename = filePath[lastBackslash+1:]
			}
			
			// 检测内容类型
			contentType := "application/octet-stream"
			if strings.HasSuffix(strings.ToLower(filename), ".pdf") {
				contentType = "application/pdf"
			} else if strings.HasSuffix(strings.ToLower(filename), ".jpg") || strings.HasSuffix(strings.ToLower(filename), ".jpeg") {
				contentType = "image/jpeg"
			} else if strings.HasSuffix(strings.ToLower(filename), ".png") {
				contentType = "image/png"
			} else if strings.HasSuffix(strings.ToLower(filename), ".txt") {
				contentType = "text/plain"
			}
			
			// Base64编码文件内容
			contentBase64 := base64.StdEncoding.EncodeToString(fileContent)
			
			email.Attachments = append(email.Attachments, postmark.Attachment{
				Name:        filename,
				Content:     contentBase64,
				ContentType: contentType,
			})
		}
	}
	
	_, err := m.Client.SendEmail(email)
	return err
}
