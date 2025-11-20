package api

import (
	"encoding/json"
	"exobrain/backend/internal/cache"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
)

func mountTags(g *gin.RouterGroup) {
	g.GET("/tags", listTags)
	g.GET("/tags/stats", getTagStats)
	g.POST("/tags/:tag/color", setTagColor)
}

// listTags 获取所有标签（优化：使用数据库JSON函数和缓存）
func listTags(c *gin.Context) {
	// 尝试从缓存获取
	if tags, found := cache.GetCachedTags(); found {
		c.JSON(200, resp.OK(tags))
		return
	}

	var tags []string
	var err error

	// 使用数据库JSON函数直接提取标签，避免加载所有笔记
	if db.IsSQLite() {
		// SQLite JSON函数
		err = db.DB().Raw(`
			SELECT DISTINCT TRIM(value) as tag
			FROM notes, json_each(notes.tags)
			WHERE TRIM(value) != ''
			ORDER BY tag
		`).Scan(&tags).Error
	} else {
		// MySQL JSON函数 - 使用JSON_TABLE（MySQL 8.0+）或递归CTE
		// 如果MySQL版本不支持JSON_TABLE，回退到应用层处理
		var notes []struct {
			Tags datatypes.JSON `gorm:"column:tags"`
		}
		if err = db.DB().Model(&models.Note{}).
			Where("tags IS NOT NULL AND tags != '[]' AND tags != 'null'").
			Select("tags").Find(&notes).Error; err == nil {
			tagSet := make(map[string]bool)
			for _, note := range notes {
				if len(note.Tags) > 0 {
					var tagList []string
					if jsonErr := json.Unmarshal(note.Tags, &tagList); jsonErr == nil {
						for _, tag := range tagList {
							tag = strings.TrimSpace(tag)
							if tag != "" {
								tagSet[tag] = true
							}
						}
					}
				}
			}
			tags = make([]string, 0, len(tagSet))
			for tag := range tagSet {
				tags = append(tags, tag)
			}
		}
	}

	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	// 缓存结果
	cache.SetCachedTags(tags)

	c.JSON(200, resp.OK(tags))
}

// getTagStats 获取标签统计（优化：使用数据库聚合查询和缓存）
func getTagStats(c *gin.Context) {
	// 尝试从缓存获取
	if stats, found := cache.GetCachedTagStats(); found {
		c.JSON(200, resp.OK(stats))
		return
	}

	var stats []gin.H
	var err error

	// 使用数据库聚合查询
	if db.IsSQLite() {
		// SQLite: 使用json_each和GROUP BY
		type tagStat struct {
			Tag   string `gorm:"column:tag"`
			Count int    `gorm:"column:cnt"`
		}
		var tagStats []tagStat
		err = db.DB().Raw(`
			SELECT TRIM(value) as tag, COUNT(*) as cnt
			FROM notes, json_each(notes.tags)
			WHERE TRIM(value) != ''
			GROUP BY TRIM(value)
			ORDER BY cnt DESC, tag
		`).Scan(&tagStats).Error
		if err == nil {
			stats = make([]gin.H, 0, len(tagStats))
			for _, ts := range tagStats {
				stats = append(stats, gin.H{
					"tag":   ts.Tag,
					"count": ts.Count,
				})
			}
		}
	} else {
		// MySQL: 回退到应用层处理（MySQL的JSON聚合较复杂）
		var notes []struct {
			Tags datatypes.JSON `gorm:"column:tags"`
		}
		if err = db.DB().Model(&models.Note{}).
			Where("tags IS NOT NULL AND tags != '[]' AND tags != 'null'").
			Select("tags").Find(&notes).Error; err == nil {
			tagCount := make(map[string]int)
			for _, note := range notes {
				if len(note.Tags) > 0 {
					var tagList []string
					if jsonErr := json.Unmarshal(note.Tags, &tagList); jsonErr == nil {
						for _, tag := range tagList {
							tag = strings.TrimSpace(tag)
							if tag != "" {
								tagCount[tag]++
							}
						}
					}
				}
			}
			stats = make([]gin.H, 0, len(tagCount))
			for tag, count := range tagCount {
				stats = append(stats, gin.H{
					"tag":   tag,
					"count": count,
				})
			}
		}
	}

	if err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	// 缓存结果（转换为 []map[string]interface{}）
	statsMap := make([]map[string]interface{}, 0, len(stats))
	for _, s := range stats {
		statsMap = append(statsMap, map[string]interface{}{
			"tag":   s["tag"],
			"count": s["count"],
		})
	}
	cache.SetCachedTagStats(statsMap)

	c.JSON(200, resp.OK(stats))
}

// setTagColor 设置标签颜色（存储在 Setting 表中）
func setTagColor(c *gin.Context) {
	tag := c.Param("tag")
	var req struct {
		Color string `json:"color" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	// 存储标签颜色配置
	key := "tag_color_" + tag
	var setting models.Setting
	if err := db.DB().Where("key = ?", key).First(&setting).Error; err != nil {
		// 不存在则创建
		setting = models.Setting{
			Key:   key,
			Value: req.Color,
		}
		if err := db.DB().Create(&setting).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
	} else {
		// 存在则更新
		setting.Value = req.Color
		if err := db.DB().Save(&setting).Error; err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
	}

		// 使标签缓存失效
		cache.InvalidateTagsCache()

		c.JSON(200, resp.OK(gin.H{"tag": tag, "color": req.Color}))
}

