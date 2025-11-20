package util

import (
	"fmt"
	"io"
	"mime/multipart"
	"strings"

	"github.com/gabriel-vasile/mimetype"
)

const (
	// MaxFileSize 最大文件大小：10MB
	MaxFileSize = 10 * 1024 * 1024
	
	// MaxImageSize 最大图片大小：5MB
	MaxImageSize = 5 * 1024 * 1024
	
	// AllowedImageTypes 允许的图片类型
	AllowedImageTypes = "image/jpeg,image/png,image/webp"
)

// ValidateFileUpload 验证文件上传
// 返回：是否有效，错误信息
func ValidateFileUpload(fh *multipart.FileHeader, maxSize int64, allowedTypes []string) (bool, string) {
	// 检查文件大小
	if fh.Size > maxSize {
		return false, fmt.Sprintf("文件大小超过限制（最大 %d MB）", maxSize/(1024*1024))
	}
	
	if fh.Size == 0 {
		return false, "文件为空"
	}
	
	// 打开文件检查类型
	file, err := fh.Open()
	if err != nil {
		return false, "无法打开文件"
	}
	defer file.Close()
	
	// 读取前 512 字节用于类型检测
	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return false, "无法读取文件"
	}
	
	// 检测 MIME 类型
	mt := mimetype.Detect(buf[:n])
	
	// 验证类型
	if len(allowedTypes) > 0 {
		allowed := false
		for _, at := range allowedTypes {
			if mt.Is(at) {
				allowed = true
				break
			}
		}
		if !allowed {
			return false, fmt.Sprintf("不支持的文件类型：%s（允许的类型：%s）", mt.String(), strings.Join(allowedTypes, ", "))
		}
	}
	
	return true, ""
}

// ValidateImageUpload 验证图片上传（便捷方法）
func ValidateImageUpload(fh *multipart.FileHeader) (bool, string) {
	allowedTypes := []string{"image/jpeg", "image/png", "image/webp"}
	return ValidateFileUpload(fh, MaxImageSize, allowedTypes)
}

// GetFileExtension 从文件头获取扩展名
func GetFileExtension(fh *multipart.FileHeader, bin []byte) string {
	mt := mimetype.Detect(bin)
	ext := mt.Extension()
	if ext == "" {
		// 从文件名获取
		filename := fh.Filename
		if idx := strings.LastIndex(filename, "."); idx >= 0 {
			ext = filename[idx:]
		}
		if ext == "" {
			ext = ".img"
		}
	}
	return ext
}

