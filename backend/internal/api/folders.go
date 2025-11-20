package api

import (
	"fmt"
	"strings"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func mountFolders(g *gin.RouterGroup) {
	g.POST("/folders", createFolder)
	g.GET("/folders", listFolders)
	g.GET("/folders/:id", getFolder)
	g.PATCH("/folders/:id", updateFolder)
	g.DELETE("/folders/:id", deleteFolder)
	g.GET("/folders/:id/notes", listFolderNotes)
}

// createFolder 创建文件夹
func createFolder(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		ParentID *uint  `json:"parent_id"`
		Color    string `json:"color"`
		Icon     string `json:"icon"`
		Order    int    `json:"order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		c.JSON(400, resp.ERR("文件夹名称不能为空"))
		return
	}

	// 检查父文件夹是否存在
	if req.ParentID != nil && *req.ParentID > 0 {
		var parent models.Folder
		if err := db.DB().First(&parent, *req.ParentID).Error; err != nil {
			c.JSON(404, resp.ERR("父文件夹不存在"))
			return
		}
	}

	// 构建路径
	path := "/" + name
	if req.ParentID != nil && *req.ParentID > 0 {
		var parent models.Folder
		db.DB().First(&parent, *req.ParentID)
		if parent.Path != "" {
			path = parent.Path + path
		}
	}

	folder := models.Folder{
		Name:     name,
		ParentID: req.ParentID,
		Path:     path,
		Color:    req.Color,
		Icon:     req.Icon,
		Order:    req.Order,
	}

	if err := db.DB().Create(&folder).Error; err != nil {
		logger.LogError("create_folder_failed", err, map[string]interface{}{
			"name": name,
		})
		c.JSON(500, resp.ERR("创建文件夹失败: "+err.Error()))
		return
	}

	c.JSON(200, resp.OK(folder))
}

// listFolders 列出所有文件夹（树形结构）
func listFolders(c *gin.Context) {
	var folders []models.Folder
	if err := db.DB().Order("`order` ASC, name ASC").Find(&folders).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	// 构建树形结构
	folderMap := make(map[uint]*models.Folder)
	var rootFolders []*models.Folder

	for i := range folders {
		folderMap[folders[i].ID] = &folders[i]
	}

	for i := range folders {
		if folders[i].ParentID == nil || *folders[i].ParentID == 0 {
			rootFolders = append(rootFolders, &folders[i])
		}
	}

	c.JSON(200, resp.OK(gin.H{
		"folders":      folders,
		"tree":         rootFolders,
		"flat":         folders,
	}))
}

// getFolder 获取文件夹详情
func getFolder(c *gin.Context) {
	var id uint
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	var folder models.Folder
	if err := db.DB().Preload("Parent").First(&folder, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(404, resp.ERR("文件夹不存在"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 统计文件夹下的笔记数量
	var noteCount int64
	db.DB().Model(&models.Note{}).Where("folder_id = ?", id).Count(&noteCount)

	c.JSON(200, resp.OK(gin.H{
		"folder":    folder,
		"note_count": noteCount,
	}))
}

// updateFolder 更新文件夹
func updateFolder(c *gin.Context) {
	var id uint
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	var req struct {
		Name     string `json:"name"`
		ParentID *uint  `json:"parent_id"`
		Color    string `json:"color"`
		Icon     string `json:"icon"`
		Order    *int   `json:"order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	var folder models.Folder
	if err := db.DB().First(&folder, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(404, resp.ERR("文件夹不存在"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 防止将文件夹移动到自己的子文件夹
	if req.ParentID != nil && *req.ParentID > 0 {
		if *req.ParentID == id {
			c.JSON(400, resp.ERR("不能将文件夹移动到自身"))
			return
		}
		// 检查是否会形成循环
		if isDescendant(db.DB(), id, *req.ParentID) {
			c.JSON(400, resp.ERR("不能将文件夹移动到自己的子文件夹"))
			return
		}
	}

	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	if req.ParentID != nil {
		updates["parent_id"] = req.ParentID
		// 重新计算路径
		if *req.ParentID > 0 {
			var parent models.Folder
			if err := db.DB().First(&parent, *req.ParentID).Error; err == nil {
				updates["path"] = parent.Path + "/" + folder.Name
			}
		} else {
			updates["path"] = "/" + folder.Name
		}
	}
	if req.Color != "" {
		updates["color"] = req.Color
	}
	if req.Icon != "" {
		updates["icon"] = req.Icon
	}
	if req.Order != nil {
		updates["order"] = *req.Order
	}

	if err := db.DB().Model(&folder).Updates(updates).Error; err != nil {
		logger.LogError("update_folder_failed", err, map[string]interface{}{
			"folder_id": id,
		})
		c.JSON(500, resp.ERR("更新文件夹失败: "+err.Error()))
		return
	}

	// 重新加载
	db.DB().First(&folder, id)
	c.JSON(200, resp.OK(folder))
}

// deleteFolder 删除文件夹
func deleteFolder(c *gin.Context) {
	var id uint
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	var folder models.Folder
	if err := db.DB().First(&folder, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(404, resp.ERR("文件夹不存在"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 检查是否有子文件夹
	var childCount int64
	db.DB().Model(&models.Folder{}).Where("parent_id = ?", id).Count(&childCount)
	if childCount > 0 {
		c.JSON(400, resp.ERR("请先删除子文件夹"))
		return
	}

	// 检查是否有笔记
	var noteCount int64
	db.DB().Model(&models.Note{}).Where("folder_id = ?", id).Count(&noteCount)
	if noteCount > 0 {
		c.JSON(400, resp.ERR("文件夹中还有笔记，请先移动或删除笔记"))
		return
	}

	if err := db.DB().Delete(&folder).Error; err != nil {
		logger.LogError("delete_folder_failed", err, map[string]interface{}{
			"folder_id": id,
		})
		c.JSON(500, resp.ERR("删除文件夹失败: "+err.Error()))
		return
	}

	c.JSON(200, resp.OK(gin.H{
		"id":      id,
		"deleted": true,
	}))
}

// listFolderNotes 列出文件夹下的笔记
func listFolderNotes(c *gin.Context) {
	var id uint
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	var notes []models.Note
	if err := db.DB().Where("folder_id = ?", id).
		Order("is_pinned DESC, created_at DESC").
		Find(&notes).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	c.JSON(200, resp.OK(notes))
}

// isDescendant 检查target是否是ancestor的后代
func isDescendant(db *gorm.DB, ancestor, target uint) bool {
	if ancestor == target {
		return true
	}
	var folder models.Folder
	if err := db.First(&folder, target).Error; err != nil {
		return false
	}
	if folder.ParentID == nil || *folder.ParentID == 0 {
		return false
	}
	return isDescendant(db, ancestor, *folder.ParentID)
}





