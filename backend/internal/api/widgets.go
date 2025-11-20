package api

import (
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"time"

	"github.com/gin-gonic/gin"
)

// 挂载小组件相关路由
func mountWidgets(g *gin.RouterGroup) {
	g.GET("/widgets/:type", AuthMiddleware(), handleGetWidgetData)
}

// 获取小组件数据
func handleGetWidgetData(c *gin.Context) {
	widgetType := c.Param("type")
	userID := c.GetUint("user_id")

	switch widgetType {
	case "today_tasks":
		handleTodayTasksWidget(c, userID)
	case "knowledge_card":
		handleKnowledgeCardWidget(c, userID)
	case "contacts":
		handleContactsWidget(c, userID)
	case "stats":
		handleStatsWidget(c, userID)
	default:
		c.JSON(400, resp.ERR("invalid widget type"))
	}
}

// 今日待办小组件
func handleTodayTasksWidget(c *gin.Context, userID uint) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayEnd := today.Add(24 * time.Hour)

	var reminders []models.Reminder
	if err := db.DB().
		Where("user_id = ? AND status = ? AND when_at >= ? AND when_at < ?", userID, "pending", today, todayEnd).
		Order("when_at ASC").
		Limit(5).
		Find(&reminders).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	items := make([]gin.H, 0, len(reminders))
	for _, r := range reminders {
		items = append(items, gin.H{
			"id":   r.ID,
			"text": r.Text,
			"time": r.WhenAt.Format(time.RFC3339),
		})
	}

	c.JSON(200, resp.OK(gin.H{
		"type":      "today_tasks",
		"title":     "今日待办",
		"content": gin.H{
			"count": len(reminders),
			"items": items,
		},
		"updated_at": time.Now().Format(time.RFC3339),
	}))
}

// 知识卡片小组件
func handleKnowledgeCardWidget(c *gin.Context, userID uint) {
	// 获取需要复习的知识卡片
	// ReviewCard通过SourceID关联到Note，Note有user_id
	var cards []models.ReviewCard
	query := db.DB().
		Joins("LEFT JOIN notes ON review_cards.source_type = 'note' AND review_cards.source_id = notes.id").
		Where("review_cards.status = ? AND review_cards.next_review_at <= ?", "active", time.Now()).
		Where("(review_cards.source_type != 'note' OR notes.user_id = ?)", userID).
		Order("review_cards.next_review_at ASC").
		Limit(1)
	
	if err := query.Find(&cards).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	if len(cards) == 0 {
		c.JSON(200, resp.OK(gin.H{
			"type":      "knowledge_card",
			"title":     "知识复习",
			"content": gin.H{
				"message": "暂无需要复习的内容",
			},
			"updated_at": time.Now().Format(time.RFC3339),
		}))
		return
	}

	card := cards[0]
	c.JSON(200, resp.OK(gin.H{
		"type":  "knowledge_card",
		"title": "知识复习",
		"content": gin.H{
			"question":    card.Front,
			"answer":      card.Back,
			"next_review": card.NextReviewAt.Format(time.RFC3339),
		},
		"updated_at": time.Now().Format(time.RFC3339),
	}))
}

// 联系人小组件
func handleContactsWidget(c *gin.Context, userID uint) {
	// Person模型没有user_id字段，Note也没有person_id字段
	// 通过文本搜索关联，这里简化处理：返回最近更新的联系人
	// 实际应用中可以通过Entities JSON字段或文本搜索来关联
	var people []models.Person
	if err := db.DB().
		Order("updated_at DESC").
		Limit(5).
		Find(&people).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	items := make([]gin.H, 0, len(people))
	for _, p := range people {
		items = append(items, gin.H{
			"id":          p.ID,
			"name":        p.Name,
			"avatar":      "", // Person模型中没有Avatar字段
			"last_contact": p.UpdatedAt.Format(time.RFC3339), // 使用UpdatedAt作为最后联系时间
		})
	}

	c.JSON(200, resp.OK(gin.H{
		"type":      "contacts",
		"title":     "最近联系人",
		"content": gin.H{
			"items": items,
		},
		"updated_at": time.Now().Format(time.RFC3339),
	}))
}

// 统计小组件
func handleStatsWidget(c *gin.Context, userID uint) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 今日笔记数
	var todayNotesCount int64
	db.DB().Model(&models.Note{}).
		Where("user_id = ? AND created_at >= ?", userID, today).
		Count(&todayNotesCount)

	// 今日提醒数
	var todayRemindersCount int64
	db.DB().Model(&models.Reminder{}).
		Where("user_id = ? AND when_at >= ? AND when_at < ?", userID, today, today.Add(24*time.Hour)).
		Count(&todayRemindersCount)

	// 总笔记数
	var totalNotesCount int64
	db.DB().Model(&models.Note{}).
		Where("user_id = ?", userID).
		Count(&totalNotesCount)

	// 总提醒数
	var totalRemindersCount int64
	db.DB().Model(&models.Reminder{}).
		Where("user_id = ?", userID).
		Count(&totalRemindersCount)

	c.JSON(200, resp.OK(gin.H{
		"type":  "stats",
		"title": "今日统计",
		"content": gin.H{
			"notes_created":      todayNotesCount,
			"reminders_scheduled": todayRemindersCount,
			"total_notes":        totalNotesCount,
			"total_reminders":     totalRemindersCount,
		},
		"updated_at": time.Now().Format(time.RFC3339),
	}))
}

