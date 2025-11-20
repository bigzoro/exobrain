package api

import (
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"time"

	"github.com/gin-gonic/gin"
)

func mountExport(g *gin.RouterGroup) {
	g.GET("/export/all", exportAll)
	g.GET("/export/notes", exportNotes)
	g.GET("/export/reminders", exportReminders)
}

// exportAll 导出所有数据
func exportAll(c *gin.Context) {
	var notes []models.Note
	var reminders []models.Reminder
	var people []models.Person
	var contacts []models.Contact
	var promises []models.Promise

	_ = db.DB().Find(&notes).Error
	_ = db.DB().Find(&reminders).Error
	_ = db.DB().Find(&people).Error
	_ = db.DB().Find(&contacts).Error
	_ = db.DB().Find(&promises).Error

	data := gin.H{
		"export_time": time.Now().Format(time.RFC3339),
		"notes":      notes,
		"reminders":  reminders,
		"people":     people,
		"contacts":   contacts,
		"promises":   promises,
	}

	c.JSON(200, resp.OK(data))
}

// exportNotes 导出笔记
func exportNotes(c *gin.Context) {
	var notes []models.Note
	if err := db.DB().Find(&notes).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(gin.H{
		"export_time": time.Now().Format(time.RFC3339),
		"notes":      notes,
	}))
}

// exportReminders 导出提醒
func exportReminders(c *gin.Context) {
	var reminders []models.Reminder
	if err := db.DB().Find(&reminders).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(gin.H{
		"export_time": time.Now().Format(time.RFC3339),
		"reminders":  reminders,
	}))
}

