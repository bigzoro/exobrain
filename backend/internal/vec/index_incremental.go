package vec

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

const (
	indexCacheFile = "tfidf_index.gob"
	indexCacheDir  = "cache"
)

// IncrementalUpdate 增量更新索引（只更新新增或修改的笔记）
func IncrementalUpdate() error {
	ix.mu.RLock()
	lastUpdateTime := ix.builtAt
	ix.mu.RUnlock()

	if lastUpdateTime.IsZero() {
		// 如果索引未构建，进行全量重建
		return rebuild()
	}

	// 查询自上次更新后新增或修改的笔记
	var notes []models.Note
	if err := db.DB().Model(&models.Note{}).
		Select("id, title, raw, updated_at").
		Where("updated_at > ? OR created_at > ?", lastUpdateTime, lastUpdateTime).
		Find(&notes).Error; err != nil {
		return err
	}

	if len(notes) == 0 {
		// 没有更新，直接返回
		return nil
	}

	// 增量更新索引（需要写锁）
	ix.mu.Lock()
	defer ix.mu.Unlock()

	for _, n := range notes {
		// 删除旧索引（如果存在）
		removeNoteFromIndex(n.ID)

		// 添加新索引
		text := n.Title + " " + n.Raw
		toks := tokenize(text)
		if len(toks) == 0 {
			continue
		}

		ix.docTokens[n.ID] = len(toks)
		tf := map[string]int{}
		for _, t := range toks {
			tf[t]++
		}

		for t, c := range tf {
			post, ok := ix.inv[t]
			if !ok {
				post = make(posting)
				ix.inv[t] = post
			}
			post[n.ID] = c
		}
	}

	ix.builtAt = time.Now()
	ix.N = len(ix.docTokens)

	// 保存索引到磁盘
	_ = saveIndexToDisk()

	return nil
}

// removeNoteFromIndex 从索引中移除指定笔记
// 注意：调用此函数前必须已持有写锁
func removeNoteFromIndex(noteID uint) {
	// 从docTokens中删除
	delete(ix.docTokens, noteID)

	// 从倒排索引中删除
	for term, post := range ix.inv {
		delete(post, noteID)
		if len(post) == 0 {
			delete(ix.inv, term)
		}
	}
}

// LoadIndexFromDisk 从磁盘加载索引
func LoadIndexFromDisk() error {
	cachePath := filepath.Join(indexCacheDir, indexCacheFile)
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		return nil // 文件不存在，返回nil（首次运行）
	}

	file, err := os.Open(cachePath)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := gob.NewDecoder(file)
	var savedIndex struct {
		Inv       map[string]posting
		DocTokens map[uint]int
		N         int
		BuiltAt   time.Time
	}

	if err := decoder.Decode(&savedIndex); err != nil {
		return err
	}

	ix.mu.Lock()
	defer ix.mu.Unlock()

	// 检查索引是否过期（超过1小时）
	if time.Since(savedIndex.BuiltAt) > time.Hour {
		// 索引过期，需要重建
		return nil
	}

	ix.inv = savedIndex.Inv
	ix.docTokens = savedIndex.DocTokens
	ix.N = savedIndex.N
	ix.builtAt = savedIndex.BuiltAt

	return nil
}

// saveIndexToDisk 保存索引到磁盘
func saveIndexToDisk() error {
	// 确保目录存在
	if err := os.MkdirAll(indexCacheDir, 0755); err != nil {
		return err
	}

	cachePath := filepath.Join(indexCacheDir, indexCacheFile)
	file, err := os.Create(cachePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := gob.NewEncoder(file)

	ix.mu.RLock()
	savedIndex := struct {
		Inv       map[string]posting
		DocTokens map[uint]int
		N         int
		BuiltAt   time.Time
	}{
		Inv:       ix.inv,
		DocTokens: ix.docTokens,
		N:         ix.N,
		BuiltAt:   ix.builtAt,
	}
	ix.mu.RUnlock()

	return encoder.Encode(savedIndex)
}

// EnsureIndexWithIncremental 带增量更新的索引确保
func EnsureIndexWithIncremental() error {
	// 尝试从磁盘加载
	if err := LoadIndexFromDisk(); err == nil && ix.N > 0 {
		// 加载成功，进行增量更新
		return IncrementalUpdate()
	}

	// 磁盘加载失败或首次运行，进行全量重建
	return rebuild()
}

