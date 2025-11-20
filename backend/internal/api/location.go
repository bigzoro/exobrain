package api

import (
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 挂载位置相关路由
func mountLocation(g *gin.RouterGroup, cfg *config.Config) {
	g.POST("/location/check", func(c *gin.Context) {
		handleCheckLocation(c)
	})
	g.POST("/location/save", func(c *gin.Context) {
		handleSaveLocation(c)
	})
	g.POST("/location/reminder", func(c *gin.Context) {
		handleCreateLocationReminder(c)
	})
	g.GET("/location/reminders", func(c *gin.Context) {
		handleListLocationReminders(c)
	})
	g.DELETE("/location/reminder/:id", func(c *gin.Context) {
		handleDeleteLocationReminder(c)
	})
	g.GET("/location/suggestions", func(c *gin.Context) {
		handleGetLocationSuggestions(c)
	})
	g.GET("/location/geocode", func(c *gin.Context) {
		handleGeocode(c, cfg)
	})
	g.GET("/location/forward-geocode", func(c *gin.Context) {
		handleForwardGeocode(c, cfg)
	})
	g.GET("/location/search-place", func(c *gin.Context) {
		handleSearchPlace(c, cfg)
	})
	g.GET("/location/route", func(c *gin.Context) {
		handleRoutePlanning(c, cfg)
	})
	g.GET("/location/nearby", func(c *gin.Context) {
		handleNearbySearch(c, cfg)
	})
}

// 检查位置提醒
func handleCheckLocation(c *gin.Context) {
	var req struct {
		Latitude  float64 `json:"latitude" binding:"required"`
		Longitude float64 `json:"longitude" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	triggered, err := service.CheckLocationReminders(req.Latitude, req.Longitude)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	// 返回触发的提醒信息
	result := make([]map[string]interface{}, 0, len(triggered))
	for _, lr := range triggered {
		item := map[string]interface{}{
			"id":          lr.ID,
			"reminder_id": lr.ReminderID,
			"location_id": lr.LocationID,
			"triggered_at": lr.TriggeredAt,
		}
		if lr.Reminder != nil {
			item["reminder"] = map[string]interface{}{
				"id":   lr.Reminder.ID,
				"text": lr.Reminder.Text,
			}
		}
		if lr.Location != nil {
			item["location"] = map[string]interface{}{
				"id":       lr.Location.ID,
				"name":     lr.Location.Name,
				"address":  lr.Location.Address,
				"distance": service.CalculateDistance(
					req.Latitude, req.Longitude,
					lr.Location.Latitude, lr.Location.Longitude,
				),
			}
		}
		result = append(result, item)
	}

	c.JSON(200, resp.OK(result))
}

// 保存位置信息
func handleSaveLocation(c *gin.Context) {
	var req struct {
		Latitude   float64 `json:"latitude" binding:"required"`
		Longitude  float64 `json:"longitude" binding:"required"`
		Address    string  `json:"address"`
		Name       string  `json:"name"`
		Type       string  `json:"type"` // note/reminder/person
		RelatedID  *uint   `json:"related_id"`
		Radius     float64 `json:"radius"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	location, err := service.SaveLocation(
		req.Latitude, req.Longitude,
		req.Address, req.Name, req.Type, req.RelatedID,
	)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	if req.Radius > 0 {
		location.Radius = req.Radius
		// 更新半径
		_ = db.DB().Model(location).Update("radius", req.Radius).Error
	}

	c.JSON(200, resp.OK(location))
}

// 创建位置提醒
func handleCreateLocationReminder(c *gin.Context) {
	var req struct {
		ReminderID uint `json:"reminder_id" binding:"required"`
		LocationID uint `json:"location_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	lr, err := service.CreateLocationReminder(req.ReminderID, req.LocationID)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(lr))
}

// 获取位置建议
func handleGetLocationSuggestions(c *gin.Context) {
	latStr := c.Query("lat")
	lonStr := c.Query("lon")
	radiusStr := c.DefaultQuery("radius", "1000")

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lon, err2 := strconv.ParseFloat(lonStr, 64)
	radius, err3 := strconv.ParseFloat(radiusStr, 64)

	if err1 != nil || err2 != nil || err3 != nil {
		c.JSON(400, resp.ERR("invalid lat/lon/radius"))
		return
	}

	suggestions, err := service.GetLocationSuggestions(lat, lon, radius)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(suggestions))
}

// 列出位置提醒
func handleListLocationReminders(c *gin.Context) {
	var locationReminders []models.LocationReminder
	if err := db.DB().
		Preload("Reminder").
		Preload("Location").
		Order("created_at DESC").
		Find(&locationReminders).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(locationReminders))
}

// 删除位置提醒
func handleDeleteLocationReminder(c *gin.Context) {
	id := c.Param("id")
	if err := db.DB().Delete(&models.LocationReminder{}, id).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(map[string]interface{}{"id": id}))
}

// 逆地理编码：根据经纬度获取地址
func handleGeocode(c *gin.Context, cfg *config.Config) {
	latStr := c.Query("lat")
	lonStr := c.Query("lon")

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lon, err2 := strconv.ParseFloat(lonStr, 64)

	if err1 != nil || err2 != nil {
		c.JSON(400, resp.ERR("invalid lat/lon"))
		return
	}

	result, err := service.ReverseGeocode(cfg, lat, lon)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(result))
}

// 地理编码：根据地址获取经纬度
func handleForwardGeocode(c *gin.Context, cfg *config.Config) {
	address := c.Query("address")
	if address == "" {
		c.JSON(400, resp.ERR("address parameter is required"))
		return
	}

	mapService := service.NewMapService(cfg)
	location, err := mapService.Geocode(c.Request.Context(), address)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(location))
}

// 地点搜索
func handleSearchPlace(c *gin.Context, cfg *config.Config) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(400, resp.ERR("keyword parameter is required"))
		return
	}

	var location *service.Location
	latStr := c.Query("lat")
	lonStr := c.Query("lon")
	if latStr != "" && lonStr != "" {
		lat, err1 := strconv.ParseFloat(latStr, 64)
		lon, err2 := strconv.ParseFloat(lonStr, 64)
		if err1 == nil && err2 == nil {
			location = &service.Location{
				Latitude:  lat,
				Longitude: lon,
			}
		}
	}

	radius := 1000
	if radiusStr := c.Query("radius"); radiusStr != "" {
		if r, err := strconv.Atoi(radiusStr); err == nil && r > 0 {
			radius = r
		}
	}

	mapService := service.NewMapService(cfg)
	places, err := mapService.SearchPlace(c.Request.Context(), keyword, location, radius)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(places))
}

// 路线规划
func handleRoutePlanning(c *gin.Context, cfg *config.Config) {
	originLatStr := c.Query("origin_lat")
	originLonStr := c.Query("origin_lon")
	destLatStr := c.Query("dest_lat")
	destLonStr := c.Query("dest_lon")
	modeStr := c.DefaultQuery("mode", "driving")

	if originLatStr == "" || originLonStr == "" || destLatStr == "" || destLonStr == "" {
		c.JSON(400, resp.ERR("origin_lat, origin_lon, dest_lat, dest_lon are required"))
		return
	}

	originLat, err1 := strconv.ParseFloat(originLatStr, 64)
	originLon, err2 := strconv.ParseFloat(originLonStr, 64)
	destLat, err3 := strconv.ParseFloat(destLatStr, 64)
	destLon, err4 := strconv.ParseFloat(destLonStr, 64)

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		c.JSON(400, resp.ERR("invalid coordinates"))
		return
	}

	origin := &service.Location{
		Latitude:  originLat,
		Longitude: originLon,
	}
	destination := &service.Location{
		Latitude:  destLat,
		Longitude: destLon,
	}

	mode := service.RouteMode(modeStr)
	mapService := service.NewMapService(cfg)
	route, err := mapService.RoutePlanning(c.Request.Context(), origin, destination, mode)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(route))
}

// 周边搜索
func handleNearbySearch(c *gin.Context, cfg *config.Config) {
	latStr := c.Query("lat")
	lonStr := c.Query("lon")
	keyword := c.Query("keyword")

	if latStr == "" || lonStr == "" {
		c.JSON(400, resp.ERR("lat and lon are required"))
		return
	}

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lon, err2 := strconv.ParseFloat(lonStr, 64)
	if err1 != nil || err2 != nil {
		c.JSON(400, resp.ERR("invalid lat/lon"))
		return
	}

	location := &service.Location{
		Latitude:  lat,
		Longitude: lon,
	}

	radius := 1000
	if radiusStr := c.Query("radius"); radiusStr != "" {
		if r, err := strconv.Atoi(radiusStr); err == nil && r > 0 {
			radius = r
		}
	}

	mapService := service.NewMapService(cfg)
	places, err := mapService.NearbySearch(c.Request.Context(), location, keyword, radius)
	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(places))
}

