package api

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"exobrain/backend/internal/cache"
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/extract"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"
	"exobrain/backend/internal/util"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type createNoteReq struct {
	Title    string `json:"title" binding:"required"`
	Raw      string `json:"raw"   binding:"required"`
	Source   string `json:"source"`
	URL      string `json:"url"`
	Author   string `json:"author"`
	FolderID *uint  `json:"folder_id"`
	IsPinned bool   `json:"is_pinned"`
}

func mountNotes(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/notes", func(c *gin.Context) { createNote(c, cfg) })
	g.GET("/notes", listNotes)
	g.GET("/notes/:id", getNote)
	g.PATCH("/notes/:id", func(c *gin.Context) { updateNote(c, cfg) })
	g.DELETE("/notes/:id", deleteNote)
	g.GET("/notes/:id/versions", listNoteVersions)
	g.POST("/notes/:id/restore", restoreNoteVersion)
}

func createNote(c *gin.Context, cfg *config.Config) {
	var req createNoteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	// 规则抽取（实体/标签/建议提醒）
	res := extract.ExtractByRules(req.Raw, cfg.MeetingKeywords, cfg.DefaultReminderHM, cfg.AutoReminderAnyDate)

	// 验证文件夹是否存在
	if req.FolderID != nil && *req.FolderID > 0 {
		var folder models.Folder
		if err := db.DB().First(&folder, *req.FolderID).Error; err != nil {
			c.JSON(404, resp.ERR("文件夹不存在"))
			return
		}
	}

	// 落库 Note
	n := &models.Note{
		Title:     req.Title,
		Raw:       req.Raw,
		Clean:     req.Raw,
		Source:    req.Source,
		URL:       req.URL,
		Author:    req.Author,
		FolderID:  req.FolderID,
		IsPinned:  req.IsPinned,
		Tags:      datatypes.JSON(extract.MustJSON(res.Tags)),
		Entities:  datatypes.JSON(extract.MustJSON(res.Entities)),
	}
	if err := db.DB().Create(n).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	_ = service.SaveBirthdaysFromText(db.DB(), n.Raw, &n.ID)

	// 自动建立图谱：note -> person & person<->person
	service.AutoEdgesForNote(n.ID, n.Title, n.Raw)

	// 自动提醒（保持原逻辑）
	if cfg.AutoReminder && len(res.SuggestReminders) > 0 {
		for _, s := range res.SuggestReminders {
			whenAt, err := util.ParseWhen(s.When)
			if err != nil {
				continue
			}
			text := s.Text
			if text == "" {
				if hasTag(res.Tags, "会议") {
					text = "会议：" + strings.TrimSpace(req.Title)
				} else {
					text = strings.TrimSpace(req.Title)
				}
			}
			_, _ = service.CreateReminder(service.CreateReminderInput{
				NoteID:  &n.ID,
				When:    whenAt,
				Text:    text,
				Channel: "none", // 笔记自动抽取的提醒
				// Status: 默认 pending
			})
		}
	}

	_ = service.IngestNote(n)

	// 解析并创建双向链接
	go parseAndCreateLinks(n.ID, n.Raw)

	// 使标签缓存失效（因为可能添加了新标签）
	cache.InvalidateTagsCache()

	c.JSON(200, resp.OK(n))
}

// parseAndCreateLinks 解析笔记中的[[链接]]并创建链接（异步执行）
func parseAndCreateLinks(noteID uint, content string) {
	linkPattern := regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	matches := linkPattern.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		linkTitle := strings.TrimSpace(match[1])
		if linkTitle == "" {
			continue
		}

		// 查找匹配的笔记
		var targetNote models.Note
		err := db.DB().Where("title = ?", linkTitle).First(&targetNote).Error
		if err != nil {
			// 尝试模糊匹配
			err = db.DB().Where("title LIKE ?", "%"+linkTitle+"%").First(&targetNote).Error
			if err != nil {
				continue
			}
		}

		// 检查链接是否已存在
		var existingLink models.NoteLink
		err = db.DB().Where("from_note_id = ? AND to_note_id = ?", noteID, targetNote.ID).
			First(&existingLink).Error
		if err == nil {
			continue
		}

		// 创建链接
		link := models.NoteLink{
			FromNoteID: noteID,
			ToNoteID:   targetNote.ID,
			Label:      linkTitle,
		}
		_ = db.DB().Create(&link).Error
	}
}

func listNotes(c *gin.Context) {
	var (
		items []models.Note
		q     = c.Query("q")
		folderID = c.Query("folder_id")
		isArchived = c.Query("is_archived")
	)
	d := db.DB().Model(&models.Note{})
	if q != "" {
		d = d.Where("title LIKE ? OR raw LIKE ?", "%"+q+"%", "%"+q+"%")
	}
	if folderID != "" {
		var fid uint
		if _, err := fmt.Sscan(folderID, &fid); err == nil {
			if fid == 0 {
				// folder_id=0 表示未分类的笔记
				d = d.Where("folder_id IS NULL OR folder_id = 0")
			} else {
				d = d.Where("folder_id = ?", fid)
			}
		}
	}
	if isArchived == "true" {
		d = d.Where("is_archived = ?", true)
	} else if isArchived == "false" {
		d = d.Where("is_archived = ?", false)
	}
	if err := d.Preload("Folder").Order("is_pinned DESC, created_at DESC").Limit(50).Find(&items).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}
	c.JSON(200, resp.OK(items))
}

func getNote(c *gin.Context) {
	var (
		id   uint
		item models.Note
	)
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}
	if err := db.DB().Preload("Folder").First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, resp.ERR("not found"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}
	
	// 获取笔记的链接和反向链接 - 优化：使用并行查询和批量预加载
	var outLinks []models.NoteLink
	var backLinks []models.NoteLink
	
	// 使用goroutine并行查询
	done := make(chan bool, 2)
	go func() {
		defer func() { done <- true }()
		db.DB().Where("from_note_id = ?", id).Preload("ToNote").Find(&outLinks)
	}()
	go func() {
		defer func() { done <- true }()
		db.DB().Where("to_note_id = ?", id).Preload("FromNote").Find(&backLinks)
	}()
	
	// 等待两个查询完成
	<-done
	<-done
	
	c.JSON(200, resp.OK(gin.H{
		"note":       item,
		"links":      outLinks,
		"backlinks":  backLinks,
	}))
}

func updateNote(c *gin.Context, cfg *config.Config) {
	var id uint
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	var req struct {
		Title     string `json:"title"`
		Raw       string `json:"raw"`
		Source    string `json:"source"`
		URL       string `json:"url"`
		Author    string `json:"author"`
		FolderID  *uint  `json:"folder_id"`
		IsPinned  *bool  `json:"is_pinned"`
		IsArchived *bool `json:"is_archived"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	// 检查笔记是否存在
	var note models.Note
	if err := db.DB().First(&note, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, resp.ERR("not found"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 保存版本历史（在更新前）
	if req.Raw != "" || req.Title != "" {
		version := models.NoteVersion{
			NoteID: note.ID,
			Title:  note.Title,
			Raw:    note.Raw,
			Source: note.Source,
			URL:    note.URL,
			Author: note.Author,
		}
		_ = db.DB().Create(&version).Error // 忽略错误，版本历史不影响主流程
	}

	// 准备更新字段
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}
	needReExtract := false

	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Raw != "" {
		updates["raw"] = req.Raw
		updates["clean"] = req.Raw
		needReExtract = true
	}
	if req.Source != "" {
		updates["source"] = req.Source
	}
	if req.URL != "" {
		updates["url"] = req.URL
	}
	if req.Author != "" {
		updates["author"] = req.Author
	}
	if req.FolderID != nil {
		// 验证文件夹是否存在
		if *req.FolderID > 0 {
			var folder models.Folder
			if err := db.DB().First(&folder, *req.FolderID).Error; err != nil {
				c.JSON(404, resp.ERR("文件夹不存在"))
				return
			}
		}
		updates["folder_id"] = req.FolderID
	}
	if req.IsPinned != nil {
		updates["is_pinned"] = *req.IsPinned
	}
	if req.IsArchived != nil {
		updates["is_archived"] = *req.IsArchived
	}

	// 如果内容更新，重新提取实体和标签
	if needReExtract {
		res := extract.ExtractByRules(req.Raw, cfg.MeetingKeywords, cfg.DefaultReminderHM, cfg.AutoReminderAnyDate)
		updates["tags"] = datatypes.JSON(extract.MustJSON(res.Tags))
		updates["entities"] = datatypes.JSON(extract.MustJSON(res.Entities))
	}

	// 更新笔记
	if err := db.DB().Model(&note).Updates(updates).Error; err != nil {
		logger.LogError("update_note_failed", err, map[string]interface{}{
			"note_id": id,
		})
		c.JSON(500, resp.ERR("更新笔记失败: "+err.Error()))
		return
	}

	// 重新加载笔记以获取最新数据
	if err := db.DB().First(&note, id).Error; err != nil {
		c.JSON(500, resp.ERR("获取更新后的笔记失败: "+err.Error()))
		return
	}

	// 使标签缓存失效（因为可能更新了标签）
	cache.InvalidateTagsCache()

	// 如果内容更新，重新建立知识图谱关联
	if needReExtract {
		// 先删除旧的关联边
		_ = db.DB().Where("(from_type = ? AND from_id = ?) OR (to_type = ? AND to_id = ?)",
			"note", id, "note", id).Delete(&models.Edge{}).Error
		
		// 重新提取生日信息
		_ = service.SaveBirthdaysFromText(db.DB(), req.Raw, &note.ID)
		
		// 重新建立知识图谱关联
		service.AutoEdgesForNote(note.ID, note.Title, req.Raw)
		
		// 重新处理向量嵌入
		_ = service.IngestNote(&note)
		
		// 重新解析并创建双向链接
		go parseAndCreateLinks(note.ID, req.Raw)
	}

	c.JSON(200, resp.OK(note))
}

// listNoteVersions 获取笔记版本历史
func listNoteVersions(c *gin.Context) {
	var id uint
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	var versions []models.NoteVersion
	if err := db.DB().Where("note_id = ?", id).Order("created_at DESC").Find(&versions).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(versions))
}

// restoreNoteVersion 恢复笔记到指定版本
func restoreNoteVersion(c *gin.Context) {
	var noteID uint
	if _, err := fmt.Sscan(c.Param("id"), &noteID); err != nil || noteID == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	var req struct {
		VersionID uint `json:"version_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	// 获取版本
	var version models.NoteVersion
	if err := db.DB().Where("id = ? AND note_id = ?", req.VersionID, noteID).First(&version).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, resp.ERR("version not found"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 恢复笔记（会再次保存版本历史）
	var note models.Note
	if err := db.DB().First(&note, noteID).Error; err != nil {
		c.JSON(404, resp.ERR("note not found"))
		return
	}

	// 保存当前版本
	currentVersion := models.NoteVersion{
		NoteID: note.ID,
		Title:  note.Title,
		Raw:    note.Raw,
		Source: note.Source,
		URL:    note.URL,
		Author: note.Author,
	}
	_ = db.DB().Create(&currentVersion).Error

	// 恢复版本
	if err := db.DB().Model(&note).Updates(map[string]interface{}{
		"title":  version.Title,
		"raw":    version.Raw,
		"clean":  version.Raw,
		"source": version.Source,
		"url":    version.URL,
		"author": version.Author,
	}).Error; err != nil {
		c.JSON(500, resp.ERR("恢复失败: "+err.Error()))
		return
	}

	// 重新加载
	if err := db.DB().First(&note, noteID).Error; err != nil {
		c.JSON(500, resp.ERR("获取恢复后的笔记失败: "+err.Error()))
		return
	}

	c.JSON(200, resp.OK(note))
}

func deleteNote(c *gin.Context) {
	var id uint
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	// 检查笔记是否存在
	var note models.Note
	if err := db.DB().First(&note, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, resp.ERR("not found"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 删除笔记（硬删除，同时删除关联的知识图谱边）
	err := db.DB().Transaction(func(tx *gorm.DB) error {
		// 删除关联的知识图谱边
		_ = tx.Where("(from_type = ? AND from_id = ?) OR (to_type = ? AND to_id = ?)",
			"note", id, "note", id).Delete(&models.Edge{}).Error

		// 删除笔记
		if err := tx.Delete(&note).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		logger.LogError("delete_note_failed", err, map[string]interface{}{
			"note_id": id,
		})
		c.JSON(500, resp.ERR("删除笔记失败: "+err.Error()))
		return
	}

	c.JSON(200, resp.OK(map[string]interface{}{
		"id":      id,
		"deleted": true,
	}))
}

func hasTag(tags []string, want string) bool {
	for _, t := range tags {
		if strings.EqualFold(t, want) {
			return true
		}
	}
	return false
}
