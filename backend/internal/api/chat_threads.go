package api

import (
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
)

func mountChatThreads(g *gin.RouterGroup) {
	// 新建会话
	g.POST("/chat/threads", func(c *gin.Context) {
		var req struct {
			Title string `json:"title"`
		}
		_ = c.ShouldBindJSON(&req)
		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = "新的聊天"
		}
		th := models.ChatThread{Title: title}
		if err := db.DB().Create(&th).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(th))
	})

	// 会话列表
	g.GET("/chat/threads", func(c *gin.Context) {
		var ths []models.ChatThread
		if err := db.DB().Order("updated_at DESC").Limit(200).Find(&ths).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		type item struct {
			ID        uint      `json:"id"`
			Title     string    `json:"title"`
			UpdatedAt time.Time `json:"updated_at"`
			LastText  string    `json:"last_text"`
		}
		out := make([]item, 0, len(ths))
		for _, t := range ths {
			var last models.ChatMessage
			err := db.DB().Where("thread_id=? AND is_deleted=?", t.ID, false).Order("id DESC").Take(&last).Error
			lastText := ""
			if err == nil {
				// 成功找到最后一条消息
				lastText = last.Content
				if len(lastText) > 120 {
					lastText = lastText[:120] + "…"
				}
			}
			// 如果没有消息或查询失败，lastText 保持为空字符串
			out = append(out, item{ID: t.ID, Title: t.Title, UpdatedAt: t.UpdatedAt, LastText: lastText})
		}
		c.JSON(200, resp.OK(out))
	})

	// 重命名
	g.PATCH("/chat/threads/:id", func(c *gin.Context) {
		var req struct {
			Title string `json:"title"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}
		if err := db.DB().Model(&models.ChatThread{}).
			Where("id=?", c.Param("id")).
			Update("title", strings.TrimSpace(req.Title)).
			Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(true))
	})

	// 删除（含消息）
	g.DELETE("/chat/threads/:id", func(c *gin.Context) {
		id := c.Param("id")
		tx := db.DB().Begin()
		if err := tx.Where("thread_id=?", id).Delete(&models.ChatMessage{}).Error; err != nil {
			tx.Rollback()
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		if err := tx.Where("id=?", id).Delete(&models.ChatThread{}).Error; err != nil {
			tx.Rollback()
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		tx.Commit()
		c.JSON(200, resp.OK(true))
	})

	// 拉取消息
	g.GET("/chat/threads/:id/messages", func(c *gin.Context) {
		var msgs []models.ChatMessage
		// 默认不显示已删除的消息，可通过参数 include_deleted=true 包含
		query := db.DB().Where("thread_id=?", c.Param("id"))
		if c.Query("include_deleted") != "true" {
			query = query.Where("is_deleted = ?", false)
		}
		if err := query.Order("id ASC").Limit(1000).Find(&msgs).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK(msgs))
	})

	// 消息编辑
	g.PATCH("/chat/messages/:id", func(c *gin.Context) {
		var req struct {
			Content string `json:"content" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}

		content := strings.TrimSpace(req.Content)
		if content == "" {
			c.JSON(400, resp.ERR("content cannot be empty"))
			return
		}

		var msg models.ChatMessage
		if err := db.DB().First(&msg, c.Param("id")).Error; err != nil {
			c.JSON(404, resp.ERR("message not found"))
			return
		}

		// 检查是否已删除
		if msg.IsDeleted {
			c.JSON(400, resp.ERR("cannot edit deleted message"))
			return
		}

		// 更新消息
		now := time.Now()
		updates := map[string]interface{}{
			"content":    content,
			"edited_at":  now,
			"edit_count": msg.EditCount + 1,
			"updated_at": now,
		}

		if err := db.DB().Model(&msg).Updates(updates).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		// 更新线程的 updated_at
		_ = db.DB().Model(&models.ChatThread{}).
			Where("id=?", msg.ThreadID).
			Update("updated_at", now).Error

		c.JSON(200, resp.OK(msg))
	})

	// 消息删除（软删除）
	g.DELETE("/chat/messages/:id", func(c *gin.Context) {
		var msg models.ChatMessage
		if err := db.DB().First(&msg, c.Param("id")).Error; err != nil {
			c.JSON(404, resp.ERR("message not found"))
			return
		}

		// 软删除
		now := time.Now()
		if err := db.DB().Model(&msg).Updates(map[string]interface{}{
			"is_deleted": true,
			"deleted_at": now,
			"updated_at": now,
		}).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		// 更新线程的 updated_at
		_ = db.DB().Model(&models.ChatThread{}).
			Where("id=?", msg.ThreadID).
			Update("updated_at", now).Error

		c.JSON(200, resp.OK(true))
	})

	// 消息恢复（取消删除）
	g.POST("/chat/messages/:id/restore", func(c *gin.Context) {
		var msg models.ChatMessage
		if err := db.DB().First(&msg, c.Param("id")).Error; err != nil {
			c.JSON(404, resp.ERR("message not found"))
			return
		}

		if !msg.IsDeleted {
			c.JSON(400, resp.ERR("message is not deleted"))
			return
		}

		// 恢复消息
		if err := db.DB().Model(&msg).Updates(map[string]interface{}{
			"is_deleted": false,
			"deleted_at": nil,
			"updated_at": time.Now(),
		}).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(msg))
	})

	// 批量删除消息
	g.POST("/chat/messages/batch-delete", func(c *gin.Context) {
		var req struct {
			MessageIDs []uint `json:"message_ids" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}

		if len(req.MessageIDs) == 0 {
			c.JSON(400, resp.ERR("message_ids cannot be empty"))
			return
		}

		now := time.Now()
		if err := db.DB().Model(&models.ChatMessage{}).
			Where("id IN ?", req.MessageIDs).
			Updates(map[string]interface{}{
				"is_deleted": true,
				"deleted_at": now,
				"updated_at": now,
			}).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}

		c.JSON(200, resp.OK(map[string]interface{}{
			"deleted_count": len(req.MessageIDs),
		}))
	})
}
