package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"exobrain/backend/internal/service"
	"exobrain/backend/internal/util"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/trigger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type createReminderReq struct {
	NoteID         *uint                  `json:"note_id"`
	WhenAt         time.Time              `json:"when"`
	Text           string                 `json:"text" binding:"required"`
	Channel        string                 `json:"channel"`
	RepeatRule     string                 `json:"repeat_rule"`   // "daily", "weekly", "monthly", "yearly", ""
	RepeatConfig   map[string]interface{} `json:"repeat_config"` // 重复配置
	RepeatUntil    *time.Time             `json:"repeat_until"`  // 重复截止时间
	AdvanceMinutes int                    `json:"advance_minutes"` // 提前通知（分钟）
}

func mountReminders(g *gin.RouterGroup) {
	g.POST("/reminders", createReminder)
	g.GET("/reminders", listReminders)
	g.PATCH("/reminders/:id", updateReminder)
	g.DELETE("/reminders/:id", deleteReminder)

	// P1 新增：客户端拉取"到点"的提醒（并标记 SentAt，防止重复推送）
	g.POST("/reminders/pull", pullDueReminders)

	// P1 新增：提醒操作
	g.POST("/reminders/:id/ack", ackReminder)       // 已展示（若你想显示后再标记）
	g.POST("/reminders/:id/done", doneReminder)     // 设为完成
	g.POST("/reminders/:id/snooze", snoozeReminder) // 延后N分钟（默认10）
	
	// 自然语言时间解析
	g.POST("/reminders/parse-time", parseNaturalTime)
}

// parseNaturalTime 解析自然语言时间
func parseNaturalTime(c *gin.Context) {
	var req struct {
		Text string `json:"text" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	now := time.Now()
	loc := now.Location()
	
	// 使用 chat_agent.go 中的 extractReminderFromText 函数
	// 但我们需要将其导出或复制逻辑
	when, content, found := extractReminderFromTextForAPI(req.Text, now, loc)
	
	if !found || when == nil {
		c.JSON(200, resp.OK(gin.H{
			"found": false,
			"message": "无法解析时间，请使用格式：2025-11-30 09:00 或 明天下午3点",
		}))
		return
	}

	// 转换为本地时区的 RFC3339 格式
	whenLocal := util.ToLocal(*when)
	
	c.JSON(200, resp.OK(gin.H{
		"found": true,
		"when": util.FormatRFC3339Local(whenLocal),
		"when_display": whenLocal.Format("2006-01-02 15:04"),
		"content": content,
	}))
}

// extractReminderFromTextForAPI 从 chat_agent.go 复制的函数，用于API
func extractReminderFromTextForAPI(text string, base time.Time, loc *time.Location) (when *time.Time, content string, found bool) {
	s := strings.TrimSpace(text)
	if s == "" {
		return nil, "", false
	}
	s = strings.ReplaceAll(s, "：", ":")
	s = strings.ReplaceAll(s, "，", ",")
	s = strings.ReplaceAll(s, "。", " ")
	low := strings.ToLower(s)

	// 相对天数
	days := 0
	switch {
	case strings.Contains(s, "大后天"):
		days = 3
	case strings.Contains(s, "后天"):
		days = 2
	case strings.Contains(s, "明天"):
		days = 1
	case strings.Contains(s, "今天"):
		days = 0
	}

	// 周几
	wdMap := map[rune]time.Weekday{
		'一': time.Monday, '二': time.Tuesday, '三': time.Wednesday, '四': time.Thursday,
		'五': time.Friday, '六': time.Saturday, '日': time.Sunday, '天': time.Sunday,
	}
	var targetWD *time.Weekday
	if m := regexp.MustCompile(`(?:周|星期)\s*([一二三四五六日天])`).FindStringSubmatch(s); len(m) == 2 {
		if wd, ok := wdMap[[]rune(m[1])[0]]; ok {
			targetWD = &wd
		}
	}

	// 时分
	ampm := 0 // 0=未知, +12=下午/晚上
	if strings.Contains(s, "下午") || strings.Contains(s, "晚上") || strings.Contains(low, "pm") {
		ampm = 12
	}
	hh, mm, hasHM := 9, 0, false
	if m := regexp.MustCompile(`(\d{1,2})[:：点时]?(\d{1,2})?`).FindStringSubmatch(s); len(m) >= 2 {
		if v, _ := strconv.Atoi(m[1]); v >= 0 && v <= 23 {
			hh = v
			hasHM = true
		}
		if len(m) >= 3 && m[2] != "" {
			if v, _ := strconv.Atoi(m[2]); v >= 0 && v <= 59 {
				mm = v
			}
		}
	}
	if strings.Contains(s, "半") && !strings.Contains(s, ":") {
		mm = 30
		hasHM = true
	} else if strings.Contains(s, "一刻") {
		mm = 15
		hasHM = true
	} else if strings.Contains(s, "三刻") {
		mm = 45
		hasHM = true
	}
	if ampm == 12 && !hasHM {
		hh, mm, hasHM = 15, 0, true // 仅出现"下午/晚上"时默认 15:00
	}

	base = base.In(loc)
	d := time.Date(base.Year(), base.Month(), base.Day(), 9, 0, 0, 0, loc)
	if targetWD != nil {
		diff := (int(*targetWD) - int(base.Weekday()) + 7) % 7
		if diff == 0 {
			diff = 7 // 如果就是今天，推到下周
		}
		d = d.AddDate(0, 0, diff)
	} else {
		d = d.AddDate(0, 0, days)
	}
	if hasHM {
		if ampm == 12 && hh < 12 {
			hh += 12
		}
		d = time.Date(d.Year(), d.Month(), d.Day(), hh, mm, 0, 0, loc)
	}
	
	// 没任何时间线索就认为没命中
	if days == 0 && targetWD == nil && !hasHM {
		// 尝试使用 util.ParseWhen 解析标准格式
		if t, err := util.ParseWhen(s); err == nil {
			return &t, s, true
		}
		return nil, "", false
	}
	return &d, s, true
}

func createReminder(c *gin.Context) {
	var req createReminderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}
	ch := req.Channel
	if ch == "" {
		ch = "app"
	}
	
	// 解析重复配置
	var repeatConfig service.RepeatConfig
	if req.RepeatConfig != nil {
		// 将 map 转换为 RepeatConfig
		if interval, ok := req.RepeatConfig["interval"].(float64); ok {
			repeatConfig.Interval = int(interval)
		}
		if weekdays, ok := req.RepeatConfig["weekdays"].([]interface{}); ok {
			repeatConfig.Weekdays = make([]int, 0, len(weekdays))
			for _, wd := range weekdays {
				if wdFloat, ok := wd.(float64); ok {
					repeatConfig.Weekdays = append(repeatConfig.Weekdays, int(wdFloat))
				}
			}
		}
		if day, ok := req.RepeatConfig["day"].(float64); ok {
			dayInt := int(day)
			repeatConfig.Day = &dayInt
		}
		if maxCount, ok := req.RepeatConfig["max_count"].(float64); ok {
			maxCountInt := int(maxCount)
			repeatConfig.MaxCount = &maxCountInt
		}
	}

	// 如果有重复规则，使用 CreateRepeatingReminder
	var r *models.Reminder
	var err error
	if req.RepeatRule != "" {
		r, err = service.CreateRepeatingReminder(service.CreateReminderInput{
			NoteID:         req.NoteID,
			When:           req.WhenAt,
			Text:           req.Text,
			Channel:        ch,
			Status:         "pending",
			AdvanceMinutes: req.AdvanceMinutes,
		}, req.RepeatRule, repeatConfig, req.RepeatUntil)
	} else {
		// 普通提醒
		r, err = service.CreateReminder(service.CreateReminderInput{
			NoteID:         req.NoteID,
			When:           req.WhenAt,
			Text:           req.Text,
			Channel:        ch,
			Status:         "pending",
			AdvanceMinutes: req.AdvanceMinutes,
	})
	}
	
	if err != nil {
		logger.LogError("reminders_create_failed", err, map[string]interface{}{
			"when":        req.WhenAt.Format("2006-01-02 15:04"),
			"text":        req.Text,
			"channel":     ch,
			"repeat_rule": req.RepeatRule,
		})
		c.JSON(500, resp.ERR("创建提醒失败: "+err.Error()))
		return
	}

		localizeReminderTimes(r)
	
	// 触发提醒创建事件
	_ = trigger.TriggerEvent("reminder.created", map[string]interface{}{
		"reminder_id": r.ID,
		"text":        r.Text,
		"when_at":     r.WhenAt,
		"channel":     r.Channel,
		"note_id":     r.NoteID,
	})

	c.JSON(200, resp.OK(r))
}

func listReminders(c *gin.Context) {
	var items []models.Reminder
	// 时间越靠后的（未来的）往上排，使用 DESC 降序
	if err := db.DB().Order("when_at DESC").Limit(200).Find(&items).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	localizeReminderList(items)

	c.JSON(200, resp.OK(items))
}

// ---------- P1：轮询拉取到点提醒（并标记 sent_at，防止重复） ----------

type pullReq struct {
	Limit    int  `json:"limit"`    // 一次最多拉多少条，默认 5
	Cooldown int  `json:"cooldown"` // 同一提醒两次推送的冷却秒数，默认60
	Claim    bool `json:"claim"`    // 是否标记 sent_at，默认 true
}

func pullDueReminders(c *gin.Context) {
	var req pullReq
	if err := c.ShouldBindJSON(&req); err != nil {
		// 兼容空 body
		req = pullReq{}
	}
	if req.Limit <= 0 || req.Limit > 20 {
		req.Limit = 5
	}
	if req.Cooldown <= 0 {
		req.Cooldown = 60
	}
	if req.Claim == false {
		req.Claim = true
	}

	now := time.Now()
	cool := now.Add(-time.Duration(req.Cooldown) * time.Second)

	var items []models.Reminder
	// 选出：到点（或提前通知时间到） & 待办 & app 通道 & 未发送过或冷却已过
	// 提前通知逻辑：如果 advance_minutes > 0，则在 when_at - advance_minutes 时通知
	// 使用 CASE WHEN 计算实际通知时间
	if err := db.DB().
		Where("channel = ? AND status = ?", "app", "pending").
		Where("(sent_at IS NULL OR sent_at < ?)", cool).
		Where("(when_at <= ? OR (advance_minutes > 0 AND DATE_SUB(when_at, INTERVAL advance_minutes MINUTE) <= ?))", now, now).
		Order("when_at ASC").
		Limit(req.Limit).
		Find(&items).Error; err != nil {
		// 如果上面的 SQL 语法不支持（如 SQLite），回退到简单查询
		// 在应用层过滤提前通知
		if err := db.DB().
			Where("channel = ? AND status = ? AND when_at <= ? AND (sent_at IS NULL OR sent_at < ?)",
				"app", "pending", now.Add(24*time.Hour), cool).
			Order("when_at ASC").
			Limit(req.Limit * 2).
		Find(&items).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
		}
		// 过滤：只保留到点或提前通知时间到的提醒
		filtered := make([]models.Reminder, 0)
		for _, item := range items {
			notifyTime := util.ToLocal(item.WhenAt)
			if item.AdvanceMinutes > 0 {
				notifyTime = notifyTime.Add(-time.Duration(item.AdvanceMinutes) * time.Minute)
			}
			if notifyTime.Before(now) || notifyTime.Equal(now) {
				filtered = append(filtered, item)
				if len(filtered) >= req.Limit {
					break
				}
			}
		}
		items = filtered
	}

	// 标记 sent_at，避免下一轮重复拉到（轻量并发足够用）
	if req.Claim && len(items) > 0 {
		for i := range items {
			if items[i].SentAt == nil || items[i].SentAt.Before(cool) {
				ts := now
				items[i].SentAt = &ts
				_ = db.DB().Model(&models.Reminder{}).
					Where("id = ? AND status = ? AND (sent_at IS NULL OR sent_at < ?)", items[i].ID, "pending", cool).
					Update("sent_at", ts).Error
			}
		}
	}

	localizeReminderList(items)

	c.JSON(200, resp.OK(items))
}

// ---------- P1：操作接口 ----------

func ackReminder(c *gin.Context) {
	id := c.Param("id")
	ts := time.Now()
	if err := db.DB().Model(&models.Reminder{}).
		Where("id = ? AND status = ?", id, "pending").
		Update("sent_at", ts).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}
	c.JSON(200, resp.OK(map[string]any{"id": id, "sent_at": ts}))
}

type snoozeReq struct {
	Minutes int `json:"minutes"`
}

func snoozeReminder(c *gin.Context) {
	id := c.Param("id")
	var req snoozeReq
	_ = c.ShouldBindJSON(&req)
	if req.Minutes <= 0 {
		req.Minutes = 10
	}
	// 延后：when_at += minutes，清空 sent_at
	if err := db.DB().Model(&models.Reminder{}).
		Where("id = ? AND status = ?", id, "pending").
		Updates(map[string]any{
			"when_at": gorm.Expr("DATE_ADD(when_at, INTERVAL ? MINUTE)", req.Minutes),
			"sent_at": nil,
		}).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}
	c.JSON(200, resp.OK(map[string]any{"id": id, "snoozed_minutes": req.Minutes}))
}

func doneReminder(c *gin.Context) {
	id := c.Param("id")
	var reminderID uint
	if _, err := fmt.Sscan(id, &reminderID); err != nil || reminderID == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	// 先检查提醒是否存在以及是否是重复提醒
	var reminder models.Reminder
	if err := db.DB().First(&reminder, reminderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, resp.ERR("not found"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 更新状态为完成
	if err := db.DB().Model(&reminder).
		Updates(map[string]any{"status": "done"}).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}

	// 如果是重复提醒，生成下一个提醒
	if reminder.RepeatRule != "" {
		if err := service.GenerateNextReminder(reminderID); err != nil {
			logger.LogWarn("generate_next_reminder_failed", map[string]interface{}{
				"reminder_id": reminderID,
				"error":       err.Error(),
			})
			// 不返回错误，提醒已完成即可
		}
	}
	
	// 触发提醒完成事件
	_ = trigger.TriggerEvent("reminder.done", map[string]interface{}{
		"reminder_id": reminderID,
		"text":        reminder.Text,
		"when_at":     reminder.WhenAt,
	})

	c.JSON(200, resp.OK(map[string]any{"id": reminderID, "status": "done"}))
}

func updateReminder(c *gin.Context) {
	var id uint
	if _, err := fmt.Sscan(c.Param("id"), &id); err != nil || id == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	var req struct {
		When         *time.Time             `json:"when"`
		Text         string                 `json:"text"`
		Channel      string                 `json:"channel"`
		Status       string                 `json:"status"`
		RepeatRule   string                 `json:"repeat_rule"`
		RepeatConfig map[string]interface{} `json:"repeat_config"`
		RepeatUntil  *time.Time             `json:"repeat_until"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	// 检查提醒是否存在
	var reminder models.Reminder
	if err := db.DB().First(&reminder, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, resp.ERR("not found"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 准备更新字段
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}
	needReExtract := false

	if req.When != nil && !req.When.IsZero() {
		updates["when_at"] = util.ToUTC(*req.When)
	}
	if req.Text != "" {
		updates["text"] = req.Text
		needReExtract = true
	}
	if req.Channel != "" {
		updates["channel"] = req.Channel
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	// 处理重复提醒配置
	if req.RepeatRule != "" {
		// 解析重复配置
		var repeatConfig service.RepeatConfig
		if req.RepeatConfig != nil {
			if interval, ok := req.RepeatConfig["interval"].(float64); ok {
				repeatConfig.Interval = int(interval)
			}
			if weekdays, ok := req.RepeatConfig["weekdays"].([]interface{}); ok {
				repeatConfig.Weekdays = make([]int, 0, len(weekdays))
				for _, wd := range weekdays {
					if wdFloat, ok := wd.(float64); ok {
						repeatConfig.Weekdays = append(repeatConfig.Weekdays, int(wdFloat))
					}
				}
			}
			if day, ok := req.RepeatConfig["day"].(float64); ok {
				dayInt := int(day)
				repeatConfig.Day = &dayInt
			}
			if maxCount, ok := req.RepeatConfig["max_count"].(float64); ok {
				maxCountInt := int(maxCount)
				repeatConfig.MaxCount = &maxCountInt
			}
		}

		// 计算下次触发时间
		var baseTime time.Time
		if req.When != nil && !req.When.IsZero() {
			baseTime = *req.When
		} else {
			baseTime = util.ToLocal(reminder.WhenAt)
		}

		nextOccurrence, err := service.CalculateNextOccurrence(req.RepeatRule, repeatConfig, baseTime)
		if err != nil {
			logger.LogWarn("calculate_next_occurrence_failed", map[string]interface{}{
				"reminder_id": id,
				"error":       err.Error(),
			})
		} else {
			// 检查是否超过截止时间
			if req.RepeatUntil != nil && nextOccurrence != nil && nextOccurrence.After(*req.RepeatUntil) {
				nextOccurrence = nil
			}

			configJSON, _ := json.Marshal(repeatConfig)
			updates["repeat_rule"] = req.RepeatRule
			updates["repeat_config"] = configJSON
			updates["repeat_until"] = req.RepeatUntil
			updates["next_occurrence"] = nextOccurrence
		}
	} else if req.RepeatRule == "" && req.RepeatConfig == nil {
		// 如果明确设置为空字符串，表示取消重复
		updates["repeat_rule"] = ""
		updates["repeat_config"] = nil
		updates["repeat_until"] = nil
		updates["next_occurrence"] = nil
	}

	// 更新提醒
	if err := db.DB().Model(&reminder).Updates(updates).Error; err != nil {
		logger.LogError("update_reminder_failed", err, map[string]interface{}{
			"reminder_id": id,
		})
		c.JSON(500, resp.ERR("更新提醒失败: "+err.Error()))
		return
	}

	// 重新加载提醒以获取最新数据
	if err := db.DB().First(&reminder, id).Error; err != nil {
		c.JSON(500, resp.ERR("获取更新后的提醒失败: "+err.Error()))
		return
	}

	// 如果内容更新，重新建立知识图谱关联
	if needReExtract {
		// 先删除旧的关联边
		_ = db.DB().Where("(from_type = ? AND from_id = ?) OR (to_type = ? AND to_id = ?)",
			"reminder", id, "reminder", id).Delete(&models.Edge{}).Error
		
		// 重新建立知识图谱关联
		service.AutoEdgesForReminder(reminder.ID, reminder.NoteID, req.Text)
	}

	localizeReminderTimes(&reminder)

	c.JSON(200, resp.OK(reminder))
}

func deleteReminder(c *gin.Context) {
	id := c.Param("id")
	var reminderID uint
	if _, err := fmt.Sscan(id, &reminderID); err != nil || reminderID == 0 {
		c.JSON(400, resp.ERR("bad id"))
		return
	}

	// 检查提醒是否存在
	var reminder models.Reminder
	if err := db.DB().First(&reminder, reminderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, resp.ERR("not found"))
		} else {
			c.JSON(500, resp.ERR(err.Error()))
		}
		return
	}

	// 删除提醒（硬删除，同时删除关联的知识图谱边）
	err := db.DB().Transaction(func(tx *gorm.DB) error {
		// 删除关联的知识图谱边
		_ = tx.Where("(from_type = ? AND from_id = ?) OR (to_type = ? AND to_id = ?)",
			"reminder", reminderID, "reminder", reminderID).Delete(&models.Edge{}).Error

		// 删除提醒
		if err := tx.Delete(&reminder).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		logger.LogError("delete_reminder_failed", err, map[string]interface{}{
			"reminder_id": reminderID,
		})
		c.JSON(500, resp.ERR("删除提醒失败: "+err.Error()))
		return
	}

	c.JSON(200, resp.OK(map[string]interface{}{
		"id":      reminderID,
		"deleted": true,
	}))
}

func createReminderDB(when time.Time, text string, noteID *uint) error {
	_, err := service.CreateReminder(service.CreateReminderInput{
		When:    when,
		Text:    text,
		NoteID:  noteID,
		Channel: "app", // 聊天/本地自动创建走 app 渠道
		// Status 留空默认为 pending
	})
	return err
}
