package api

import (
	"strings"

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
)

type webclipReq struct {
	URL       string `json:"url"    binding:"required"`
	Title     string `json:"title"  binding:"required"`
	Raw       string `json:"raw"`       // 扩展已拼好的纯文本（可选）
	Selection string `json:"selection"` // 选中文本（可选；Raw 为空时回退使用）
	HTML      string `json:"html"`      // 选中 HTML（暂不入库，可后续做可视化片段）
	Author    string `json:"author"`    // 可选
}

func mountIngest(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/ingest/webclip", func(c *gin.Context) { ingestWebclip(c, cfg) })
}

func ingestWebclip(c *gin.Context, cfg *config.Config) {
	var req webclipReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.LogError("webclip_parse_request", err, nil)
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	// 验证和清理输入
	req.Title = util.SanitizeTitle(req.Title)
	req.URL = util.SanitizeURL(req.URL)
	req.Author = util.SanitizeInput(req.Author, 100)
	
	if !util.ValidateNotEmpty(req.Title) {
		c.JSON(400, resp.ERR("title is required"))
		return
	}
	
	if !util.ValidateNotEmpty(req.URL) {
		c.JSON(400, resp.ERR("url is required"))
		return
	}
	
	// 验证URL格式
	if !util.ValidateURL(req.URL) {
		c.JSON(400, resp.ERR("invalid url format"))
		return
	}

	// 组装 raw：优先用 Raw，其次用 Selection，再退化成 "标题 + URL"
	raw := util.SanitizeText(req.Raw)
	if raw == "" {
		base := util.SanitizeText(req.Selection)
		if base == "" {
			if req.Title != "" && req.URL != "" {
				base = req.Title + "\n\n" + req.URL
			} else {
				base = req.Title
			}
		}
		footer := "\n\n— 来自：" + req.Title + "\n" + req.URL
		raw = base + footer
	}

	// 规则抽取（实体/标签/建议提醒）
	res := extract.ExtractByRules(raw, cfg.MeetingKeywords, cfg.DefaultReminderHM, cfg.AutoReminderAnyDate)

	// 强制加上 webclip 标签
	if !hasTag(res.Tags, "webclip") {
		res.Tags = append(res.Tags, "webclip")
	}

	// 落库 Note（与 /notes 逻辑保持一致）
	n := &models.Note{
		Title:    req.Title,
		Raw:      raw,
		Clean:    raw,
		Source:   "webclip",
		URL:      req.URL,
		Author:   req.Author,
		Tags:     datatypes.JSON(extract.MustJSON(res.Tags)),
		Entities: datatypes.JSON(extract.MustJSON(res.Entities)),
	}
	if err := db.DB().Create(n).Error; err != nil {
		logger.LogDBError("webclip_create_note", err, "INSERT INTO notes", req.Title)
		c.JSON(500, resp.ERR("创建笔记失败"))
		return
	}

	// 从文本中提取生日/人物
	_ = service.SaveBirthdaysFromText(db.DB(), n.Raw, &n.ID)
	// 自动图谱连边
	service.AutoEdgesForNote(n.ID, n.Title, n.Raw)

	// 自动提醒（与 /notes 保持一致）
	if cfg.AutoReminder && len(res.SuggestReminders) > 0 {
		for _, s := range res.SuggestReminders {
			whenAt, err := util.ParseWhen(s.When)
			if err != nil {
				continue
			}
			text := strings.TrimSpace(s.Text)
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
				Channel: "none", // 网页剪藏自动提醒
				// Status: 默认 pending
			})
		}
	}

	c.JSON(200, resp.OK(gin.H{"id": n.ID}))
}
