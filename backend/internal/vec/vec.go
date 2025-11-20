package vec

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

type posting = map[uint]int // docID -> tf

type index struct {
	mu        sync.RWMutex
	builtAt   time.Time
	N         int                // 文档数
	inv       map[string]posting // 倒排：term -> (docID->tf)
	docTokens map[uint]int       // 文档长度（token 计数）
}

var ix = &index{
	inv:       make(map[string]posting),
	docTokens: make(map[uint]int),
}

// EnsureIndex 构建/刷新索引（若 60s 内已构建则复用）
// 优先使用增量更新，失败时回退到全量重建
func EnsureIndex() error {
	ix.mu.RLock()
	fresh := time.Since(ix.builtAt) < 60*time.Second && ix.N > 0
	ix.mu.RUnlock()
	if fresh {
		return nil
	}
	
	// 尝试增量更新
	if err := EnsureIndexWithIncremental(); err == nil {
		return nil
	}
	
	// 增量更新失败，进行全量重建
	return rebuild()
}

// SearchTopK 基于简单 TF-IDF 的 Top-K 检索；若索引为空则返回空切片（上层会回退到 SQL LIKE）
func SearchTopK(q string, k int) []uint {
	if k <= 0 {
		k = 8
	}
	_ = EnsureIndex() // 尽量保证可用；出错也无妨

	terms := tokenize(q)
	if len(terms) == 0 {
		return nil
	}

	ix.mu.RLock()
	defer ix.mu.RUnlock()

	if ix.N == 0 || len(ix.inv) == 0 {
		return nil
	}

	scores := make(map[uint]float64, 64)
	for _, t := range terms {
		post, ok := ix.inv[t]
		if !ok {
			continue
		}
		df := float64(len(post))
		idf := math.Log(1.0 + float64(ix.N)/(1.0+df))
		for docID, tf := range post {
			// 朴素 tf-idf，可加入长度归一化；这里简单起见直接累加
			scores[docID] += float64(tf) * idf
		}
	}

	if len(scores) == 0 {
		return nil
	}

	type pair struct {
		id    uint
		score float64
	}
	arr := make([]pair, 0, len(scores))
	for id, sc := range scores {
		arr = append(arr, pair{id, sc})
	}
	sort.Slice(arr, func(i, j int) bool {
		if arr[i].score == arr[j].score {
			return arr[i].id < arr[j].id
		}
		return arr[i].score > arr[j].score
	})

	if len(arr) > k {
		arr = arr[:k]
	}
	out := make([]uint, 0, len(arr))
	for _, p := range arr {
		out = append(out, p.id)
	}
	return out
}

// ------------- 内部：索引重建 & 分词 -------------

func rebuild() error {
	var notes []models.Note
	if err := db.DB().Model(&models.Note{}).
		Select("id, title, raw").
		Order("id DESC").
		Find(&notes).Error; err != nil {
		return err
	}

	newInv := make(map[string]posting, 8192)
	newDocTokens := make(map[uint]int, len(notes))

	for _, n := range notes {
		text := strings.TrimSpace(n.Title + " " + n.Raw)
		toks := tokenize(text)
		if len(toks) == 0 {
			continue
		}
		newDocTokens[n.ID] = len(toks)
		// 词频
		tf := map[string]int{}
		for _, t := range toks {
			tf[t]++
		}
		for t, c := range tf {
			post, ok := newInv[t]
			if !ok {
				post = make(posting)
				newInv[t] = post
			}
			post[n.ID] = c
		}
	}

	ix.mu.Lock()
	ix.inv = newInv
	ix.docTokens = newDocTokens
	ix.N = len(newDocTokens)
	ix.builtAt = time.Now()
	ix.mu.Unlock()
	
	// 保存索引到磁盘
	_ = saveIndexToDisk()
	
	return nil
}

// tokenize：中英文混合轻量分词
// - 英文/数字：按连续串归一为小写 token
// - 中文：对连续汉字做 2-gram；长度为1则保留单字
func tokenize(s string) []string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return nil
	}
	var toks []string
	runes := []rune(s)
	i := 0
	for i < len(runes) {
		r := runes[i]
		// 英文/数字串
		if isAsciiLetterNum(r) {
			j := i + 1
			for j < len(runes) && isAsciiLetterNum(runes[j]) {
				j++
			}
			w := strings.TrimSpace(string(runes[i:j]))
			w = strings.Trim(w, "_-.,:;!?'\"()[]{}|/\\+@#*$%^&`~")
			if len(w) >= 2 {
				toks = append(toks, w)
			}
			i = j
			continue
		}
		// 中文串 → bigram
		if unicode.Is(unicode.Han, r) {
			j := i + 1
			for j < len(runes) && unicode.Is(unicode.Han, runes[j]) {
				j++
			}
			segment := runes[i:j]
			if len(segment) == 1 {
				toks = append(toks, string(segment))
			} else {
				for k := 0; k < len(segment)-1; k++ {
					toks = append(toks, string(segment[k:k+2]))
				}
			}
			i = j
			continue
		}
		// 其他字符跳过
		i++
	}
	return dedupKeepOrder(toks)
}

func isAsciiLetterNum(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= '0' && r <= '9')
}

func dedupKeepOrder(xs []string) []string {
	seen := make(map[string]struct{}, len(xs))
	out := xs[:0]
	for _, x := range xs {
		if x == "" {
			continue
		}
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	return out
}
