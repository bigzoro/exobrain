package api

import (
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}

// FindOr404 查找记录，不存在返回404错误
func FindOr404(c *gin.Context, model interface{}, id uint) error {
	if id == 0 {
		HandleBadRequest(c, "无效的ID")
		return gorm.ErrRecordNotFound
	}
	if err := db.DB().First(model, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.Error(errors.ErrNotFound)
		} else {
			c.Error(errors.WrapError(errors.ErrDatabaseError, err.Error()))
		}
		c.Abort()
		return err
	}
	return nil
}

// FindOr400 查找记录，ID无效返回400错误
func FindOr400(c *gin.Context, model interface{}, id uint) error {
	if id == 0 {
		HandleBadRequest(c, "无效的ID")
		return gorm.ErrRecordNotFound
	}
	return FindOr404(c, model, id)
}

// HandleDBError 统一处理数据库错误
func HandleDBError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	if err == gorm.ErrRecordNotFound {
		c.Error(errors.ErrNotFound)
		c.Abort()
		return true
	}
	c.Error(errors.WrapError(errors.ErrDatabaseError, err.Error()))
	c.Abort()
	return true
}

// HandleError 统一处理应用错误
func HandleError(c *gin.Context, err *errors.AppError) {
	c.Error(err)
	c.Abort()
}

// HandleValidationError 处理验证错误
func HandleValidationError(c *gin.Context, message string) {
	appErr := errors.NewAppError(errors.ErrCodeValidationError, message)
	HandleError(c, appErr)
}

// HandleNotFound 处理资源不存在错误
func HandleNotFound(c *gin.Context, resource string) {
	appErr := errors.NewAppError(errors.ErrCodeNotFound, resource+"不存在")
	HandleError(c, appErr)
}

// HandleBadRequest 处理请求参数错误
func HandleBadRequest(c *gin.Context, message string) {
	appErr := errors.NewAppError(errors.ErrCodeBadRequest, message)
	HandleError(c, appErr)
}

// HandleInternalError 处理内部服务器错误
func HandleInternalError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	appErr := errors.WrapError(errors.ErrInternal, err.Error())
	HandleError(c, appErr)
}
