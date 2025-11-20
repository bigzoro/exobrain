package api

import (
	"strconv"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/vec"

	"github.com/gin-gonic/gin"
)

// 向量数据库管理 API
func mountVector(g *gin.RouterGroup, cfg *config.Config) {
	// 获取集合信息
	g.GET("/vector/info", func(c *gin.Context) {
		if !vec.QdrantEnabled(cfg) {
			c.JSON(200, resp.OK(gin.H{
				"enabled": false,
				"message": "Qdrant not configured",
			}))
			return
		}

		client := vec.GetQdrantClient(cfg)
		if client == nil {
			c.JSON(500, resp.ERR("failed to get qdrant client"))
			return
		}

		info, err := client.GetCollectionInfo(c.Request.Context())
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(gin.H{
			"enabled": true,
			"info":    info,
		}))
	})

	// 重新索引笔记（批量生成向量并写入 Qdrant）
	g.POST("/vector/reindex", func(c *gin.Context) {
		if !vec.QdrantEnabled(cfg) || !cfg.EmbedEnabled {
			c.JSON(400, resp.ERR("Qdrant or embedding not enabled"))
			return
		}

		limitStr := c.Query("limit")
		limit := 100
		if limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
				limit = l
			}
		}

		// 获取笔记
		var notes []models.Note
		if err := db.DB().Order("updated_at DESC").Limit(limit).Find(&notes).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		client := vec.GetQdrantClient(cfg)
		embedder := vec.NewEmbedder(cfg)
		ctx := c.Request.Context()

		success := 0
		failed := 0

		// 批量处理
		batchSize := 10
		for i := 0; i < len(notes); i += batchSize {
			end := i + batchSize
			if end > len(notes) {
				end = len(notes)
			}

			points := make([]vec.Point, 0, end-i)
			for j := i; j < end; j++ {
				note := notes[j]
				text := note.Title + " " + note.Raw
				if text == "" {
					continue
				}

				vector, err := embedder.EmbedText(ctx, text)
				if err != nil {
					failed++
					continue
				}

				payload := map[string]any{
					"kind":    "note",
					"title":   note.Title,
					"text":    text,
					"source":  note.Source,
					"created_at": note.CreatedAt.Unix(),
				}

				points = append(points, vec.Point{
					ID:      note.ID,
					Vector:  vector,
					Payload: payload,
				})
			}

			if len(points) > 0 {
				if err := client.BatchUpsertPoints(ctx, points); err != nil {
					failed += len(points)
				} else {
					success += len(points)
				}
			}
		}

		c.JSON(200, resp.OK(gin.H{
			"total":   len(notes),
			"success": success,
			"failed":  failed,
		}))
	})

	// 删除向量点
	g.DELETE("/vector/points/:id", func(c *gin.Context) {
		if !vec.QdrantEnabled(cfg) {
			c.JSON(400, resp.ERR("Qdrant not enabled"))
			return
		}

		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			c.JSON(400, resp.ERR("invalid id"))
			return
		}

		client := vec.GetQdrantClient(cfg)
		if err := client.DeletePoint(c.Request.Context(), uint(id)); err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(gin.H{"deleted": true}))
	})

	// 测试向量搜索
	g.GET("/vector/search", func(c *gin.Context) {
		query := c.Query("q")
		if query == "" {
			c.JSON(400, resp.ERR("query is required"))
			return
		}

		limitStr := c.Query("limit")
		limit := 10
		if limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
				limit = l
			}
		}

		if !vec.QdrantEnabled(cfg) || !cfg.EmbedEnabled {
			c.JSON(400, resp.ERR("Qdrant or embedding not enabled"))
			return
		}

		embedder := vec.NewEmbedder(cfg)
		hits, err := vec.SearchWithFallback(c.Request.Context(), cfg, query, limit, embedder)
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(gin.H{
			"query": query,
			"hits":  hits,
			"count": len(hits),
		}))
	})
}

