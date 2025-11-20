package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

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
)

type ocrResultResp struct {
	Text     string       `json:"text"`
	FilePath string       `json:"file_path"`
	Note     *models.Note `json:"note"`
}

func mountOCR(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/ocr", func(c *gin.Context) { handleOCRUpload(c, cfg) })
}

func handleOCRUpload(c *gin.Context, cfg *config.Config) {
	fh, err := c.FormFile("file")
	if err != nil {
		logger.LogError("ocr_upload", err, map[string]interface{}{"operation": "get_form_file"})
		c.JSON(400, resp.ERR("file is required: field name 'file'"))
		return
	}
	
	// 验证文件上传
	valid, errMsg := util.ValidateImageUpload(fh)
	if !valid {
		logger.LogWarn("ocr_upload_validation_failed", map[string]interface{}{
			"filename": fh.Filename,
			"size":     fh.Size,
			"reason":   errMsg,
		})
		c.JSON(400, resp.ERR(errMsg))
		return
	}
	
	file, err := fh.Open()
	if err != nil {
		logger.LogError("ocr_upload", err, map[string]interface{}{"filename": fh.Filename})
		c.JSON(400, resp.ERR("open file failed"))
		return
	}
	defer file.Close()

	bin, err := io.ReadAll(file)
	if err != nil {
		logger.LogError("ocr_upload", err, map[string]interface{}{"filename": fh.Filename})
		c.JSON(400, resp.ERR("read file failed"))
		return
	}
	
	mt := mimetype.Detect(bin)
	if !(mt.Is("image/jpeg") || mt.Is("image/png") || mt.Is("image/webp")) {
		logger.LogWarn("ocr_upload_unsupported_type", map[string]interface{}{
			"filename": fh.Filename,
			"mime_type": mt.String(),
		})
		c.JSON(400, resp.ERR("unsupported file type: "+mt.String()))
		return
	}
	// 使用工具函数获取扩展名
	ext := util.GetFileExtension(fh, bin)
	
	// 清理文件名
	safeFilename := util.SanitizeFilename(fh.Filename)
	
	id := uuid.New().String()
	savePath := filepath.Join(cfg.UploadDir, id+ext)
	if err := os.WriteFile(savePath, bin, 0644); err != nil {
		logger.LogError("ocr_upload", err, map[string]interface{}{
			"filename": safeFilename,
			"save_path": savePath,
		})
		c.JSON(500, resp.ERR("save file failed"))
		return
	}
	
	logger.LogFileUpload(safeFilename, fh.Size, true, nil)

	text, _, err := OCRText(c.Request.Context(), cfg, savePath)
	if err != nil {
		logger.LogError("ocr_text_extraction", err, map[string]interface{}{
			"file_path": savePath,
		})
		c.JSON(500, resp.ERR(err.Error()))
		return
	}
	text = strings.TrimSpace(text)
	text = compressSpaces(text)
	
	// 清理文本内容
	text = util.SanitizeText(text)

	res := extract.ExtractByRules(text, cfg.MeetingKeywords, cfg.DefaultReminderHM, cfg.AutoReminderAnyDate)
	
	// 清理标题
	title := util.SanitizeTitle(guessTitleFromText(text, safeFilename))
	
	n := &models.Note{
		Title: title,
		Raw:   text,
		Clean: text,
		Source: "ocr",
		URL:    savePath,
		Tags:     datatypes.JSON(extract.MustJSON(res.Tags)),
		Entities: datatypes.JSON(extract.MustJSON(res.Entities)),
	}
	if err := db.DB().Create(n).Error; err != nil {
		logger.LogDBError("ocr_create_note", err, "INSERT INTO notes", title)
		c.JSON(500, resp.ERR("创建笔记失败"))
		return
	}

	if cfg.AutoReminder && len(res.SuggestReminders) > 0 {
		for _, s := range res.SuggestReminders {
			whenAt, err := util.ParseWhen(s.When)
			if err != nil {
				logger.LogWarn("ocr_parse_reminder_time", map[string]interface{}{
					"when": s.When,
					"error": err.Error(),
				})
				continue
			}
			textRem := util.SanitizeText(s.Text)
			if textRem == "" {
				textRem = strings.TrimSpace(n.Title)
			}
			r := &models.Reminder{NoteID: &n.ID, WhenAt: whenAt, Text: textRem, Channel: "app", Status: "pending"}
			if err := db.DB().Create(r).Error; err != nil {
				logger.LogDBError("ocr_create_reminder", err, "INSERT INTO reminders", textRem)
				// 不中断流程，继续处理
			}
		}
	}
	
	if err := service.SaveBirthdaysFromText(db.DB(), text, &n.ID); err != nil {
		logger.LogError("ocr_save_birthdays", err, map[string]interface{}{"note_id": n.ID})
		// 不中断流程
	}

	// 向量入库（可关闭）
	go vec.UpsertNoteEmbedding(context.Background(), n)

	c.JSON(200, resp.OK(ocrResultResp{Text: text, FilePath: savePath, Note: n}))
}

func runTesseract(cmdName, imgPath, langs, tessdataDir string) (string, error) {
	args := []string{imgPath, "stdout", "-l", langs, "--psm", "6"}
	if strings.TrimSpace(tessdataDir) != "" {
		args = append(args, "--tessdata-dir", tessdataDir)
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(cmdName, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tesseract run failed: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
func compressSpaces(s string) string { return strings.Join(strings.Fields(s), " ") }
func guessTitleFromText(text, fallback string) string {
	if text == "" {
		return fallback
	}
	if len(text) > 30 {
		return text[:30]
	}
	return text
}
