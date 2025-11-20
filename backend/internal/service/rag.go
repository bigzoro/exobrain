// internal/service/rag.go
package service

import (
	"context"
	"time"
)

// RAGQuery 描述一次 RAG 检索请求（也用于 /api/rag/query 的入参）
type RAGQuery struct {
	Query string `json:"query"` // 必填：用户问题 / 检索 query
	TopK  int    `json:"top_k"` // 召回条数，<=0 或过大时会兜底
	// 后面如果需要，可以这里再加 kinds / sources / time range 之类的过滤条件
}

// RAGChunk 是对上层暴露的“检索结果 chunk”
type RAGChunk struct {
	ID        uint      `json:"id"`         // 对应 KnowledgeItem.ID（如果 HybridContext 没这个字段，你可以删掉或改名）
	Kind      string    `json:"kind"`       // note/chat/ocr/...（需和 HybridContext 对齐）
	Title     string    `json:"title"`      // 标题（可以为空）
	Snippet   string    `json:"snippet"`    // 用于展示/拼 prompt 的摘要片段
	Content   string    `json:"content"`    // 完整内容（目前先直接等于 Snippet，有需要再扩展）
	Score     float64   `json:"score"`      // 综合得分（BM25+向量+时间衰减）
	CreatedAt time.Time `json:"created_at"` // 创建时间
	Source    string    `json:"source"`     // 来源：wechat/meeting/ocr/web/...（需和 HybridContext 对齐）
}

// RAGRetrieve 是统一的 RAG 检索入口
// 目前内部直接调用 HybridSearchKnowledge，把返回的 HybridContext 映射为 RAGChunk
func RAGRetrieve(ctx context.Context, q RAGQuery) ([]RAGChunk, error) {
	topK := q.TopK
	if topK <= 0 || topK > 50 {
		topK = 8
	}

	// 注意：HybridParams 结构以你实际文件为准，这里只设置最基础的字段
	params := HybridParams{
		Query: q.Query,
		TopK:  topK,
	}

	hcs, err := HybridSearchKnowledge(ctx, params)
	if err != nil {
		return nil, err
	}

	out := make([]RAGChunk, 0, len(hcs))
	for _, hc := range hcs {
		chunk := RAGChunk{
			// 下面这些字段名，需要和你实际的 HybridContext 结构对齐：
			// 如果你的 HybridContext 叫 ID/Kind/Title/Snippet/Score/CreatedAt/Source 就可以直接用；
			// 如果叫 KiID / DocType / etc，请自行改一下字段名。
			ID:        hc.ID,
			Kind:      hc.Kind,
			Title:     hc.Title,
			Snippet:   hc.Snippet,
			Content:   hc.Snippet, // 目前先直接用 Snippet，当以后需要更长内容再扩展
			Score:     hc.Score,
			CreatedAt: hc.CreatedAt,
			Source:    hc.Source,
		}
		out = append(out, chunk)
	}

	return out, nil
}
