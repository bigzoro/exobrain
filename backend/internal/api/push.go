package api

import (
	"net/http"
	"os"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// 挂载推送相关路由
func mountPush(g *gin.RouterGroup) {
	// 设备管理
	g.POST("/push/device/register", registerDevice)
	g.POST("/push/device/unregister", unregisterDevice)
	g.GET("/push/device/list", listDevices)
	
	// 推送通知
	g.POST("/push/send", sendPushNotification)
	g.GET("/push/notifications", listNotifications)
	
	// VAPID 公钥（用于 Web Push API）
	g.GET("/push/vapid-key", getVAPIDKey)
}

// registerDevice 注册推送设备
func registerDevice(c *gin.Context) {
	userID := getUserID(c)
	
	var req struct {
		Platform   string `json:"platform" binding:"required"` // ios/android/web
		Token      string `json:"token" binding:"required"` // FCM token / APNS token
		DeviceID   string `json:"device_id"` // 设备唯一标识
		AppVersion string `json:"app_version"` // 应用版本
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
		return
	}
	
	pushService := service.GetNotificationPushService()
	device, err := pushService.RegisterDevice(
		userID,
		req.Platform,
		req.Token,
		req.DeviceID,
		req.AppVersion,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(device))
}

// unregisterDevice 注销推送设备
func unregisterDevice(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
		return
	}
	
	pushService := service.GetNotificationPushService()
	if err := pushService.UnregisterDevice(req.Token); err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK("注销成功"))
}

// listDevices 列出用户的推送设备
func listDevices(c *gin.Context) {
	userID := getUserID(c)
	
	var devices []models.PushDevice
	if err := db.DB().Where("user_id = ?", userID).Order("created_at DESC").Find(&devices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(devices))
}

// sendPushNotification 发送推送通知
func sendPushNotification(c *gin.Context) {
	userID := getUserID(c)
	
	var req struct {
		DeviceID *uint                  `json:"device_id"` // 可选：指定设备，nil表示所有设备
		Title    string                 `json:"title" binding:"required"`
		Body     string                 `json:"body" binding:"required"`
		Data     map[string]interface{} `json:"data"` // 额外数据
		Priority string                 `json:"priority"` // normal/high
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
		return
	}
	
	if req.Priority == "" {
		req.Priority = "normal"
	}
	
	pushService := service.GetNotificationPushService()
	if err := pushService.SendNotification(
		c.Request.Context(),
		userID,
		req.DeviceID,
		req.Title,
		req.Body,
		req.Data,
		req.Priority,
	); err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK("通知已发送"))
}

// listNotifications 列出推送通知历史
func listNotifications(c *gin.Context) {
	userID := getUserID(c)
	limit := parseIntDefault(c.Query("limit"), 20)
	
	var notifications []models.PushNotification
	if err := db.DB().Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&notifications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(notifications))
}

// getVAPIDKey 获取 VAPID 公钥（用于 Web Push API）
func getVAPIDKey(c *gin.Context) {
	// 从环境变量获取 VAPID 公钥
	vapidKey := os.Getenv("VAPID_PUBLIC_KEY")
	if vapidKey == "" {
		c.JSON(http.StatusNotFound, resp.ERR("VAPID公钥未配置"))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(map[string]string{
		"vapid_key": vapidKey,
	}))
}

