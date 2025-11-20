package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/extract"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"
	"exobrain/backend/internal/util"
	"exobrain/backend/internal/vec"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// 路由挂载（确保 router.go 已调用 mountChatshots(api, cfg)）
func mountChatshots(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/chatshots/import", func(c *gin.Context) { importChatshots(c, cfg) })
}

type chatshotImportResp struct {
	PersonID uint             `json:"person_id"`
	Notes    []map[string]any `json:"notes"` // {id,title,when,url}
}

// 导入聊天截图（多图）
func importChatshots(c *gin.Context, cfg *config.Config) {
	person := util.SanitizeInput(c.PostForm("person"), 100)
	platform := util.SanitizeInput(c.PostForm("platform"), 50)
	author := util.SanitizeInput(c.PostForm("author"), 100)

	if !util.ValidateNotEmpty(person) {
		c.JSON(400, resp.ERR("person required"))
		return
	}

	// 确保联系人存在
	var p models.Person
	if err := db.DB().Where("name = ?", person).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			p = models.Person{Name: person}
			if err2 := db.DB().Create(&p).Error; err2 != nil {
				c.JSON(500, resp.ERR("create person failed: "+err2.Error()))
				return
			}
		} else {
			c.JSON(500, resp.ERR("query person failed: "+err.Error()))
			return
		}
	}

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(400, resp.ERR("parse multipart failed: "+err.Error()))
		return
	}
	files := form.File["files"]
	if len(files) == 0 { // 兼容单文件名
		if fh, err2 := c.FormFile("file"); err2 == nil && fh != nil {
			files = []*multipart.FileHeader{fh}
		}
	}
	if len(files) == 0 {
		c.JSON(400, resp.ERR("no files"))
		return
	}

	// 保存目录：{UploadDir}/chatshots/202501/
	subdir := filepath.Join(cfg.UploadDir, "chatshots", time.Now().Format("200601"))
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		c.JSON(500, resp.ERR("mkdir failed: "+err.Error()))
		return
	}

	var created []map[string]any

	for _, fh := range files {
		// 验证文件上传
		valid, errMsg := util.ValidateImageUpload(fh)
		if !valid {
			logger.LogWarn("chatshot_upload_validation_failed", map[string]interface{}{
				"filename": fh.Filename,
				"size":     fh.Size,
				"reason":   errMsg,
			})
			c.JSON(400, resp.ERR(errMsg))
			return
		}
		
		f, err := fh.Open()
		if err != nil {
			logger.LogError("chatshot_upload", err, map[string]interface{}{"filename": fh.Filename})
			c.JSON(400, resp.ERR("open file failed: "+err.Error()))
			return
		}
		bin, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			logger.LogError("chatshot_upload", err, map[string]interface{}{"filename": fh.Filename})
			c.JSON(400, resp.ERR("read file failed"))
			return
		}

		mt := mimetype.Detect(bin)
		if !(mt.Is("image/jpeg") || mt.Is("image/png") || mt.Is("image/webp")) {
			logger.LogWarn("chatshot_upload_unsupported_type", map[string]interface{}{
				"filename": fh.Filename,
				"mime_type": mt.String(),
			})
			c.JSON(400, resp.ERR("unsupported file: "+mt.String()))
			return
		}
		// 使用工具函数获取扩展名和清理文件名
		ext := util.GetFileExtension(fh, bin)
		safePerson := util.SanitizeFilename(person)
		filename := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), sanitizeFileBase(safePerson), ext)
		savePath := filepath.Join(subdir, filename)
		if err := os.WriteFile(savePath, bin, 0o644); err != nil {
			logger.LogError("chatshot_upload", err, map[string]interface{}{
				"filename": fh.Filename,
				"save_path": savePath,
			})
			c.JSON(500, resp.ERR("save file failed"))
			return
		}
		
		logger.LogFileUpload(fh.Filename, fh.Size, true, nil)

		// 🚀 OCR：优先 HTTP 服务，失败/低置信回退 Tesseract
		text, _, err := OCRText(c.Request.Context(), cfg, savePath)
		if err != nil {
			c.JSON(500, resp.ERR("ocr failed: "+err.Error()))
			return
		}
		text = strings.TrimSpace(compressSpaces(text))
		
		// 清理文本内容
		text = util.SanitizeText(text)
		// 清理人物名称
		person = util.SanitizeInput(person, 100)

		// 规则抽取 + 强制人物实体 + 标签
		res := extract.ExtractByRules(text, cfg.MeetingKeywords, cfg.DefaultReminderHM, cfg.AutoReminderAnyDate)
		personTagged := false
		for _, e := range res.Entities {
			if strings.EqualFold(e.Type, "PERSON") && strings.EqualFold(e.Norm, person) {
				personTagged = true
				break
			}
		}
		if !personTagged {
			res.Entities = append(res.Entities, extract.Entity{Type: "PERSON", Text: person, Norm: person, Start: 0, End: len(person)})
		}
		if platform != "" {
			platform = util.SanitizeInput(platform, 50)
			res.Tags = appendUnique(res.Tags, strings.ToLower(platform))
		}
		res.Tags = appendUnique(res.Tags, "chatshot")

		title := util.SanitizeTitle(guessTitleFromText(text, fmt.Sprintf("%s 的聊天截图", person)))

		n := &models.Note{
			Title:    title,
			Raw:      text,
			Clean:    text,
			Source:   "chatshot",
			URL:      savePath,
			Author:   author,
			Tags:     datatypes.JSON(extract.MustJSON(res.Tags)),
			Entities: datatypes.JSON(extract.MustJSON(res.Entities)),
		}
		if err := db.DB().Create(n).Error; err != nil {
			logger.LogDBError("chatshot_create_note", err, "INSERT INTO notes", title)
			c.JSON(500, resp.ERR("保存笔记失败"))
			return
		}

		// 自动补充：生日/提醒/连边/向量
		if err := service.SaveBirthdaysFromText(db.DB(), text, &n.ID); err != nil {
			logger.LogError("chatshot_save_birthdays", err, map[string]interface{}{"note_id": n.ID})
		}
		service.AutoEdgesForNote(n.ID, n.Title, n.Raw)
		go vec.UpsertNoteEmbedding(context.Background(), n)

		created = append(created, map[string]any{
			"id":    n.ID,
			"title": n.Title,
			"when":  n.CreatedAt,
			"url":   n.URL,
		})
	}

	c.JSON(200, resp.OK(chatshotImportResp{PersonID: p.ID, Notes: created}))
}

func sanitizeFileBase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "img"
	}
	return strings.ReplaceAll(s, " ", "_")
}

func appendUnique(ss []string, v string) []string {
	for _, s := range ss {
		if strings.EqualFold(s, v) {
			return ss
		}
	}
	return append(ss, v)
}
