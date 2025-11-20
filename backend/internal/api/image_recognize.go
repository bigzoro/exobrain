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
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// 统一的图片识别响应
type imageRecognizeResp struct {
	Notes    []imageNoteResult `json:"notes"`
	PersonID *uint             `json:"person_id,omitempty"` // 如果关联了联系人
}

type imageNoteResult struct {
	ID      uint   `json:"id"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	URL     string `json:"url"`
	Source  string `json:"source"` // ocr/chatshot
	Created time.Time `json:"created_at"`
}

// 挂载统一的图片识别路由
func mountImageRecognize(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/images/recognize", func(c *gin.Context) { handleImageRecognize(c, cfg) })
}

// 处理图片识别请求
func handleImageRecognize(c *gin.Context, cfg *config.Config) {
	// 获取可选元数据
	person := util.SanitizeInput(c.PostForm("person"), 100)
	platform := util.SanitizeInput(c.PostForm("platform"), 50)
	author := util.SanitizeInput(c.PostForm("author"), 100)
	mode := util.SanitizeInput(c.PostForm("mode"), 20) // auto/chatshot/ocr

	// 智能判断模式
	if mode == "" {
		if person != "" {
			mode = "chatshot" // 如果提供了联系人，默认是聊天截图
		} else {
			mode = "auto" // 自动判断
		}
	}

	// 获取文件
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(400, resp.ERR("parse multipart failed: "+err.Error()))
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		// 兼容单文件上传
		if fh, err2 := c.FormFile("file"); err2 == nil && fh != nil {
			files = []*multipart.FileHeader{fh}
		}
	}
	if len(files) == 0 {
		c.JSON(400, resp.ERR("no files uploaded"))
		return
	}

	// 如果模式是chatshot，确保联系人存在
	var personModel *models.Person
	var personID *uint
	if mode == "chatshot" || person != "" {
		if person == "" {
			c.JSON(400, resp.ERR("person name is required for chatshot mode"))
			return
		}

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
		personModel = &p
		personID = &p.ID
	}

	// 处理每张图片
	var results []imageNoteResult
	now := time.Now()

	for _, fh := range files {
		// 验证文件
		valid, errMsg := util.ValidateImageUpload(fh)
		if !valid {
			logger.LogWarn("image_recognize_validation_failed", map[string]interface{}{
				"filename": fh.Filename,
				"size":     fh.Size,
				"reason":   errMsg,
			})
			c.JSON(400, resp.ERR(fmt.Sprintf("file %s: %s", fh.Filename, errMsg)))
			return
		}

		// 读取文件
		file, err := fh.Open()
		if err != nil {
			logger.LogError("image_recognize", err, map[string]interface{}{"filename": fh.Filename})
			c.JSON(400, resp.ERR("open file failed: "+err.Error()))
			return
		}

		bin, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			logger.LogError("image_recognize", err, map[string]interface{}{"filename": fh.Filename})
			c.JSON(400, resp.ERR("read file failed"))
			return
		}

		// 验证文件类型
		mt := mimetype.Detect(bin)
		if !(mt.Is("image/jpeg") || mt.Is("image/png") || mt.Is("image/webp")) {
			logger.LogWarn("image_recognize_unsupported_type", map[string]interface{}{
				"filename": fh.Filename,
				"mime_type": mt.String(),
			})
			c.JSON(400, resp.ERR(fmt.Sprintf("unsupported file type: %s (only jpg/png/webp supported)", mt.String())))
			return
		}

		// 保存文件
		ext := util.GetFileExtension(fh, bin)
		safeFilename := util.SanitizeFilename(fh.Filename)

		var savePath string
		if mode == "chatshot" && personModel != nil {
			// 聊天截图：保存到 chatshots/年月/ 目录
			subdir := filepath.Join(cfg.UploadDir, "chatshots", now.Format("200601"))
			if err := os.MkdirAll(subdir, 0755); err != nil {
				c.JSON(500, resp.ERR("mkdir failed: "+err.Error()))
				return
			}
			safePerson := util.SanitizeFilename(personModel.Name)
			filename := fmt.Sprintf("%d_%s%s", now.UnixNano(), sanitizeFileBase(safePerson), ext)
			savePath = filepath.Join(subdir, filename)
		} else {
			// 普通OCR：保存到 uploads/ 目录
			id := uuid.New().String()
			savePath = filepath.Join(cfg.UploadDir, id+ext)
		}

		if err := os.WriteFile(savePath, bin, 0644); err != nil {
			logger.LogError("image_recognize", err, map[string]interface{}{
				"filename": safeFilename,
				"save_path": savePath,
			})
			c.JSON(500, resp.ERR("save file failed"))
			return
		}

		logger.LogFileUpload(safeFilename, fh.Size, true, nil)

		// 设置OCR函数到service包（用于视觉分析）
		service.SetOCRFunction(OCRText)

		// 尝试使用视觉模型分析图片（如果启用）
		var visionResult *service.VisionAnalysisResult
		if cfg.LLMEnabled {
			visionResult, _ = service.AnalyzeImageWithVision(c.Request.Context(), cfg, savePath)
		}

		// OCR识别（作为回退或补充）
		text, _, err := OCRText(c.Request.Context(), cfg, savePath)
		if err != nil {
			logger.LogError("image_recognize_ocr", err, map[string]interface{}{
				"file_path": savePath,
			})
			c.JSON(500, resp.ERR("OCR failed: "+err.Error()))
			return
		}

		text = strings.TrimSpace(compressSpaces(text))
		text = util.SanitizeText(text)

		// 如果视觉分析成功，使用视觉分析的结果
		if visionResult != nil && visionResult.Text != "" {
			text = visionResult.Text
			// 可以合并描述、实体等信息
			if visionResult.Description != "" {
				text = fmt.Sprintf("%s\n\n[图片描述] %s", text, visionResult.Description)
			}
			if visionResult.Summary != "" && visionResult.Summary != text {
				text = fmt.Sprintf("%s\n\n[关键信息] %s", text, visionResult.Summary)
			}
		}

		// 如果文本为空，跳过
		if text == "" {
			logger.LogWarn("image_recognize_empty_text", map[string]interface{}{
				"file_path": savePath,
			})
			continue
		}

		// 确定最终模式（如果auto，根据内容判断）
		finalMode := mode
		if mode == "auto" {
			// 简单判断：如果包含常见聊天关键词，认为是聊天截图
			chatKeywords := []string{"微信", "QQ", "Telegram", "WhatsApp", "发送", "收到", "消息", "聊天"}
			textLower := strings.ToLower(text)
			isChatshot := false
			for _, keyword := range chatKeywords {
				if strings.Contains(textLower, strings.ToLower(keyword)) {
					isChatshot = true
					break
				}
			}
			if isChatshot {
				finalMode = "chatshot"
			} else {
				finalMode = "ocr"
			}
		}

		// 提取信息
		res := extract.ExtractByRules(text, cfg.MeetingKeywords, cfg.DefaultReminderHM, cfg.AutoReminderAnyDate)

		// 如果是聊天截图，强制添加联系人实体和标签
		if finalMode == "chatshot" && personModel != nil {
			personTagged := false
			for _, e := range res.Entities {
				if strings.EqualFold(e.Type, "PERSON") && strings.EqualFold(e.Norm, personModel.Name) {
					personTagged = true
					break
				}
			}
			if !personTagged {
				res.Entities = append(res.Entities, extract.Entity{
					Type: "PERSON",
					Text: personModel.Name,
					Norm: personModel.Name,
					Start: 0,
					End:   len(personModel.Name),
				})
			}
			if platform != "" {
				platform = util.SanitizeInput(platform, 50)
				res.Tags = appendUnique(res.Tags, strings.ToLower(platform))
			}
			res.Tags = appendUnique(res.Tags, "chatshot")
		}

		// 生成标题
		var title string
		if finalMode == "chatshot" && personModel != nil {
			title = util.SanitizeTitle(guessTitleFromText(text, fmt.Sprintf("%s 的聊天截图", personModel.Name)))
		} else {
			title = util.SanitizeTitle(guessTitleFromText(text, safeFilename))
		}

		// 创建笔记
		note := &models.Note{
			Title:    title,
			Raw:      text,
			Clean:    text,
			Source:   finalMode,
			URL:      savePath,
			Author:   author,
			Tags:     datatypes.JSON(extract.MustJSON(res.Tags)),
			Entities: datatypes.JSON(extract.MustJSON(res.Entities)),
		}

		if err := db.DB().Create(note).Error; err != nil {
			logger.LogDBError("image_recognize_create_note", err, "INSERT INTO notes", title)
			c.JSON(500, resp.ERR("创建笔记失败: "+err.Error()))
			return
		}

		// 自动处理：提醒、生日、知识图谱、向量
		if cfg.AutoReminder && len(res.SuggestReminders) > 0 {
			for _, s := range res.SuggestReminders {
				whenAt, err := util.ParseWhen(s.When)
				if err != nil {
					logger.LogWarn("image_recognize_parse_reminder_time", map[string]interface{}{
						"when":  s.When,
						"error": err.Error(),
					})
					continue
				}
				textRem := util.SanitizeText(s.Text)
				if textRem == "" {
					textRem = strings.TrimSpace(note.Title)
				}
				r := &models.Reminder{
					NoteID:  &note.ID,
					WhenAt:  whenAt,
					Text:    textRem,
					Channel: "app",
					Status:  "pending",
				}
				if err := db.DB().Create(r).Error; err != nil {
					logger.LogDBError("image_recognize_create_reminder", err, "INSERT INTO reminders", textRem)
				}
			}
		}

		if err := service.SaveBirthdaysFromText(db.DB(), text, &note.ID); err != nil {
			logger.LogError("image_recognize_save_birthdays", err, map[string]interface{}{"note_id": note.ID})
		}

		// 聊天截图自动创建知识图谱边
		if finalMode == "chatshot" {
			service.AutoEdgesForNote(note.ID, note.Title, note.Raw)
		}

		// 向量入库（异步）
		go vec.UpsertNoteEmbedding(context.Background(), note)

		results = append(results, imageNoteResult{
			ID:      note.ID,
			Title:   note.Title,
			Text:    text,
			URL:     note.URL,
			Source:  note.Source,
			Created: note.CreatedAt,
		})
	}

	c.JSON(200, resp.OK(imageRecognizeResp{
		Notes:    results,
		PersonID: personID,
	}))
}

