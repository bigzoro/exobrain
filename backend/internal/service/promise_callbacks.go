package service

import (
	"exobrain/backend/internal/models"

	"gorm.io/gorm"
)

// RegisterPromiseCallbacks 注册基于 GORM 的 Note 级回调，避免 models→service 的循环依赖。
func RegisterPromiseCallbacks(db *gorm.DB) error {
	// AfterCreate
	db.Callback().Create().After("gorm:create").Register("exobrain:promise_extract_after_create", func(tx *gorm.DB) {
		if tx == nil || tx.Statement == nil || tx.Statement.Dest == nil {
			return
		}
		switch v := tx.Statement.Dest.(type) {
		case *models.Note:
			_ = ExtractAndCreatePromisesForNote(tx, v)
		case models.Note:
			n := v
			_ = ExtractAndCreatePromisesForNote(tx, &n)
		case *[]models.Note:
			for i := range *v {
				_ = ExtractAndCreatePromisesForNote(tx, &(*v)[i])
			}
		case []models.Note:
			for i := range v {
				_ = ExtractAndCreatePromisesForNote(tx, &v[i])
			}
		default:
			// 其他类型忽略
		}
	})

	// AfterUpdate
	db.Callback().Update().After("gorm:update").Register("exobrain:promise_extract_after_update", func(tx *gorm.DB) {
		if tx == nil || tx.Statement == nil || tx.Statement.Dest == nil {
			return
		}
		clean := func(n *models.Note) {
			_ = tx.Where("source_note_id = ? AND status = ?", n.ID, "pending").Delete(&models.Promise{}).Error
			_ = ExtractAndCreatePromisesForNote(tx, n)
		}
		switch v := tx.Statement.Dest.(type) {
		case *models.Note:
			clean(v)
		case models.Note:
			n := v
			clean(&n)
		case *[]models.Note:
			for i := range *v {
				clean(&(*v)[i])
			}
		case []models.Note:
			for i := range v {
				clean(&v[i])
			}
		default:
		}
	})

	return nil
}
