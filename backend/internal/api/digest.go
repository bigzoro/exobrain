package api

import (
	"os"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func mountDigest(g *gin.RouterGroup) {
	// 发送 Digest（手动触发）
	g.POST("/digest/send", func(c *gin.Context) {
		rng := strings.TrimSpace(c.Query("range"))
		if rng == "" {
			rng = "weekly"
		}
		now := time.Now()
		data, _ := service.CollectPromiseDigest(now)
		html := service.RenderDigestHTML(data)
		// 读取收件人
		var s models.Setting
		_ = db.DB().Where("key = ?", "digest_email").First(&s).Error
		to := strings.TrimSpace(s.Value)
		if to == "" {
			c.JSON(400, resp.ERR("digest_email not set in settings"))
			return
		}
		// 发送
		if os.Getenv("POSTMARK_SERVER_TOKEN") == "" {
			c.JSON(200, resp.OK(gin.H{"preview": html, "note": "POSTMARK not configured"}))
			return
		}
		mailer, err := service.NewPostmarkMailer()
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		subject := "Exobrain 承诺周报"
		if rng == "daily" {
			subject = "Exobrain 承诺日报"
		}
		if err := mailer.Send(to, subject, html); err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		c.JSON(200, resp.OK("sent"))
	})
}
