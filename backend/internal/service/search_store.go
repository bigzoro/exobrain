package service

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type SearchVec struct {
	DocKind   string `gorm:"primaryKey;size:16"` // note/ocr/chat/...
	DocID     int64  `gorm:"primaryKey;index"`
	Dim       int
	Vec       []byte `gorm:"type:blob"`
	UpdatedAt time.Time
}

func MigrateSearch(db *gorm.DB) error {
	return db.AutoMigrate(&SearchVec{})
}

// 示例：为最近 N 条 notes 重建向量（手动调用）
func ReindexRecentNotes(ctx context.Context, db *gorm.DB, emb Embedder, limit int) error {
	if limit <= 0 || limit > 2000 {
		limit = 200
	}
	var rows []struct {
		ID      int64
		Title   string
		Content string
	}
	if err := db.Table("notes").
		Select("id, title, content").
		Order("updated_at DESC").
		Limit(limit).
		Scan(&rows).Error; err != nil {
		return err
	}
	texts := make([]string, 0, len(rows))
	for _, r := range rows {
		texts = append(texts, r.Title+" "+r.Content)
	}
	vecs, err := emb.Embed(ctx, texts)
	if err != nil || len(vecs) != len(rows) {
		return err
	}
	now := time.Now()
	for i, r := range rows {
		v := vecs[i]
		blob := encodeFloat32s(v)
		_ = db.Clauses(). // upsert
					Table("search_vecs").
					Where("doc_kind=? AND doc_id=?", "note", r.ID).
					Assign(map[string]any{
				"dim":        len(v),
				"vec":        blob,
				"updated_at": now,
			}).Create(&SearchVec{
			DocKind:   "note",
			DocID:     r.ID,
			Dim:       len(v),
			Vec:       blob,
			UpdatedAt: now,
		}).Error
	}
	return nil
}
