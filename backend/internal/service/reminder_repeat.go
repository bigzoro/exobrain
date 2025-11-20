package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/util"

	"gorm.io/gorm"
)

// CreateReminderInput 把"创建提醒"需要的字段统一起来，所有入口都走这一个结构。
type CreateReminderInput struct {
	// 什么时候提醒（建议是本地时间，函数内部会统一转为 UTC）
	When time.Time

	// 提醒内容
	Text string

	// 关联的 Note（可选）
	NoteID *uint

	// 渠道：app / none / email …，留空则默认 app
	Channel string

	// 状态：pending / done / canceled，留空则默认 pending
	Status string

	// 重复提醒相关（可选）
	RepeatRule   string     // "daily", "weekly", "monthly", "yearly", "" (空表示不重复)
	RepeatConfig RepeatConfig // 重复配置
	RepeatUntil  *time.Time  // 重复截止时间（可选）
	
	// 提前通知（分钟）
	AdvanceMinutes int // 提前N分钟通知，0表示不提前
}

// CreateReminder 统一的创建提醒入口：负责默认值、写库与自动建图。
// 所有手动 / 自动 / Agent 工具创建的 Reminder，最终都应该走到这里。
// 使用事务保证数据一致性：创建提醒和建立知识图谱关联是原子操作。
func CreateReminder(in CreateReminderInput) (*models.Reminder, error) {
	text := strings.TrimSpace(in.Text)
	if text == "" {
		return nil, fmt.Errorf("empty reminder text")
	}
	if in.When.IsZero() {
		return nil, fmt.Errorf("empty reminder time")
	}

	ch := strings.TrimSpace(in.Channel)
	if ch == "" {
		ch = "app"
	}
	st := strings.TrimSpace(in.Status)
	if st == "" {
		st = "pending"
	}

	// 统一转为 UTC 存库
	whenUTC := util.ToUTC(in.When)

	var r *models.Reminder
	err := db.DB().Transaction(func(tx *gorm.DB) error {
		r = &models.Reminder{
			NoteID:         in.NoteID,
			WhenAt:         whenUTC,
			Text:           text,
			Channel:        ch,
			Status:         st,
			AdvanceMinutes: in.AdvanceMinutes,
		}
		if err := tx.Create(r).Error; err != nil {
			logger.LogError("create_reminder_db_failed", err, map[string]interface{}{
				"when":    in.When.Format("2006-01-02 15:04"),
				"text":    text,
				"channel": ch,
			})
			return fmt.Errorf("创建提醒失败: %w", err)
		}

		// 在事务中自动建图：reminder -> person / note
		if err := AutoEdgesForReminderTx(tx, r.ID, r.NoteID, r.Text); err != nil {
			logger.LogWarn("create_reminder_edges_failed", map[string]interface{}{
				"reminder_id": r.ID,
				"error":       err.Error(),
			})
			// 不返回错误，提醒创建成功即可，图谱关联失败不影响提醒
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return r, nil
}

// RepeatConfig 重复提醒配置
type RepeatConfig struct {
	// 对于 daily: Interval 表示每N天（默认1）
	// 对于 weekly: Interval 表示每N周（默认1），Weekdays 表示周几（0=周日, 1=周一...）
	// 对于 monthly: Interval 表示每N月（默认1），Day 表示每月几号（1-31）
	// 对于 yearly: Interval 表示每N年（默认1）
	Interval int      `json:"interval,omitempty"` // 间隔（每N天/周/月/年）
	Weekdays []int    `json:"weekdays,omitempty"`  // 周几（仅用于weekly，0=周日, 1=周一...）
	Day      *int     `json:"day,omitempty"`       // 每月几号（仅用于monthly，1-31）
	MaxCount *int     `json:"max_count,omitempty"` // 最大重复次数（可选）
}

// CalculateNextOccurrence 计算下次触发时间
func CalculateNextOccurrence(rule string, config RepeatConfig, currentTime time.Time) (*time.Time, error) {
	if rule == "" {
		return nil, nil // 不重复
	}

	// 设置默认间隔
	if config.Interval <= 0 {
		config.Interval = 1
	}

	var nextTime time.Time

	switch rule {
	case "daily":
		// 每天：在当前时间基础上加N天
		nextTime = currentTime.AddDate(0, 0, config.Interval)

	case "weekly":
		// 每周：找到下一个符合条件的周几
		if len(config.Weekdays) == 0 {
			// 如果没有指定周几，默认使用当前是周几
			weekday := int(currentTime.Weekday())
			config.Weekdays = []int{weekday}
		}
		// 找到下一个符合条件的周几
		nextTime = findNextWeekday(currentTime, config.Weekdays, config.Interval)

	case "monthly":
		// 每月：在当前时间基础上加N个月，保持日期
		nextTime = currentTime.AddDate(0, config.Interval, 0)
		// 如果指定了日期，使用指定日期
		if config.Day != nil {
			// 确保日期有效（处理2月30日等情况）
			year, month, _ := nextTime.Date()
			day := *config.Day
			// 获取该月的最大天数
			maxDay := time.Date(year, month+1, 0, 0, 0, 0, 0, nextTime.Location()).Day()
			if day > maxDay {
				day = maxDay
			}
			nextTime = time.Date(year, month, day, nextTime.Hour(), nextTime.Minute(), nextTime.Second(), 0, nextTime.Location())
		}

	case "yearly":
		// 每年：在当前时间基础上加N年
		nextTime = currentTime.AddDate(config.Interval, 0, 0)

	default:
		return nil, fmt.Errorf("unsupported repeat rule: %s", rule)
	}

	return &nextTime, nil
}

// findNextWeekday 找到下一个符合条件的周几
func findNextWeekday(current time.Time, weekdays []int, interval int) time.Time {
	// 将周几排序
	weekdayMap := make(map[int]bool)
	for _, wd := range weekdays {
		weekdayMap[wd] = true
	}

	// 先找本周内是否有符合条件的周几
	for i := 1; i <= 7; i++ {
		nextDay := current.AddDate(0, 0, i)
		nextWeekday := int(nextDay.Weekday())
		if weekdayMap[nextWeekday] {
			// 如果找到了，检查是否在间隔周内
			weeksDiff := (nextDay.YearDay() - current.YearDay()) / 7
			if weeksDiff < interval {
				// 需要等到间隔周
				return nextDay.AddDate(0, 0, (interval-weeksDiff)*7)
			}
			return nextDay
		}
	}

	// 如果本周没找到，找下一周
	nextWeek := current.AddDate(0, 0, 7*interval)
	for i := 0; i < 7; i++ {
		checkDay := nextWeek.AddDate(0, 0, i)
		checkWeekday := int(checkDay.Weekday())
		if weekdayMap[checkWeekday] {
			return checkDay
		}
	}

	// 默认返回一周后
	return current.AddDate(0, 0, 7*interval)
}

// CreateRepeatingReminder 创建重复提醒
func CreateRepeatingReminder(in CreateReminderInput, repeatRule string, repeatConfig RepeatConfig, repeatUntil *time.Time) (*models.Reminder, error) {
	// 先创建第一个提醒
	r, err := CreateReminder(in)
	if err != nil {
		return nil, err
	}

	// 如果设置了重复规则，更新提醒的重复信息
	if repeatRule != "" {
		configJSON, err := json.Marshal(repeatConfig)
		if err != nil {
			return nil, fmt.Errorf("序列化重复配置失败: %w", err)
		}

		// 计算下次触发时间
		nextOccurrence, err := CalculateNextOccurrence(repeatRule, repeatConfig, in.When)
		if err != nil {
			return nil, fmt.Errorf("计算下次触发时间失败: %w", err)
		}

		// 检查是否超过截止时间
		if repeatUntil != nil && nextOccurrence != nil && nextOccurrence.After(*repeatUntil) {
			nextOccurrence = nil
		}

		// 检查是否超过最大次数
		if repeatConfig.MaxCount != nil && *repeatConfig.MaxCount <= 1 {
			nextOccurrence = nil
		}

		// 更新提醒的重复信息
		updates := map[string]interface{}{
			"repeat_rule":     repeatRule,
			"repeat_config":   configJSON,
			"next_occurrence": nextOccurrence,
			"repeat_until":    repeatUntil,
			"repeat_count":    0,
		}

		if err := db.DB().Model(r).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("更新重复提醒信息失败: %w", err)
		}

		// 重新加载以获取更新后的数据
		if err := db.DB().First(r, r.ID).Error; err != nil {
			return nil, fmt.Errorf("重新加载提醒失败: %w", err)
		}
	}

	return r, nil
}

// GenerateNextReminder 当提醒完成时，生成下一个重复提醒
func GenerateNextReminder(reminderID uint) error {
	var reminder models.Reminder
	if err := db.DB().First(&reminder, reminderID).Error; err != nil {
		return fmt.Errorf("查找提醒失败: %w", err)
	}

	// 如果不是重复提醒，直接返回
	if reminder.RepeatRule == "" || reminder.NextOccurrence == nil {
		return nil
	}

	// 检查是否超过截止时间
	if reminder.RepeatUntil != nil && reminder.NextOccurrence.After(*reminder.RepeatUntil) {
		return nil // 已超过截止时间，不再生成
	}

	// 解析重复配置
	var config RepeatConfig
	if len(reminder.RepeatConfig) > 0 {
		if err := json.Unmarshal(reminder.RepeatConfig, &config); err != nil {
			logger.LogWarn("parse_repeat_config_failed", map[string]interface{}{
				"reminder_id": reminderID,
				"error":       err.Error(),
			})
			return nil // 配置解析失败，不生成下一个
		}
	}

	// 检查是否超过最大次数
	if config.MaxCount != nil {
		if reminder.RepeatCount >= *config.MaxCount {
			return nil // 已达到最大次数
		}
	}

	// 计算下次触发时间（使用当前提醒的时间作为基准）
	currentTime := util.ToLocal(reminder.WhenAt)
	nextTime, err := CalculateNextOccurrence(reminder.RepeatRule, config, currentTime)
	if err != nil {
		logger.LogWarn("calculate_next_occurrence_failed", map[string]interface{}{
			"reminder_id": reminderID,
			"error":       err.Error(),
		})
		return nil
	}

	// 检查是否超过截止时间
	if reminder.RepeatUntil != nil && nextTime != nil && nextTime.After(*reminder.RepeatUntil) {
		return nil // 已超过截止时间
	}

	// 检查是否超过最大次数
	if config.MaxCount != nil && reminder.RepeatCount+1 >= *config.MaxCount {
		return nil // 下一个将是最后一个，不需要提前生成
	}

	// 创建下一个提醒实例
	parentID := reminder.ParentID
	if parentID == nil {
		// 如果当前提醒没有父ID，说明它是第一个，使用自己的ID作为父ID
		parentID = &reminder.ID
	}

	// 确定下次触发时间（使用本地时间）
	var nextWhen time.Time
	if nextTime != nil {
		nextWhen = util.ToLocal(*nextTime)
	} else {
		return nil // 没有下次触发时间
	}

	// 创建下一个提醒
	nextReminder := &models.Reminder{
		NoteID:        reminder.NoteID,
		WhenAt:        util.ToUTC(nextWhen),
		Text:           reminder.Text,
		Channel:        reminder.Channel,
		Status:         "pending",
		RepeatRule:     reminder.RepeatRule,
		RepeatConfig:   reminder.RepeatConfig,
		ParentID:       parentID,
		RepeatCount:    reminder.RepeatCount + 1,
		RepeatUntil:    reminder.RepeatUntil,
		NextOccurrence: nextTime,
	}

	// 在事务中创建下一个提醒并建立知识图谱关联
	err = db.DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(nextReminder).Error; err != nil {
			return fmt.Errorf("创建下一个提醒失败: %w", err)
		}

		// 建立知识图谱关联
		if err := AutoEdgesForReminderTx(tx, nextReminder.ID, nextReminder.NoteID, nextReminder.Text); err != nil {
			logger.LogWarn("create_next_reminder_edges_failed", map[string]interface{}{
				"reminder_id": nextReminder.ID,
				"error":       err.Error(),
			})
			// 不返回错误，提醒创建成功即可
		}

		return nil
	})

	if err != nil {
		return err
	}

	return nil
}

