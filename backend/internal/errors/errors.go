package errors

import (
	"fmt"
	"net/http"
)

// ErrorCode 错误码类型
type ErrorCode int

const (
	// 通用错误码
	ErrCodeOK ErrorCode = 0
	ErrCodeInternal ErrorCode = 500
	ErrCodeBadRequest ErrorCode = 400
	ErrCodeUnauthorized ErrorCode = 401
	ErrCodeForbidden ErrorCode = 403
	ErrCodeNotFound ErrorCode = 404
	ErrCodeConflict ErrorCode = 409
	ErrCodeTooManyRequests ErrorCode = 429
	
	// 业务错误码 (1000+)
	ErrCodeUserNotFound ErrorCode = 1001
	ErrCodeUserExists ErrorCode = 1002
	ErrCodeInvalidCredentials ErrorCode = 1003
	ErrCodeTokenExpired ErrorCode = 1004
	ErrCodeTokenInvalid ErrorCode = 1005
	ErrCodeTokenBlacklisted ErrorCode = 1006
	
	ErrCodeNoteNotFound ErrorCode = 2001
	ErrCodeReminderNotFound ErrorCode = 2002
	ErrCodeFolderNotFound ErrorCode = 2003
	
	ErrCodeDatabaseError ErrorCode = 3001
	ErrCodeValidationError ErrorCode = 3002
)

// AppError 应用错误结构
type AppError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
	HTTPStatus int    `json:"-"`
}

func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("[%d] %s: %s", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// NewAppError 创建应用错误
func NewAppError(code ErrorCode, message string, details ...string) *AppError {
	err := &AppError{
		Code:    code,
		Message: message,
		HTTPStatus: getHTTPStatus(code),
	}
	if len(details) > 0 {
		err.Details = details[0]
	}
	return err
}

// getHTTPStatus 根据错误码返回HTTP状态码
func getHTTPStatus(code ErrorCode) int {
	switch code {
	case ErrCodeOK:
		return http.StatusOK
	case ErrCodeBadRequest, ErrCodeValidationError:
		return http.StatusBadRequest
	case ErrCodeUnauthorized, ErrCodeInvalidCredentials, ErrCodeTokenExpired, ErrCodeTokenInvalid, ErrCodeTokenBlacklisted:
		return http.StatusUnauthorized
	case ErrCodeForbidden:
		return http.StatusForbidden
	case ErrCodeNotFound, ErrCodeUserNotFound, ErrCodeNoteNotFound, ErrCodeReminderNotFound, ErrCodeFolderNotFound:
		return http.StatusNotFound
	case ErrCodeConflict, ErrCodeUserExists:
		return http.StatusConflict
	case ErrCodeTooManyRequests:
		return http.StatusTooManyRequests
	case ErrCodeInternal, ErrCodeDatabaseError:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// 预定义错误
var (
	ErrInternal = NewAppError(ErrCodeInternal, "内部服务器错误")
	ErrBadRequest = NewAppError(ErrCodeBadRequest, "请求参数错误")
	ErrUnauthorized = NewAppError(ErrCodeUnauthorized, "未授权")
	ErrForbidden = NewAppError(ErrCodeForbidden, "禁止访问")
	ErrNotFound = NewAppError(ErrCodeNotFound, "资源不存在")
	
	ErrUserNotFound = NewAppError(ErrCodeUserNotFound, "用户不存在")
	ErrUserExists = NewAppError(ErrCodeUserExists, "用户已存在")
	ErrInvalidCredentials = NewAppError(ErrCodeInvalidCredentials, "用户名或密码错误")
	ErrTokenExpired = NewAppError(ErrCodeTokenExpired, "Token已过期")
	ErrTokenInvalid = NewAppError(ErrCodeTokenInvalid, "Token无效")
	ErrTokenBlacklisted = NewAppError(ErrCodeTokenBlacklisted, "Token已被注销")
	
	ErrNoteNotFound = NewAppError(ErrCodeNoteNotFound, "笔记不存在")
	ErrReminderNotFound = NewAppError(ErrCodeReminderNotFound, "提醒不存在")
	ErrFolderNotFound = NewAppError(ErrCodeFolderNotFound, "文件夹不存在")
	
	ErrDatabaseError = NewAppError(ErrCodeDatabaseError, "数据库操作失败")
	ErrValidationError = NewAppError(ErrCodeValidationError, "数据验证失败")
)

// WrapError 包装错误，添加详细信息
func WrapError(err *AppError, details string) *AppError {
	return NewAppError(err.Code, err.Message, details)
}

