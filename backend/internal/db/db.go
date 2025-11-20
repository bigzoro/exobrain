package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"exobrain/backend/internal/config"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// customLogger 自定义 GORM 日志器，过滤预期的 record not found 错误
type customLogger struct {
	logger.Interface
}

func (l *customLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	// 过滤预期的 record not found 错误
	if err != nil && err == gorm.ErrRecordNotFound {
		return // 不记录 record not found 错误
	}
	// 调用默认日志器
	l.Interface.Trace(ctx, begin, fc, err)
}

var (
	conn *gorm.DB
	once sync.Once
)

func Init(cfg *config.Config) error {
	var err error
	once.Do(func() {
		// 优先使用 SQLite（如果设置了 DB_USE_SQLITE 或没有配置 MySQL）
		useSQLite := os.Getenv("DB_USE_SQLITE") == "true" || cfg.DBHost == ""

		if useSQLite {
			// 使用 SQLite
			dbPath := os.Getenv("DB_SQLITE_PATH")
			if dbPath == "" {
				dbPath = "exobrain.db"
			}
			// 使用自定义日志器，过滤 record not found 错误
			customLog := &customLogger{Interface: logger.Default.LogMode(logger.Warn)}
			conf := &gorm.Config{Logger: customLog}
			conn, err = gorm.Open(sqlite.Open(dbPath), conf)
			if err != nil {
				return
			}
			SetDBType(true) // 标记为 SQLite

			// SQLite连接池配置
			sqlDB, derr := conn.DB()
			if derr == nil {
				sqlDB.SetMaxOpenConns(1)    // SQLite只支持单个写连接
				sqlDB.SetMaxIdleConns(1)    // 空闲连接数
				sqlDB.SetConnMaxLifetime(0) // 连接最大生存时间（0表示不限制）
				sqlDB.SetConnMaxIdleTime(0) // 空闲连接最大生存时间
			}

			log.Printf("DB connected: SQLite (%s)", dbPath)
		} else {
			// 使用 MySQL
			dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s",
				cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBParams,
			)
			// 使用自定义日志器，过滤 record not found 错误
			customLog := &customLogger{Interface: logger.Default.LogMode(logger.Warn)}
			conf := &gorm.Config{Logger: customLog}
			conn, err = gorm.Open(mysql.Open(dsn), conf)
			if err != nil {
				return
			}
			SetDBType(false) // 标记为 MySQL
			log.Printf("DB connected: MySQL (%s@%s/%s)", cfg.DBUser, cfg.DBHost, cfg.DBName)

			// MySQL连接池配置
			sqlDB, derr := conn.DB()
			if derr == nil {
				sqlDB.SetMaxOpenConns(30)                 // 最大打开连接数
				sqlDB.SetMaxIdleConns(10)                 // 最大空闲连接数
				sqlDB.SetConnMaxLifetime(0)               // 连接最大生存时间（0表示不限制）
				sqlDB.SetConnMaxIdleTime(5 * time.Minute) // 空闲连接最大生存时间
			}
		}
	})
	return err
}

func DB() *gorm.DB { return conn }
