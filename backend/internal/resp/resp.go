package resp

import (
	"exobrain/backend/internal/errors"
)

type R struct {
	Ok    bool        `json:"ok"`
	Data  interface{} `json:"data,omitempty"`
	Err   string      `json:"err,omitempty"`
	Code  int         `json:"code,omitempty"`  // 错误码
	Details string    `json:"details,omitempty"` // 错误详情
}

func OK(data interface{}) R { return R{Ok: true, Data: data} }
func ERR(msg string) R      { return R{Ok: false, Err: msg} }

// Error 从AppError创建响应
func Error(err *errors.AppError) R {
	return R{
		Ok:      false,
		Err:     err.Message,
		Code:    int(err.Code),
		Details: err.Details,
	}
}

// ErrorWithStatus 从AppError创建响应并返回HTTP状态码
func ErrorWithStatus(err *errors.AppError) (R, int) {
	return Error(err), err.HTTPStatus
}

// ErrorResponse 错误响应辅助函数
func ErrorResponse(c interface{}, err *errors.AppError) {
	// 这里需要根据实际的gin.Context类型来处理
	// 为了保持兼容性，先保留原有接口
}

// Success 成功响应
func Success(data interface{}) R {
	return OK(data)
}
