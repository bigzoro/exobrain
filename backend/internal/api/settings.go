package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
)

func mountSettings(g *gin.RouterGroup) {
	// 读取
	g.GET("/settings", func(c *gin.Context) {
		var rows []models.Setting
		_ = db.DB().Find(&rows).Error
		out := map[string]string{}
		for _, s := range rows {
			out[s.Key] = s.Value
		}
		c.JSON(http.StatusOK, resp.OK(out))
	})
	// 更新（部分）
	g.PUT("/settings", func(c *gin.Context) {
		var kv map[string]string
		if err := c.ShouldBindJSON(&kv); err != nil {
			c.JSON(400, resp.ERR(err.Error()))
			return
		}
		for k, v := range kv {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			db.DB().Save(&models.Setting{Key: k, Value: v})
		}
		c.JSON(200, resp.OK("ok"))
	})
	// 旋转 ICS Token
	g.POST("/settings/rotate-ics-token", func(c *gin.Context) {
		buf := make([]byte, 16)
		_, _ = rand.Read(buf)
		token := hex.EncodeToString(buf)
		db.DB().Save(&models.Setting{Key: "ics_token", Value: token})
		c.JSON(200, resp.OK(gin.H{"ics_token": token}))
	})
}
