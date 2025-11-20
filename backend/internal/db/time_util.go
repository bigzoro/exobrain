package db

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// ScanMaxTime 安全地扫描 MAX(created_at) 查询结果
// 当没有匹配行时，返回 nil 而不是错误
func ScanMaxTime(db *gorm.DB, model interface{}) (*time.Time, error) {
	var nullTime sql.NullTime
	err := db.Model(model).
		Select("MAX(created_at)").
		Scan(&nullTime).Error
	
	if err != nil {
		return nil, err
	}
	
	if nullTime.Valid {
		return &nullTime.Time, nil
	}
	
	return nil, nil
}

// ScanMaxTimeWithCondition 带条件的 MAX(created_at) 查询
func ScanMaxTimeWithCondition(db *gorm.DB, model interface{}, condition string, args ...interface{}) (*time.Time, error) {
	var nullTime sql.NullTime
	query := db.Model(model)
	
	if condition != "" {
		query = query.Where(condition, args...)
	}
	
	err := query.Select("MAX(created_at)").
		Scan(&nullTime).Error
	
	if err != nil {
		return nil, err
	}
	
	if nullTime.Valid {
		return &nullTime.Time, nil
	}
	
	return nil, nil
}

// GetLastActivityTime 获取多个模型中的最新活动时间
// 注意：需要传入 gorm.DB 实例，避免循环依赖
func GetLastActivityTime(db *gorm.DB, models ...interface{}) (*time.Time, error) {
	var lastTime *time.Time
	
	for _, model := range models {
		t, err := ScanMaxTime(db, model)
		if err != nil {
			return nil, err
		}
		
		if t != nil && !t.IsZero() {
			if lastTime == nil || t.After(*lastTime) {
				lastTime = t
			}
		}
	}
	
	return lastTime, nil
}

