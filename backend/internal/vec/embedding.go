package vec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"exobrain/backend/internal/models"
	"net/http"
	"strings"
	"time"

	"exobrain/backend/internal/config"
)

type Embedder struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

// Init 用于在程序启动时预热/初始化向量或倒排索引（与 router.go 中的 vec.Init() 对应）
func Init() {
	_ = EnsureIndex() // 忽略错误，后续查询会再次触发
}

func NewEmbedder(cfg *config.Config) *Embedder {
	base := strings.TrimRight(cfg.EmbedBaseURL, "/")
	if base == "" {
		base = "https://api.openai.com"
	}
	return &Embedder{
		baseURL: base,
		apiKey:  cfg.EmbedAPIKey,
		model:   cfg.EmbedModel,
		client:  &http.Client{Timeout: 15 * time.Second},
	}
}

type embReq struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}
type embResp struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
}

func (e *Embedder) EmbedText(ctx context.Context, text string) ([]float32, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("empty text")
	}
	// OpenAI 兼容 /v1/embeddings
	u := e.baseURL + "/v1/embeddings"

	reqBody := embReq{Model: e.model, Input: []string{text}}
	b, _ := json.Marshal(reqBody)

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, errors.New("embedding http " + resp.Status)
	}
	var out embResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if len(out.Data) == 0 {
		return nil, errors.New("empty embedding result")
	}
	v64 := out.Data[0].Embedding
	v := make([]float32, 0, len(v64))
	for _, f := range v64 {
		v = append(v, float32(f))
	}
	return v, nil
}

// UpsertNoteEmbedding 兼容多种历史签名：
//   - UpsertNoteEmbedding(ctx, note models.Note)
//   - UpsertNoteEmbedding(ctx, id uint, text string)
//   - UpsertNoteEmbedding(note models.Note)
//   - UpsertNoteEmbedding(id uint, text string)
//
// 如果配置了 Qdrant，会将向量写入 Qdrant；否则标记本地索引需要重建。
func UpsertNoteEmbedding(args ...any) error {
	cfg := config.New()
	
	// 提取文本和ID
	text := extractEmbeddingText(args...)
	if text == "" {
		return nil
	}
	
	var docID uint
	var docKind string
	for _, a := range args {
		switch v := a.(type) {
		case models.Note:
			docID = v.ID
			docKind = "note"
		case *models.Note:
			if v != nil {
				docID = v.ID
				docKind = "note"
			}
		case uint:
			docID = v
			docKind = "note"
		case int:
			docID = uint(v)
			docKind = "note"
		}
	}
	
	if docID == 0 {
		return nil
	}
	
	// 如果 Qdrant 已配置，使用 Qdrant
	if QdrantEnabled(cfg) && cfg.EmbedEnabled {
		client := GetQdrantClient(cfg)
		if client != nil {
			embedder := NewEmbedder(cfg)
			ctx := context.Background()
			
			// 尝试从参数中获取 context
			for _, a := range args {
				if c, ok := a.(context.Context); ok {
					ctx = c
					break
				}
			}
			
			// 生成向量
			vector, err := embedder.EmbedText(ctx, text)
			if err == nil && len(vector) > 0 {
				// 构建 payload
				payload := map[string]any{
					"kind": docKind,
					"text": text,
				}
				
				// 如果是 Note，添加更多信息
				for _, a := range args {
					switch v := a.(type) {
					case models.Note:
						payload["title"] = v.Title
						payload["source"] = v.Source
						if v.CreatedAt.Unix() > 0 {
							payload["created_at"] = v.CreatedAt.Unix()
						}
					case *models.Note:
						if v != nil {
							payload["title"] = v.Title
							payload["source"] = v.Source
							if v.CreatedAt.Unix() > 0 {
								payload["created_at"] = v.CreatedAt.Unix()
							}
						}
					}
				}
				
				// 写入 Qdrant
				if err := client.UpsertPoint(ctx, docID, vector, payload); err != nil {
					// 记录错误但不中断流程
					_ = err
				}
				return nil
			}
		}
	}
	
	// 回退：标记本地索引需要重建
	ix.mu.Lock()
	ix.builtAt = time.Time{}
	ix.mu.Unlock()
	return nil
}

func extractEmbeddingText(args ...any) string {
	var text string
	for _, a := range args {
		switch v := a.(type) {
		case models.Note:
			text = strings.TrimSpace(v.Title + " " + v.Raw)
		case *models.Note:
			if v != nil {
				text = strings.TrimSpace(v.Title + " " + v.Raw)
			}
		case string:
			if s := strings.TrimSpace(v); s != "" {
				text = s
			}
		case context.Context:
			// 忽略
		case uint, int, uint64, int64:
			// 忽略 id
		}
	}
	return text
}
