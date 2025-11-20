package api

import (
	"strings"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func mountReview(g *gin.RouterGroup) {
	// 卡片管理
	g.POST("/review/cards", createCard)
	g.GET("/review/cards", listCards)
	g.GET("/review/cards/:id", getCard)
	g.PATCH("/review/cards/:id", updateCard)
	g.DELETE("/review/cards/:id", deleteCard)

	// 复习操作
	g.GET("/review/due", getDueCards)
	g.POST("/review/submit", submitReview)
	g.POST("/review/session/start", startSession)
	g.POST("/review/session/:id/end", endSession)

	// 统计
	g.GET("/review/stats", getStats)
	g.GET("/review/cards/:id/history", getCardHistory)

	// 自动生成
	g.POST("/review/cards/from-note/:note_id", generateCardsFromNote)
}

// 创建卡片
type createCardReq struct {
	Title      string  `json:"title" binding:"required"`
	Front      string  `json:"front" binding:"required"`
	Back       string  `json:"back" binding:"required"`
	SourceType string  `json:"source_type"` // note/knowledge/custom
	SourceID   *uint   `json:"source_id"`
}

func createCard(c *gin.Context) {
	var req createCardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	sourceType := strings.TrimSpace(req.SourceType)
	if sourceType == "" {
		sourceType = "custom"
	}

	card, err := service.CreateReviewCard(req.Title, req.Front, req.Back, sourceType, req.SourceID)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(card))
}

// 列表卡片
func listCards(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	if status == "" {
		status = "active"
	}

	limit := parseIntDefault(c.Query("limit"), 50)
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	q := db.DB().Model(&models.ReviewCard{})
	if status != "all" {
		q = q.Where("status = ?", status)
	}

	// 排序
	orderBy := strings.TrimSpace(c.Query("order_by"))
	if orderBy == "next_review" {
		q = q.Order("next_review_at ASC")
	} else if orderBy == "mastery" {
		q = q.Order("mastery_level DESC")
	} else {
		q = q.Order("created_at DESC")
	}

	var cards []models.ReviewCard
	if err := q.Limit(limit).Find(&cards).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(cards))
}

// 获取单个卡片
func getCard(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id == 0 {
		c.JSON(400, resp.ERR("invalid id"))
		return
	}

	var card models.ReviewCard
	if err := db.DB().First(&card, id).Error; err != nil {
		c.JSON(404, resp.ERR("not found"))
		return
	}

	c.JSON(200, resp.OK(card))
}

// 更新卡片
type updateCardReq struct {
	Title  *string `json:"title"`
	Front  *string `json:"front"`
	Back   *string `json:"back"`
	Status *string `json:"status"`
}

func updateCard(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id == 0 {
		c.JSON(400, resp.ERR("invalid id"))
		return
	}

	var req updateCardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	var card models.ReviewCard
	if err := db.DB().First(&card, id).Error; err != nil {
		c.JSON(404, resp.ERR("not found"))
		return
	}

	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = strings.TrimSpace(*req.Title)
	}
	if req.Front != nil {
		updates["front"] = strings.TrimSpace(*req.Front)
	}
	if req.Back != nil {
		updates["back"] = strings.TrimSpace(*req.Back)
	}
	if req.Status != nil {
		status := strings.TrimSpace(*req.Status)
		if status == "active" || status == "archived" || status == "suspended" {
			updates["status"] = status
		}
	}

	if len(updates) > 0 {
		if err := db.DB().Model(&card).Updates(updates).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
	}

	c.JSON(200, resp.OK(card))
}

// 删除卡片
func deleteCard(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id == 0 {
		c.JSON(400, resp.ERR("invalid id"))
		return
	}

	if err := db.DB().Delete(&models.ReviewCard{}, id).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(gin.H{"deleted": true}))
}

// 获取待复习卡片
func getDueCards(c *gin.Context) {
	limit := parseIntDefault(c.Query("limit"), 20)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	cards, err := service.GetDueCards(limit)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(cards))
}

// 提交复习结果
type submitReviewReq struct {
	CardID    uint  `json:"card_id" binding:"required"`
	Quality   int   `json:"quality" binding:"required"` // 0-5
	SessionID *uint `json:"session_id"`
}

func submitReview(c *gin.Context) {
	var req submitReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	if req.Quality < 0 || req.Quality > 5 {
		c.JSON(400, resp.ERR("quality must be between 0 and 5"))
		return
	}

	if err := service.SubmitReview(req.CardID, req.Quality, req.SessionID); err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	// 返回更新后的卡片
	var card models.ReviewCard
	db.DB().First(&card, req.CardID)

	c.JSON(200, resp.OK(card))
}

// 开始复习会话
func startSession(c *gin.Context) {
	session, err := service.CreateReviewSession()
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(session))
}

// 结束复习会话
type endSessionReq struct {
	TotalCards    int `json:"total_cards"`
	ReviewedCards int `json:"reviewed_cards"`
	NewCards      int `json:"new_cards"`
	ReviewCards   int `json:"review_cards"`
}

func endSession(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id == 0 {
		c.JSON(400, resp.ERR("invalid id"))
		return
	}

	var req endSessionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	if err := service.EndReviewSession(uint(id), req.TotalCards, req.ReviewedCards, req.NewCards, req.ReviewCards); err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(gin.H{"ended": true}))
}

// 获取统计信息
func getStats(c *gin.Context) {
	stats, err := service.GetReviewStats()
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(stats))
}

// 获取卡片复习历史
func getCardHistory(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id == 0 {
		c.JSON(400, resp.ERR("invalid id"))
		return
	}

	limit := parseIntDefault(c.Query("limit"), 20)
	history, err := service.GetCardReviewHistory(uint(id), limit)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(history))
}

// 从笔记生成卡片
func generateCardsFromNote(c *gin.Context) {
	noteID := parseIntDefault(c.Param("note_id"), 0)
	if noteID == 0 {
		c.JSON(400, resp.ERR("invalid note_id"))
		return
	}

	cards, err := service.GenerateCardsFromNote(uint(noteID))
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(cards))
}

