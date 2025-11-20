package api

import (
	"fmt"
	"regexp"
	"strings"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func mountNoteLinks(g *gin.RouterGroup) {
	g.POST("/notes/:id/links", createNoteLink)
	g.GET("/notes/:id/links", listNoteLinks)
	g.DELETE("/notes/:id/links/:link_id", deleteNoteLink)
	g.GET("/notes/:id/backlinks", getNoteBacklinks) // 获取反向链接（哪些笔记链接到当前笔记）
	g.POST("/notes/:id/parse-links", parseNoteLinks) // 解析笔记中的[[链接]]语法
}

// createNoteLink 创建笔记链接
func createNoteLink(c *gin.Context) {
	var noteID uint
	if _, err := fmt.Sscan(c.Param("id"), &noteID); err != nil || noteID == 0 {
		c.JSON(400, resp.ERR("bad note id"))
		return
	}

	var req struct {
		ToNoteID uint   `json:"to_note_id" binding:"required"`
		Label    string `json:"label"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	// 检查源笔记是否存在
	var fromNote models.Note
	if err := db.DB().First(&fromNote, noteID).Error; err != nil {
		c.JSON(404, resp.ERR("源笔记不存在"))
		return
	}

	// 检查目标笔记是否存在
	var toNote models.Note
	if err := db.DB().First(&toNote, req.ToNoteID).Error; err != nil {
		c.JSON(404, resp.ERR("目标笔记不存在"))
		return
	}

	// 防止自己链接自己
	if noteID == req.ToNoteID {
		c.JSON(400, resp.ERR("不能链接到自己"))
		return
	}

	// 检查链接是否已存在
	var existingLink models.NoteLink
	err := db.DB().Where("from_note_id = ? AND to_note_id = ?", noteID, req.ToNoteID).
		First(&existingLink).Error
	if err == nil {
		c.JSON(400, resp.ERR("链接已存在"))
		return
	}

	link := models.NoteLink{
		FromNoteID: noteID,
		ToNoteID:   req.ToNoteID,
		Label:      strings.TrimSpace(req.Label),
	}

	if err := db.DB().Create(&link).Error; err != nil {
		logger.LogError("create_note_link_failed", err, map[string]interface{}{
			"from_note_id": noteID,
			"to_note_id":   req.ToNoteID,
		})
		c.JSON(500, resp.ERR("创建链接失败: "+err.Error()))
		return
	}

	// 预加载关联
	db.DB().Preload("FromNote").Preload("ToNote").First(&link, link.ID)

	c.JSON(200, resp.OK(link))
}

// listNoteLinks 列出笔记的所有出链（链接到其他笔记）
func listNoteLinks(c *gin.Context) {
	var noteID uint
	if _, err := fmt.Sscan(c.Param("id"), &noteID); err != nil || noteID == 0 {
		c.JSON(400, resp.ERR("bad note id"))
		return
	}

	var links []models.NoteLink
	if err := db.DB().Where("from_note_id = ?", noteID).
		Preload("ToNote").
		Order("created_at DESC").
		Find(&links).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(links))
}

// getNoteBacklinks 获取笔记的反向链接（哪些笔记链接到当前笔记）
func getNoteBacklinks(c *gin.Context) {
	var noteID uint
	if _, err := fmt.Sscan(c.Param("id"), &noteID); err != nil || noteID == 0 {
		c.JSON(400, resp.ERR("bad note id"))
		return
	}

	var links []models.NoteLink
	if err := db.DB().Where("to_note_id = ?", noteID).
		Preload("FromNote").
		Order("created_at DESC").
		Find(&links).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(links))
}

// deleteNoteLink 删除笔记链接
func deleteNoteLink(c *gin.Context) {
	var noteID, linkID uint
	if _, err := fmt.Sscan(c.Param("id"), &noteID); err != nil || noteID == 0 {
		c.JSON(400, resp.ERR("bad note id"))
		return
	}
	if _, err := fmt.Sscan(c.Param("link_id"), &linkID); err != nil || linkID == 0 {
		c.JSON(400, resp.ERR("bad link id"))
		return
	}

	var link models.NoteLink
	if err := db.DB().Where("id = ? AND from_note_id = ?", linkID, noteID).
		First(&link).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(404, resp.ERR("链接不存在"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	if err := db.DB().Delete(&link).Error; err != nil {
		logger.LogError("delete_note_link_failed", err, map[string]interface{}{
			"link_id": linkID,
		})
		c.JSON(500, resp.ERR("删除链接失败: "+err.Error()))
		return
	}

	c.JSON(200, resp.OK(gin.H{
		"id":      linkID,
		"deleted": true,
	}))
}

// parseNoteLinks 解析笔记中的[[链接]]语法，自动创建链接
func parseNoteLinks(c *gin.Context) {
	var noteID uint
	if _, err := fmt.Sscan(c.Param("id"), &noteID); err != nil || noteID == 0 {
		c.JSON(400, resp.ERR("bad note id"))
		return
	}

	var note models.Note
	if err := db.DB().First(&note, noteID).Error; err != nil {
		c.JSON(404, resp.ERR("笔记不存在"))
		return
	}

	// 使用正则表达式匹配 [[笔记标题]]
	linkPattern := regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	matches := linkPattern.FindAllStringSubmatch(note.Raw, -1)

	if len(matches) == 0 {
		c.JSON(200, resp.OK(gin.H{
			"found":  0,
			"created": 0,
			"links":  []interface{}{},
		}))
		return
	}

	var created []models.NoteLink
	var errors []string

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		linkTitle := strings.TrimSpace(match[1])
		if linkTitle == "" {
			continue
		}

		// 查找匹配的笔记（按标题）
		var targetNote models.Note
		err := db.DB().Where("title = ?", linkTitle).First(&targetNote).Error
		if err != nil {
			// 如果找不到精确匹配，尝试模糊匹配
			err = db.DB().Where("title LIKE ?", "%"+linkTitle+"%").First(&targetNote).Error
			if err != nil {
				errors = append(errors, fmt.Sprintf("未找到笔记: %s", linkTitle))
				continue
			}
		}

		// 检查链接是否已存在
		var existingLink models.NoteLink
		err = db.DB().Where("from_note_id = ? AND to_note_id = ?", noteID, targetNote.ID).
			First(&existingLink).Error
		if err == nil {
			// 链接已存在，跳过
			continue
		}

		// 创建链接
		link := models.NoteLink{
			FromNoteID: noteID,
			ToNoteID:   targetNote.ID,
			Label:      linkTitle,
		}

		if err := db.DB().Create(&link).Error; err != nil {
			errors = append(errors, fmt.Sprintf("创建链接失败: %s", err.Error()))
			continue
		}

		db.DB().Preload("ToNote").First(&link, link.ID)
		created = append(created, link)
	}

	c.JSON(200, resp.OK(gin.H{
		"found":   len(matches),
		"created": len(created),
		"links":   created,
		"errors":  errors,
	}))
}





