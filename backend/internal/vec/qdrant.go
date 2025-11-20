// backend/internal/vec/qdrant.go
package vec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"exobrain/backend/internal/config"
)

// SearchHit 表示一次向量检索命中的结果
type SearchHit struct {
	ID      uint           `json:"id"`
	Score   float64        `json:"score"`
	Payload map[string]any `json:"payload,omitempty"`
}

// QdrantClient Qdrant 客户端
type QdrantClient struct {
	baseURL     string
	collection  string
	apiKey      string
	client      *http.Client
	initialized bool
}

var qdrantClient *QdrantClient
var qdrantOnce sync.Once

// GetQdrantClient 获取 Qdrant 客户端（单例）
func GetQdrantClient(cfg *config.Config) *QdrantClient {
	qdrantOnce.Do(func() {
		if cfg.QdrantURL == "" {
			return
		}
		qdrantClient = &QdrantClient{
			baseURL:    strings.TrimRight(cfg.QdrantURL, "/"),
			collection: cfg.QdrantCollection,
			apiKey:     os.Getenv("QDRANT_API_KEY"),
			client: &http.Client{
				Timeout: 10 * time.Second,
			},
		}
	})
	return qdrantClient
}

// QdrantEnabled 判断是否配置了 Qdrant
func QdrantEnabled(cfg *config.Config) bool {
	return cfg.QdrantURL != "" && strings.TrimSpace(cfg.QdrantURL) != ""
}

// InitCollection 初始化集合（如果不存在则创建）
func (q *QdrantClient) InitCollection(ctx context.Context, dim int) error {
	if q == nil {
		return errors.New("qdrant client not initialized")
	}

	// 检查集合是否存在
	exists, err := q.CollectionExists(ctx)
	if err != nil {
		return fmt.Errorf("check collection exists: %w", err)
	}

	if exists {
		q.initialized = true
		return nil
	}

	// 创建集合
	createReq := map[string]any{
		"vectors": map[string]any{
			"size":     dim,
			"distance": "Cosine",
		},
		"optimizers_config": map[string]any{
			"default_segment_number": 2,
		},
		"replication_factor": 1,
	}

	reqBody, _ := json.Marshal(createReq)
	url := fmt.Sprintf("%s/collections/%s", q.baseURL, q.collection)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(reqBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if q.apiKey != "" {
		req.Header.Set("api-key", q.apiKey)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("create collection failed: %s, %v", resp.Status, errResp)
	}

	q.initialized = true
	return nil
}

// CollectionExists 检查集合是否存在
func (q *QdrantClient) CollectionExists(ctx context.Context) (bool, error) {
	if q == nil {
		return false, errors.New("qdrant client not initialized")
	}

	url := fmt.Sprintf("%s/collections/%s", q.baseURL, q.collection)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	if q.apiKey != "" {
		req.Header.Set("api-key", q.apiKey)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200, nil
}

// UpsertPoint 插入或更新向量点
func (q *QdrantClient) UpsertPoint(ctx context.Context, pointID uint, vector []float32, payload map[string]any) error {
	if q == nil {
		return errors.New("qdrant client not initialized")
	}

	// 确保集合已初始化
	if !q.initialized {
		if err := q.InitCollection(ctx, len(vector)); err != nil {
			return err
		}
	}

	// 转换 float32 到 float64（Qdrant API 需要）
	vec64 := make([]float64, len(vector))
	for i, v := range vector {
		vec64[i] = float64(v)
	}

	point := map[string]any{
		"id":      pointID,
		"vector":  vec64,
		"payload": payload,
	}

	upsertReq := map[string]any{
		"points": []map[string]any{point},
	}

	reqBody, _ := json.Marshal(upsertReq)
	url := fmt.Sprintf("%s/collections/%s/points", q.baseURL, q.collection)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(reqBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if q.apiKey != "" {
		req.Header.Set("api-key", q.apiKey)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("upsert point failed: %s, %v", resp.Status, errResp)
	}

	return nil
}

// BatchUpsertPoints 批量插入或更新向量点
func (q *QdrantClient) BatchUpsertPoints(ctx context.Context, points []Point) error {
	if q == nil {
		return errors.New("qdrant client not initialized")
	}

	if len(points) == 0 {
		return nil
	}

	// 确保集合已初始化（使用第一个向量的维度）
	if !q.initialized && len(points) > 0 {
		if err := q.InitCollection(ctx, len(points[0].Vector)); err != nil {
			return err
		}
	}

	// 转换点
	qdrantPoints := make([]map[string]any, 0, len(points))
	for _, p := range points {
		vec64 := make([]float64, len(p.Vector))
		for i, v := range p.Vector {
			vec64[i] = float64(v)
		}
		qdrantPoints = append(qdrantPoints, map[string]any{
			"id":      p.ID,
			"vector":  vec64,
			"payload": p.Payload,
		})
	}

	upsertReq := map[string]any{
		"points": qdrantPoints,
	}

	reqBody, _ := json.Marshal(upsertReq)
	url := fmt.Sprintf("%s/collections/%s/points", q.baseURL, q.collection)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(reqBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if q.apiKey != "" {
		req.Header.Set("api-key", q.apiKey)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("batch upsert failed: %s, %v", resp.Status, errResp)
	}

	return nil
}

// Point 向量点结构
type Point struct {
	ID      uint
	Vector  []float32
	Payload map[string]any
}

// SearchPoints 搜索向量点
func (q *QdrantClient) SearchPoints(ctx context.Context, queryVector []float32, limit int, filter map[string]any) ([]SearchHit, error) {
	if q == nil {
		return nil, errors.New("qdrant client not initialized")
	}

	if !q.initialized {
		// 如果集合不存在，返回空结果
		exists, _ := q.CollectionExists(ctx)
		if !exists {
			return []SearchHit{}, nil
		}
		q.initialized = true
	}

	// 转换 float32 到 float64
	vec64 := make([]float64, len(queryVector))
	for i, v := range queryVector {
		vec64[i] = float64(v)
	}

	searchReq := map[string]any{
		"vector":      vec64,
		"limit":       limit,
		"with_payload": true,
		"score_threshold": 0.0,
	}

	if filter != nil {
		searchReq["filter"] = filter
	}

	reqBody, _ := json.Marshal(searchReq)
	url := fmt.Sprintf("%s/collections/%s/points/search", q.baseURL, q.collection)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if q.apiKey != "" {
		req.Header.Set("api-key", q.apiKey)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("search failed: %s, %v", resp.Status, errResp)
	}

	var searchResp struct {
		Result []struct {
			ID      json.Number `json:"id"`
			Score   float64     `json:"score"`
			Payload map[string]any `json:"payload"`
		} `json:"result"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, err
	}

	hits := make([]SearchHit, 0, len(searchResp.Result))
	for _, r := range searchResp.Result {
		id, _ := r.ID.Int64()
		hits = append(hits, SearchHit{
			ID:      uint(id),
			Score:   r.Score,
			Payload: r.Payload,
		})
	}

	return hits, nil
}

// DeletePoint 删除向量点
func (q *QdrantClient) DeletePoint(ctx context.Context, pointID uint) error {
	if q == nil {
		return errors.New("qdrant client not initialized")
	}

	deleteReq := map[string]any{
		"points": []uint{pointID},
	}

	reqBody, _ := json.Marshal(deleteReq)
	url := fmt.Sprintf("%s/collections/%s/points/delete", q.baseURL, q.collection)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if q.apiKey != "" {
		req.Header.Set("api-key", q.apiKey)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("delete point failed: %s, %v", resp.Status, errResp)
	}

	return nil
}

// GetCollectionInfo 获取集合信息
func (q *QdrantClient) GetCollectionInfo(ctx context.Context) (map[string]any, error) {
	if q == nil {
		return nil, errors.New("qdrant client not initialized")
	}

	url := fmt.Sprintf("%s/collections/%s", q.baseURL, q.collection)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if q.apiKey != "" {
		req.Header.Set("api-key", q.apiKey)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("get collection info failed: %s", resp.Status)
	}

	var info map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	return info, nil
}

// SearchWithFallback 提供统一的检索入口：优先使用 Qdrant，否则回退到本地 TF-IDF
func SearchWithFallback(ctx context.Context, cfg *config.Config, query string, k int, embedder *Embedder) ([]SearchHit, error) {
	// 如果 Qdrant 已配置且可用，使用 Qdrant
	if QdrantEnabled(cfg) {
		client := GetQdrantClient(cfg)
		if client != nil {
			// 生成查询向量
			queryVector, err := embedder.EmbedText(ctx, query)
			if err == nil && len(queryVector) > 0 {
				hits, err := client.SearchPoints(ctx, queryVector, k, nil)
				if err == nil && len(hits) > 0 {
					return hits, nil
				}
			}
		}
	}

	// 回退到本地 TF-IDF
	ids := SearchTopK(query, k)
	hits := make([]SearchHit, 0, len(ids))
	for i, id := range ids {
		hits = append(hits, SearchHit{
			ID:    id,
			Score: float64(len(ids) - i),
		})
	}
	return hits, nil
}

// —— 小工具 —— //

func stringsTrim(s string) string {
	// 轻量实现，避免额外依赖
	i := 0
	j := len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n' || s[j-1] == '\r') {
		j--
	}
	return s[i:j]
}
