package api

import (
	"strconv"

	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func mountKnowledgeHybrid(r *gin.RouterGroup) {
	r.GET("/knowledge/hybrid_search", func(c *gin.Context) {
		q := c.Query("q")
		if q == "" {
			c.JSON(400, resp.ERR("missing q"))
			return
		}

		// —— 带默认值的解析（不依赖你项目里的 mustAtoi/mustAtof）——
		topK := 20
		if v, err := strconv.Atoi(c.DefaultQuery("k", "20")); err == nil && v > 0 && v <= 50 {
			topK = v
		}

		alpha := 0.5
		if v, err := strconv.ParseFloat(c.DefaultQuery("alpha", "0.5"), 64); err == nil {
			alpha = v
		}

		beta := 0.4
		if v, err := strconv.ParseFloat(c.DefaultQuery("beta", "0.4"), 64); err == nil {
			beta = v
		}

		gamma := 0.1
		if v, err := strconv.ParseFloat(c.DefaultQuery("gamma", "0.1"), 64); err == nil {
			gamma = v
		}

		half := 30.0
		if v, err := strconv.ParseFloat(c.DefaultQuery("half_life", "30"), 64); err == nil {
			half = v
		}

		res, err := service.HybridSearchKnowledge(
			c.Request.Context(),
			service.HybridParams{
				Query:        q,
				TopK:         topK,
				Alpha:        alpha,
				Beta:         beta,
				Gamma:        gamma,
				HalfLifeDays: half,
			},
		)
		if err != nil {
			// 与现有风格一致：ok=true，返回空数组
			c.JSON(200, resp.OK(gin.H{"contexts": []any{}}))
			return
		}
		c.JSON(200, resp.OK(gin.H{"contexts": res}))
	})
}
