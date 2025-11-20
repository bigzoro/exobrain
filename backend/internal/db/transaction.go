package db

import (
	"exobrain/backend/internal/logger"
	"gorm.io/gorm"
	"go.uber.org/zap"
)

// Transaction 事务执行函数类型
type Transaction func(*gorm.DB) error

// WithTransaction 在事务中执行函数
func WithTransaction(fn Transaction) error {
	return WithTransactionDB(DB(), fn)
}

// WithTransactionDB 在指定数据库连接的事务中执行函数
func WithTransactionDB(db *gorm.DB, fn Transaction) error {
	tx := db.Begin()
	if tx.Error != nil {
		logger.Error("begin transaction failed", logger.ErrorField(tx.Error))
		return tx.Error
	}

	// 执行函数
	if err := fn(tx); err != nil {
		// 回滚事务
		if rbErr := tx.Rollback().Error; rbErr != nil {
			logger.Error("rollback transaction failed",
				logger.ErrorField(rbErr),
				zap.Error(err),
			)
		} else {
			logger.Debug("transaction rolled back", logger.ErrorField(err))
		}
		return err
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		logger.Error("commit transaction failed", logger.ErrorField(err))
		return err
	}

	return nil
}

// TransactionWithResult 带返回值的事务执行函数类型
type TransactionWithResult[T any] func(*gorm.DB) (T, error)

// WithTransactionResult 在事务中执行函数并返回结果
func WithTransactionResult[T any](fn TransactionWithResult[T]) (T, error) {
	return WithTransactionResultDB(DB(), fn)
}

// WithTransactionResultDB 在指定数据库连接的事务中执行函数并返回结果
func WithTransactionResultDB[T any](db *gorm.DB, fn TransactionWithResult[T]) (T, error) {
	var zero T
	
	tx := db.Begin()
	if tx.Error != nil {
		logger.Error("begin transaction failed", logger.ErrorField(tx.Error))
		return zero, tx.Error
	}

	// 执行函数
	result, err := fn(tx)
	if err != nil {
		// 回滚事务
		if rbErr := tx.Rollback().Error; rbErr != nil {
			logger.Error("rollback transaction failed",
				logger.ErrorField(rbErr),
				zap.Error(err),
			)
		} else {
			logger.Debug("transaction rolled back", logger.ErrorField(err))
		}
		return zero, err
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		logger.Error("commit transaction failed", logger.ErrorField(err))
		return zero, err
	}

	return result, nil
}

