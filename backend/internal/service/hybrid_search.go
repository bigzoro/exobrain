package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/vec"
)

// —— 入参与返回 —— //

type HybridParams struct {
	Query        string
	TopK         int
	Alpha        float64 // BM25 权重
	Beta         float64 // 向量相似度权重
	Gamma        float64 // 时间衰减权重
	HalfLifeDays float64 // 时间半衰期（天）
}

type HybridContext struct {
	ID           uint      `json:"id"`
	Kind         string    `json:"kind"`
	Title        string    `json:"title"`
	Snippet      string    `json:"snippet"`
	Score        float64   `json:"score"`
	ScoreBM25    float64   `json:"score_bm25"`
	ScoreVector  float64   `json:"score_vector"`
	ScoreRecency float64   `json:"score_recency"`
	CreatedAt    time.Time `json:"created_at"`
	Source       string    `json:"source"`
}

// 将候选的行统一映射为 kiDoc，Text 为可检索文本（对应 KnowledgeItem.text 字段）。
type kiDoc struct {
	ID        uint      `gorm:"column:id"`
	Kind      string    `gorm:"column:kind"`
	Title     string    `gorm:"column:title"`
	Text      string    `gorm:"column:text"` // 由 SQL 中 COALESCE(...) AS text 得到
	CreatedAt time.Time `gorm:"column:created_at"`
	EmbJSON   []byte    `gorm:"column:embedding"` // JSON 数组
}

// 提升为包级类型，供排序函数使用，避免匿名结构体类型不相等问题
type scored struct {
	doc kiDoc
	hy  HybridContext
}

// —— 主函数：混合检索 —— //

func HybridSearchKnowledge(ctx context.Context, p HybridParams) ([]HybridContext, error) {
	q := strings.TrimSpace(p.Query)
	if q == "" {
		return nil, errors.New("empty query")
	}
	if p.TopK <= 0 || p.TopK > 50 {
		p.TopK = 20
	}
	if p.Alpha == 0 && p.Beta == 0 && p.Gamma == 0 {
		p.Alpha, p.Beta, p.Gamma = 0.5, 0.4, 0.1
	}
	if p.HalfLifeDays <= 0 {
		p.HalfLifeDays = 30
	}

	// 1) 候选（≤200）
	cands, err := fetchKICandidates(q, 200)
	if err != nil {
		return nil, err
	}
	if len(cands) == 0 {
		return []HybridContext{}, nil
	}

	// 2) BM25（候选集内）
	toks := tokenizeQuery(q)
	bm, maxBM := bm25OverKIs(toks, cands)

	// 3) 向量（可选）- 优先使用 Qdrant，否则使用本地向量
	cfg := config.New()
	useVec := cfg.EmbedEnabled && strings.TrimSpace(cfg.EmbedModel) != ""
	useQdrant := vec.QdrantEnabled(cfg) && useVec

	var qvec []float32
	var vecScore map[uint]float64
	var maxVec float64

	if useQdrant {
		// 使用 Qdrant 进行向量搜索
		emb := vec.NewEmbedder(cfg)
		if v, err := emb.EmbedText(ctx, q); err == nil && len(v) > 0 {
			qvec = v
			client := vec.GetQdrantClient(cfg)
			if client != nil {
				// 从 Qdrant 搜索
				hits, err := client.SearchPoints(ctx, v, p.TopK*2, nil)
				if err == nil && len(hits) > 0 {
					// 构建向量得分映射
					vecScore = make(map[uint]float64)
					for _, hit := range hits {
						vecScore[hit.ID] = hit.Score
						if hit.Score > maxVec {
							maxVec = hit.Score
						}
					}
					useVec = true
				}
			}
		}
	}

	// 如果 Qdrant 搜索失败或未启用，使用本地向量计算
	if !useVec || len(vecScore) == 0 {
		if useVec && len(qvec) == 0 {
			emb := vec.NewEmbedder(cfg)
			if v, err := emb.EmbedText(ctx, q); err == nil && len(v) > 0 {
				qvec = v
			} else {
				useVec = false
			}
		}
		if useVec {
			vecScore, maxVec = cosineForKIs(qvec, cands, true)
		} else {
			vecScore = make(map[uint]float64)
		}
	}

	// 4) 时间衰减
	now := time.Now()
	recScore, maxRec := recencyForKIs(cands, now, p.HalfLifeDays)

	// 5) 归一化 + 混合
	out := make([]scored, 0, len(cands))
	for _, d := range cands {
		bmN := norm(bm[d.ID], maxBM)
		vecN := norm(vecScore[d.ID], maxVec)
		recN := norm(recScore[d.ID], maxRec)
		total := p.Alpha*bmN + p.Beta*vecN + p.Gamma*recN

		out = append(out, scored{
			doc: d,
			hy: HybridContext{
				ID:           d.ID,
				Kind:         d.Kind,
				Title:        d.Title,
				Snippet:      makeSnippet(d.Text, toks, 80),
				Score:        total,
				ScoreBM25:    bmN,
				ScoreVector:  vecN,
				ScoreRecency: recN,
				CreatedAt:    d.CreatedAt,
				Source:       "knowledge_items",
			},
		})
	}

	// 排序：分数优先，其次时间新
	sortByScoreThenTime(out)

	// TopK
	if len(out) > p.TopK {
		out = out[:p.TopK]
	}
	res := make([]HybridContext, 0, len(out))
	for _, it := range out {
		res = append(res, it.hy)
	}
	return res, nil
}

// —— 候选抓取（避免列名不一致） —— //

func fetchKICandidates(q string, limit int) ([]kiDoc, error) {
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	var rows []kiDoc
	like := "%" + q + "%"

	// 使用正确的字段名 text（KnowledgeItem 模型中的字段名）
	err := db.DB().
		Table("knowledge_items").
		Select("id, kind, title, created_at, embedding, COALESCE(text, '') AS text").
		Where("title LIKE ? OR text LIKE ?", like, like).
		Order("created_at DESC").
		Limit(limit).
		Scan(&rows).Error

	if err != nil {
		return nil, err
	}
	return rows, nil
}

// —— BM25 —— //

func tokenizeQuery(q string) []string {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	// 含中日韩字符则逐字；否则按空白
	hasCJK := false
	for _, r := range q {
		if r >= 0x4E00 && r <= 0x9FFF {
			hasCJK = true
			break
		}
	}
	if hasCJK {
		out := make([]string, 0, len(q))
		for _, r := range q {
			if s := strings.TrimSpace(string(r)); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return strings.Fields(strings.ToLower(q))
}

func bm25OverKIs(tokens []string, docs []kiDoc) (map[uint]float64, float64) {
	if len(tokens) == 0 || len(docs) == 0 {
		return map[uint]float64{}, 0
	}
	N := float64(len(docs))

	type stat struct {
		L  int
		TF map[string]int
	}
	stats := make([]stat, len(docs))
	avgL := 0.0

	for i, d := range docs {
		txt := strings.ToLower(strings.TrimSpace(d.Title + " " + d.Text))
		tf := map[string]int{}
		L := 0

		hasCJK := false
		for _, r := range txt {
			if r >= 0x4E00 && r <= 0x9FFF {
				hasCJK = true
				break
			}
		}
		if hasCJK {
			for _, r := range txt {
				s := strings.TrimSpace(string(r))
				if s == "" {
					continue
				}
				L++
				tf[s]++
			}
		} else {
			for _, p := range strings.Fields(txt) {
				if p == "" {
					continue
				}
				L++
				tf[p]++
			}
		}
		stats[i] = stat{L: L, TF: tf}
		avgL += float64(L)
	}
	avgL /= N

	df := map[string]int{}
	for _, tok := range tokens {
		for _, st := range stats {
			if st.TF[tok] > 0 {
				df[tok]++
			}
		}
	}

	const k1 = 1.5
	const b = 0.75
	score := map[uint]float64{}
	maxBM := 0.0

	for i, d := range docs {
		sum := 0.0
		for _, tok := range tokens {
			tf := float64(stats[i].TF[tok])
			if tf <= 0 {
				continue
			}
			dfi := float64(df[tok])
			if dfi <= 0 {
				continue
			}
			idf := math.Log((N-dfi+0.5)/(dfi+0.5) + 1)
			lenD := float64(stats[i].L)
			part := idf * (tf * (k1 + 1)) / (tf + k1*(1-b+b*lenD/avgL))
			sum += part
		}
		score[d.ID] = sum
		if sum > maxBM {
			maxBM = sum
		}
	}
	return score, maxBM
}

// —— 时间衰减 —— //

func recencyForKIs(docs []kiDoc, now time.Time, halfLife float64) (map[uint]float64, float64) {
	if halfLife <= 0 {
		halfLife = 30
	}
	m := make(map[uint]float64, len(docs))
	max := 0.0
	for _, d := range docs {
		ageDays := now.Sub(d.CreatedAt).Hours() / 24.0
		if ageDays < 0 {
			ageDays = 0
		}
		r := math.Exp(-math.Ln2 * (ageDays / halfLife))
		m[d.ID] = r
		if r > max {
			max = r
		}
	}
	return m, max
}

// —— 向量相似 —— //

func cosineForKIs(qvec []float32, docs []kiDoc, enabled bool) (map[uint]float64, float64) {
	m := make(map[uint]float64, len(docs))
	if !enabled || len(qvec) == 0 {
		return m, 0
	}
	max := 0.0
	for _, d := range docs {
		if len(d.EmbJSON) == 0 {
			continue
		}
		var f64 []float64
		if err := json.Unmarshal(d.EmbJSON, &f64); err != nil || len(f64) == 0 {
			continue
		}
		v := make([]float32, len(f64))
		for i, x := range f64 {
			v[i] = float32(x)
		}
		s := cosine(qvec, v)
		m[d.ID] = s
		if s > max {
			max = s
		}
	}
	return m, max
}

func cosine(a, b []float32) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		ai := float64(a[i])
		bi := float64(b[i])
		dot += ai * bi
		na += ai * ai
		nb += bi * bi
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// —— 工具 —— //

func norm(x, max float64) float64 {
	if max <= 0 {
		return 0
	}
	return x / max
}

func makeSnippet(s string, toks []string, span int) string {
	if s == "" {
		return ""
	}
	lc := strings.ToLower(s)
	pos := -1
	for _, t := range toks {
		if t == "" {
			continue
		}
		i := strings.Index(lc, strings.ToLower(t))
		if i >= 0 && (pos == -1 || i < pos) {
			pos = i
		}
	}
	if pos == -1 {
		if len(s) <= 2*span {
			return s
		}
		return s[:2*span] + "…"
	}
	start := pos - span
	if start < 0 {
		start = 0
	}
	end := pos + span
	if end > len(s) {
		end = len(s)
	}
	snip := s[start:end]
	if start > 0 {
		snip = "…" + snip
	}
	if end < len(s) {
		snip = snip + "…"
	}
	return snip
}

// 现在签名接收 []scored，与调用方一致，不再报“不同匿名结构体类型不相等”
func sortByScoreThenTime(out []scored) {
	for i := 0; i < len(out)-1; i++ {
		for j := i + 1; j < len(out); j++ {
			swap := false
			if out[i].hy.Score < out[j].hy.Score {
				swap = true
			} else if out[i].hy.Score == out[j].hy.Score &&
				out[i].hy.CreatedAt.Before(out[j].hy.CreatedAt) {
				swap = true
			}
			if swap {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
}
