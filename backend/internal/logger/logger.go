package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	instance *zap.Logger
	once     sync.Once
)

// Init 初始化日志系统
func Init(env string) error {
	var err error
	once.Do(func() {
		var config zap.Config
		
		if env == "production" || env == "prod" {
			// 生产环境：JSON格式，只输出Warn及以上级别
			config = zap.NewProductionConfig()
			config.Level = zap.NewAtomicLevelAt(zapcore.WarnLevel)
		} else {
			// 开发环境：Console格式，输出所有级别
			config = zap.NewDevelopmentConfig()
			config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		}
		
		// 设置输出到文件和控制台
		config.OutputPaths = []string{"stdout"}
		config.ErrorOutputPaths = []string{"stderr"}
		
		instance, err = config.Build(zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
		if err != nil {
			return
		}
	})
	return err
}

// GetLogger 获取日志实例
func GetLogger() *zap.Logger {
	if instance == nil {
		// 如果未初始化，使用默认配置
		_ = Init(os.Getenv("APP_ENV"))
	}
	return instance
}

// Info 记录信息日志
func Info(msg string, fields ...zap.Field) {
	GetLogger().Info(msg, fields...)
}

// Warn 记录警告日志
func Warn(msg string, fields ...zap.Field) {
	GetLogger().Warn(msg, fields...)
}

// Error 记录错误日志
func Error(msg string, fields ...zap.Field) {
	GetLogger().Error(msg, fields...)
}

// Debug 记录调试日志
func Debug(msg string, fields ...zap.Field) {
	GetLogger().Debug(msg, fields...)
}

// Fatal 记录致命错误并退出
func Fatal(msg string, fields ...zap.Field) {
	GetLogger().Fatal(msg, fields...)
}

// Sync 同步日志缓冲区
func Sync() error {
	if instance != nil {
		return instance.Sync()
	}
	return nil
}

// 常用字段辅助函数
func UserID(id uint) zap.Field {
	return zap.Uint("user_id", id)
}

func Username(name string) zap.Field {
	return zap.String("username", name)
}

func RequestID(id string) zap.Field {
	return zap.String("request_id", id)
}

func Duration(d interface{}) zap.Field {
	return zap.Any("duration", d)
}

func ErrorField(err error) zap.Field {
	return zap.Error(err)
}

func String(key, value string) zap.Field {
	return zap.String(key, value)
}

func Int(key string, value int) zap.Field {
	return zap.Int(key, value)
}

func Uint(key string, value uint) zap.Field {
	return zap.Uint(key, value)
}

// LogDBError 记录数据库错误（兼容util包）
func LogDBError(operation string, err error, query string, args ...interface{}) {
	if err == nil {
		return
	}
	fields := []zap.Field{
		zap.String("operation", operation),
		zap.String("query", query),
		zap.Error(err),
	}
	if len(args) > 0 && len(args) <= 5 {
		fields = append(fields, zap.Any("args", args))
	}
	GetLogger().Error("database error", fields...)
}

// LogOperation 记录操作日志（带时间，兼容util包）
func LogOperation(operation string, duration interface{}, success bool, context ...map[string]interface{}) {
	fields := []zap.Field{
		zap.String("operation", operation),
		zap.Bool("success", success),
	}
	
	if duration != nil {
		fields = append(fields, zap.Any("duration", duration))
	}
	
	if len(context) > 0 && context[0] != nil {
		for k, v := range context[0] {
			fields = append(fields, zap.Any(k, v))
		}
	}
	
	level := zapcore.InfoLevel
	if !success {
		level = zapcore.ErrorLevel
	}
	GetLogger().Check(level, "operation").Write(fields...)
}

// LogError 记录错误日志（兼容util包）
func LogError(operation string, err error, context ...map[string]interface{}) {
	if err == nil {
		return
	}
	fields := []zap.Field{
		zap.String("operation", operation),
		zap.Error(err),
	}
	if len(context) > 0 && context[0] != nil {
		for k, v := range context[0] {
			fields = append(fields, zap.Any(k, v))
		}
	}
	GetLogger().Error("error", fields...)
}

// LogWarn 记录警告日志（兼容util包）
func LogWarn(message string, context ...map[string]interface{}) {
	fields := []zap.Field{
		zap.String("message", message),
	}
	if len(context) > 0 && context[0] != nil {
		for k, v := range context[0] {
			fields = append(fields, zap.Any(k, v))
		}
	}
	GetLogger().Warn("warning", fields...)
}

// LogInfo 记录信息日志（兼容util包）
func LogInfo(message string, context ...map[string]interface{}) {
	fields := []zap.Field{
		zap.String("message", message),
	}
	if len(context) > 0 && context[0] != nil {
		for k, v := range context[0] {
			fields = append(fields, zap.Any(k, v))
		}
	}
	GetLogger().Info("info", fields...)
}

// LogFileUpload 记录文件上传日志（兼容util包）
func LogFileUpload(filename string, size int64, success bool, err error) {
	fields := []zap.Field{
		zap.String("filename", filename),
		zap.Int64("size", size),
		zap.Bool("success", success),
	}
	
	if err != nil {
		fields = append(fields, zap.Error(err))
		GetLogger().Error("file upload", fields...)
	} else {
		GetLogger().Info("file upload", fields...)
	}
}

