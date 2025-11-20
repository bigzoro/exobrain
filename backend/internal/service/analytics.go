package service

import (
	"fmt"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// TimeUsageAnalysis 时间使用分析
type TimeUsageAnalysis struct {
	Period      string                 `json:"period"`       // day/week/month
	StartDate   time.Time              `json:"start_date"`  // 开始日期
	EndDate     time.Time              `json:"end_date"`    // 结束日期
	HourlyDist  []HourlyActivity       `json:"hourly_dist"`  // 每小时活动分布
	DailyDist   []DailyActivity        `json:"daily_dist"`   // 每天活动分布
	ActivityTypes []ActivityTypeStats  `json:"activity_types"` // 活动类型统计
	Efficiency   EfficiencyStats      `json:"efficiency"`   // 效率统计
}

// HourlyActivity 每小时活动
type HourlyActivity struct {
	Hour        int     `json:"hour"`         // 0-23
	NoteCount   int     `json:"note_count"`   // 笔记数量
	ReminderCount int   `json:"reminder_count"` // 提醒数量
	InteractionCount int `json:"interaction_count"` // 互动数量
	TotalCount  int     `json:"total_count"`  // 总数量
}

// DailyActivity 每天活动
type DailyActivity struct {
	Date        string  `json:"date"`         // YYYY-MM-DD
	NoteCount   int     `json:"note_count"`
	ReminderCount int   `json:"reminder_count"`
	InteractionCount int `json:"interaction_count"`
	TotalCount  int     `json:"total_count"`
}

// ActivityTypeStats 活动类型统计
type ActivityTypeStats struct {
	Type        string  `json:"type"`         // note/reminder/interaction
	Count       int     `json:"count"`        // 总数量
	Percentage  float64 `json:"percentage"`  // 占比
	AvgPerDay   float64 `json:"avg_per_day"` // 日均数量
}

// EfficiencyStats 效率统计
type EfficiencyStats struct {
	ReminderCompletionRate float64 `json:"reminder_completion_rate"` // 提醒完成率
	ReminderDelayRate      float64 `json:"reminder_delay_rate"`     // 提醒延迟率
	PromiseCompletionRate  float64 `json:"promise_completion_rate"` // 承诺完成率
	PromiseDelayRate       float64 `json:"promise_delay_rate"`      // 承诺延迟率
	AvgResponseTime        float64 `json:"avg_response_time"`       // 平均响应时间（小时）
}

// AnalyzeTimeUsage 分析时间使用情况
func AnalyzeTimeUsage(period string, days int) (*TimeUsageAnalysis, error) {
	now := time.Now()
	var startDate, endDate time.Time

	switch period {
	case "day":
		startDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		endDate = startDate.AddDate(0, 0, 1)
	case "week":
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7 // 周日作为一周的最后一天
		}
		startDate = now.AddDate(0, 0, -weekday+1)
		startDate = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, startDate.Location())
		endDate = startDate.AddDate(0, 0, 7)
	case "month":
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		endDate = startDate.AddDate(0, 1, 0)
	default:
		// 自定义天数
		startDate = now.AddDate(0, 0, -days)
		endDate = now
	}

	analysis := &TimeUsageAnalysis{
		Period:    period,
		StartDate: startDate,
		EndDate:   endDate,
	}

	// 分析每小时活动
	hourlyDist, err := analyzeHourlyDistribution(startDate, endDate)
	if err != nil {
		return nil, err
	}
	analysis.HourlyDist = hourlyDist

	// 分析每天活动
	dailyDist, err := analyzeDailyDistribution(startDate, endDate)
	if err != nil {
		return nil, err
	}
	analysis.DailyDist = dailyDist

	// 分析活动类型
	activityTypes, err := analyzeActivityTypes(startDate, endDate)
	if err != nil {
		return nil, err
	}
	analysis.ActivityTypes = activityTypes

	// 分析效率
	efficiency, err := analyzeEfficiency(startDate, endDate)
	if err != nil {
		return nil, err
	}
	analysis.Efficiency = efficiency

	return analysis, nil
}

// analyzeHourlyDistribution 分析每小时活动分布
func analyzeHourlyDistribution(startDate, endDate time.Time) ([]HourlyActivity, error) {
	var activities []HourlyActivity

	// 初始化24小时
	hourMap := make(map[int]*HourlyActivity)
	for i := 0; i < 24; i++ {
		hourMap[i] = &HourlyActivity{Hour: i}
	}

	// 统计笔记
	var notes []models.Note
	db.DB().Where("created_at >= ? AND created_at < ?", startDate, endDate).Find(&notes)
	for _, note := range notes {
		hour := note.CreatedAt.Hour()
		if h, ok := hourMap[hour]; ok {
			h.NoteCount++
			h.TotalCount++
		}
	}

	// 统计提醒
	var reminders []models.Reminder
	db.DB().Where("created_at >= ? AND created_at < ?", startDate, endDate).Find(&reminders)
	for _, reminder := range reminders {
		hour := reminder.CreatedAt.Hour()
		if h, ok := hourMap[hour]; ok {
			h.ReminderCount++
			h.TotalCount++
		}
	}

	// 统计互动（聊天截图）
	var interactions []models.Note
	db.DB().Where("created_at >= ? AND created_at < ? AND source = ?", startDate, endDate, "chatshot").Find(&interactions)
	for _, interaction := range interactions {
		hour := interaction.CreatedAt.Hour()
		if h, ok := hourMap[hour]; ok {
			h.InteractionCount++
			h.TotalCount++
		}
	}

	// 转换为数组
	for i := 0; i < 24; i++ {
		activities = append(activities, *hourMap[i])
	}

	return activities, nil
}

// analyzeDailyDistribution 分析每天活动分布
func analyzeDailyDistribution(startDate, endDate time.Time) ([]DailyActivity, error) {
	var activities []DailyActivity
	dayMap := make(map[string]*DailyActivity)

	// 统计笔记
	var notes []models.Note
	db.DB().Where("created_at >= ? AND created_at < ?", startDate, endDate).Find(&notes)
	for _, note := range notes {
		date := note.CreatedAt.Format("2006-01-02")
		if d, ok := dayMap[date]; ok {
			d.NoteCount++
			d.TotalCount++
		} else {
			dayMap[date] = &DailyActivity{
				Date:       date,
				NoteCount:  1,
				TotalCount: 1,
			}
		}
	}

	// 统计提醒
	var reminders []models.Reminder
	db.DB().Where("created_at >= ? AND created_at < ?", startDate, endDate).Find(&reminders)
	for _, reminder := range reminders {
		date := reminder.CreatedAt.Format("2006-01-02")
		if d, ok := dayMap[date]; ok {
			d.ReminderCount++
			d.TotalCount++
		} else {
			dayMap[date] = &DailyActivity{
				Date:          date,
				ReminderCount: 1,
				TotalCount:    1,
			}
		}
	}

	// 统计互动
	var interactions []models.Note
	db.DB().Where("created_at >= ? AND created_at < ? AND source = ?", startDate, endDate, "chatshot").Find(&interactions)
	for _, interaction := range interactions {
		date := interaction.CreatedAt.Format("2006-01-02")
		if d, ok := dayMap[date]; ok {
			d.InteractionCount++
			d.TotalCount++
		} else {
			dayMap[date] = &DailyActivity{
				Date:             date,
				InteractionCount: 1,
				TotalCount:       1,
			}
		}
	}

	// 转换为数组并按日期排序
	for _, activity := range dayMap {
		activities = append(activities, *activity)
	}

	return activities, nil
}

// analyzeActivityTypes 分析活动类型
func analyzeActivityTypes(startDate, endDate time.Time) ([]ActivityTypeStats, error) {
	var stats []ActivityTypeStats

	// 统计笔记
	var noteCount int64
	db.DB().Model(&models.Note{}).Where("created_at >= ? AND created_at < ?", startDate, endDate).Count(&noteCount)

	// 统计提醒
	var reminderCount int64
	db.DB().Model(&models.Reminder{}).Where("created_at >= ? AND created_at < ?", startDate, endDate).Count(&reminderCount)

	// 统计互动
	var interactionCount int64
	db.DB().Model(&models.Note{}).Where("created_at >= ? AND created_at < ? AND source = ?", startDate, endDate, "chatshot").Count(&interactionCount)

	total := float64(noteCount + reminderCount + interactionCount)
	days := endDate.Sub(startDate).Hours() / 24
	if days < 1 {
		days = 1
	}

	if noteCount > 0 {
		stats = append(stats, ActivityTypeStats{
			Type:       "note",
			Count:      int(noteCount),
			Percentage: float64(noteCount) / total * 100,
			AvgPerDay:  float64(noteCount) / days,
		})
	}

	if reminderCount > 0 {
		stats = append(stats, ActivityTypeStats{
			Type:       "reminder",
			Count:      int(reminderCount),
			Percentage: float64(reminderCount) / total * 100,
			AvgPerDay:  float64(reminderCount) / days,
		})
	}

	if interactionCount > 0 {
		stats = append(stats, ActivityTypeStats{
			Type:       "interaction",
			Count:      int(interactionCount),
			Percentage: float64(interactionCount) / total * 100,
			AvgPerDay:  float64(interactionCount) / days,
		})
	}

	return stats, nil
}

// analyzeEfficiency 分析效率
func analyzeEfficiency(startDate, endDate time.Time) (EfficiencyStats, error) {
	var stats EfficiencyStats

	// 提醒完成率和延迟率
	var totalReminders int64
	var completedReminders int64
	var delayedReminders int64
	db.DB().Model(&models.Reminder{}).
		Where("created_at >= ? AND created_at < ?", startDate, endDate).
		Count(&totalReminders)
	db.DB().Model(&models.Reminder{}).
		Where("created_at >= ? AND created_at < ? AND status = ?", startDate, endDate, "done").
		Count(&completedReminders)
	
	// 延迟提醒：已过期但未完成
	now := time.Now()
	db.DB().Model(&models.Reminder{}).
		Where("created_at >= ? AND created_at < ? AND when_at < ? AND status != ?", startDate, endDate, now, "done").
		Count(&delayedReminders)

	if totalReminders > 0 {
		stats.ReminderCompletionRate = float64(completedReminders) / float64(totalReminders) * 100
		stats.ReminderDelayRate = float64(delayedReminders) / float64(totalReminders) * 100
	}

	// 承诺完成率和延迟率
	var totalPromises int64
	var completedPromises int64
	var delayedPromises int64
	db.DB().Model(&models.Promise{}).
		Where("created_at >= ? AND created_at < ?", startDate, endDate).
		Count(&totalPromises)
	db.DB().Model(&models.Promise{}).
		Where("created_at >= ? AND created_at < ? AND status = ?", startDate, endDate, "done").
		Count(&completedPromises)
	db.DB().Model(&models.Promise{}).
		Where("created_at >= ? AND created_at < ? AND due_at < ? AND status != ?", startDate, endDate, now, "done").
		Count(&delayedPromises)

	if totalPromises > 0 {
		stats.PromiseCompletionRate = float64(completedPromises) / float64(totalPromises) * 100
		stats.PromiseDelayRate = float64(delayedPromises) / float64(totalPromises) * 100
	}

	// 平均响应时间（简化：基于提醒创建到完成的时间）
	var reminders []models.Reminder
	db.DB().Where("created_at >= ? AND created_at < ? AND status = ?", startDate, endDate, "done").
		Where("updated_at > created_at").
		Find(&reminders)
	
	if len(reminders) > 0 {
		var totalHours float64
		for _, r := range reminders {
			hours := r.UpdatedAt.Sub(r.CreatedAt).Hours()
			if hours > 0 {
				totalHours += hours
			}
		}
		stats.AvgResponseTime = totalHours / float64(len(reminders))
	}

	return stats, nil
}

// TrendAnalysis 趋势分析
type TrendAnalysis struct {
	Type        string      `json:"type"`         // note/reminder/contact/knowledge
	Period      string      `json:"period"`       // day/week/month
	StartDate   time.Time   `json:"start_date"`
	EndDate     time.Time   `json:"end_date"`
	DataPoints  []TrendPoint `json:"data_points"`  // 数据点
	GrowthRate  float64     `json:"growth_rate"`  // 增长率
	Trend       string      `json:"trend"`        // increasing/decreasing/stable
}

// TrendPoint 趋势数据点
type TrendPoint struct {
	Date  string  `json:"date"`  // YYYY-MM-DD
	Value int     `json:"value"` // 数值
	Label string  `json:"label"` // 标签
}

// AnalyzeTrend 分析数据趋势
func AnalyzeTrend(trendType, period string, days int) (*TrendAnalysis, error) {
	now := time.Now()
	startDate := now.AddDate(0, 0, -days)
	endDate := now

	analysis := &TrendAnalysis{
		Type:      trendType,
		Period:    period,
		StartDate: startDate,
		EndDate:   endDate,
	}

	var dataPoints []TrendPoint

	switch trendType {
	case "note":
		dataPoints, _ = analyzeNoteTrend(startDate, endDate, period)
	case "reminder":
		dataPoints, _ = analyzeReminderTrend(startDate, endDate, period)
	case "contact":
		dataPoints, _ = analyzeContactTrend(startDate, endDate, period)
	case "knowledge":
		dataPoints, _ = analyzeKnowledgeTrend(startDate, endDate, period)
	}

	analysis.DataPoints = dataPoints

	// 计算增长率和趋势
	if len(dataPoints) >= 2 {
		first := dataPoints[0].Value
		last := dataPoints[len(dataPoints)-1].Value
		if first > 0 {
			analysis.GrowthRate = (float64(last) - float64(first)) / float64(first) * 100
		}
		
		if analysis.GrowthRate > 5 {
			analysis.Trend = "increasing"
		} else if analysis.GrowthRate < -5 {
			analysis.Trend = "decreasing"
		} else {
			analysis.Trend = "stable"
		}
	}

	return analysis, nil
}

// analyzeNoteTrend 分析笔记趋势
func analyzeNoteTrend(startDate, endDate time.Time, period string) ([]TrendPoint, error) {
	var points []TrendPoint
	dayMap := make(map[string]int)

	var notes []models.Note
	db.DB().Where("created_at >= ? AND created_at < ?", startDate, endDate).Find(&notes)
	
	for _, note := range notes {
		var dateKey string
		switch period {
		case "day":
			dateKey = note.CreatedAt.Format("2006-01-02")
		case "week":
			year, week := note.CreatedAt.ISOWeek()
			dateKey = fmt.Sprintf("%d-W%02d", year, week)
		case "month":
			dateKey = note.CreatedAt.Format("2006-01")
		default:
			dateKey = note.CreatedAt.Format("2006-01-02")
		}
		dayMap[dateKey]++
	}

	for date, count := range dayMap {
		points = append(points, TrendPoint{
			Date:  date,
			Value: count,
			Label: date,
		})
	}

	return points, nil
}

// analyzeReminderTrend 分析提醒趋势
func analyzeReminderTrend(startDate, endDate time.Time, period string) ([]TrendPoint, error) {
	var points []TrendPoint
	dayMap := make(map[string]int)

	var reminders []models.Reminder
	db.DB().Where("created_at >= ? AND created_at < ?", startDate, endDate).Find(&reminders)
	
	for _, reminder := range reminders {
		var dateKey string
		switch period {
		case "day":
			dateKey = reminder.CreatedAt.Format("2006-01-02")
		case "week":
			year, week := reminder.CreatedAt.ISOWeek()
			dateKey = fmt.Sprintf("%d-W%02d", year, week)
		case "month":
			dateKey = reminder.CreatedAt.Format("2006-01")
		default:
			dateKey = reminder.CreatedAt.Format("2006-01-02")
		}
		dayMap[dateKey]++
	}

	for date, count := range dayMap {
		points = append(points, TrendPoint{
			Date:  date,
			Value: count,
			Label: date,
		})
	}

	return points, nil
}

// analyzeContactTrend 分析联系人趋势
func analyzeContactTrend(startDate, endDate time.Time, period string) ([]TrendPoint, error) {
	var points []TrendPoint
	dayMap := make(map[string]int)

	// 统计新增联系人
	var people []models.Person
	db.DB().Where("created_at >= ? AND created_at < ?", startDate, endDate).Find(&people)
	
	for _, person := range people {
		var dateKey string
		switch period {
		case "day":
			dateKey = person.CreatedAt.Format("2006-01-02")
		case "week":
			year, week := person.CreatedAt.ISOWeek()
			dateKey = fmt.Sprintf("%d-W%02d", year, week)
		case "month":
			dateKey = person.CreatedAt.Format("2006-01")
		default:
			dateKey = person.CreatedAt.Format("2006-01-02")
		}
		dayMap[dateKey]++
	}

	for date, count := range dayMap {
		points = append(points, TrendPoint{
			Date:  date,
			Value: count,
			Label: date,
		})
	}

	return points, nil
}

// analyzeKnowledgeTrend 分析知识增长趋势
func analyzeKnowledgeTrend(startDate, endDate time.Time, period string) ([]TrendPoint, error) {
	var points []TrendPoint
	dayMap := make(map[string]int)

	// 统计知识摘要
	var summaries []models.KnowledgeSummary
	db.DB().Where("start >= ? AND start < ?", startDate, endDate).Find(&summaries)
	
	for _, summary := range summaries {
		var dateKey string
		switch period {
		case "day":
			dateKey = summary.Start.Format("2006-01-02")
		case "week":
			year, week := summary.Start.ISOWeek()
			dateKey = fmt.Sprintf("%d-W%02d", year, week)
		case "month":
			dateKey = summary.Start.Format("2006-01")
		default:
			dateKey = summary.Start.Format("2006-01-02")
		}
		dayMap[dateKey]++
	}

	for date, count := range dayMap {
		points = append(points, TrendPoint{
			Date:  date,
			Value: count,
			Label: date,
		})
	}

	return points, nil
}

