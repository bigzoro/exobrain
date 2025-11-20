package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// UserHabit 用户习惯
type UserHabit struct {
	Type        string                 `json:"type"`         // work/study/social/rest
	Pattern     string                 `json:"pattern"`     // 模式描述
	Frequency   int                    `json:"frequency"`   // 频率（次数）
	Confidence  float64                `json:"confidence"` // 置信度
	ActiveHours []int                  `json:"active_hours"` // 活跃时间段
	ActiveDays  []int                  `json:"active_days"`  // 活跃日期（0=周日，1=周一...）
	Metadata    map[string]interface{} `json:"metadata"`    // 元数据
	LastSeen    time.Time              `json:"last_seen"`   // 最后出现时间
}

// AnalyzeUserHabits 分析用户习惯
func AnalyzeUserHabits(days int) ([]UserHabit, error) {
	var habits []UserHabit
	now := time.Now()
	startDate := now.AddDate(0, 0, -days)

	// 1. 分析工作时间习惯
	workHabits := analyzeWorkHabits(startDate, now)
	habits = append(habits, workHabits...)

	// 2. 分析学习习惯
	studyHabits := analyzeStudyHabits(startDate, now)
	habits = append(habits, studyHabits...)

	// 3. 分析社交习惯
	socialHabits := analyzeSocialHabits(startDate, now)
	habits = append(habits, socialHabits...)

	// 4. 分析休息习惯
	restHabits := analyzeRestHabits(startDate, now)
	habits = append(habits, restHabits...)

	// 5. 分析功能使用习惯
	usageHabits := analyzeUsageHabits(startDate, now)
	habits = append(habits, usageHabits...)

	return habits, nil
}

// analyzeWorkHabits 分析工作习惯
func analyzeWorkHabits(startDate, now time.Time) []UserHabit {
	var habits []UserHabit

	// 分析笔记创建时间分布
	var notes []models.Note
	db.DB().Where("created_at >= ? AND created_at <= ?", startDate, now).
		Where("tags LIKE ? OR title LIKE ? OR raw LIKE ?", "%工作%", "%工作%", "%工作%").
		Find(&notes)

	if len(notes) < 5 {
		return habits
	}

	// 统计活跃时间段
	hourCounts := make(map[int]int)
	dayCounts := make(map[int]int)
	for _, note := range notes {
		hour := note.CreatedAt.Hour()
		hourCounts[hour]++
		dayCounts[int(note.CreatedAt.Weekday())]++
	}

	// 找出最活跃的时间段
	activeHours := findTopHours(hourCounts, 3)
	activeDays := findTopDays(dayCounts, 3)

	if len(activeHours) > 0 {
		habits = append(habits, UserHabit{
			Type:        "work",
			Pattern:     "工作时间模式",
			Frequency:   len(notes),
			Confidence:  minFloatUserHabits(0.9, float64(len(notes))/30.0),
			ActiveHours: activeHours,
			ActiveDays:  activeDays,
			Metadata: map[string]interface{}{
				"note_count": len(notes),
				"avg_per_day": float64(len(notes)) / float64(int(now.Sub(startDate).Hours()/24)),
			},
			LastSeen: notes[0].CreatedAt,
		})
	}

	return habits
}

// analyzeStudyHabits 分析学习习惯
func analyzeStudyHabits(startDate, now time.Time) []UserHabit {
	var habits []UserHabit

	// 分析学习相关笔记
	var notes []models.Note
	studyKeywords := []string{"学习", "读书", "课程", "笔记", "复习", "study", "learn", "read"}
	query := db.DB().Where("created_at >= ? AND created_at <= ?", startDate, now)
	
	conditions := make([]string, 0)
	args := make([]interface{}, 0)
	for _, keyword := range studyKeywords {
		conditions = append(conditions, "tags LIKE ? OR title LIKE ? OR raw LIKE ?")
		args = append(args, "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if len(conditions) > 0 {
		query = query.Where(strings.Join(conditions, " OR "), args...)
	}
	query.Find(&notes)

	if len(notes) < 5 {
		return habits
	}

	hourCounts := make(map[int]int)
	for _, note := range notes {
		hourCounts[note.CreatedAt.Hour()]++
	}

	activeHours := findTopHours(hourCounts, 3)

	if len(activeHours) > 0 {
		habits = append(habits, UserHabit{
			Type:        "study",
			Pattern:     "学习时间模式",
			Frequency:   len(notes),
			Confidence:  minFloatUserHabits(0.9, float64(len(notes))/30.0),
			ActiveHours: activeHours,
			Metadata: map[string]interface{}{
				"note_count": len(notes),
			},
			LastSeen: notes[0].CreatedAt,
		})
	}

	return habits
}

// analyzeSocialHabits 分析社交习惯
func analyzeSocialHabits(startDate, now time.Time) []UserHabit {
	var habits []UserHabit

	// 分析联系人互动
	var people []models.Person
	db.DB().Where("updated_at >= ? AND updated_at <= ?", startDate, now).Find(&people)

	// 分析聊天截图
	var chatNotes []models.Note
	db.DB().Where("created_at >= ? AND created_at <= ?", startDate, now).
		Where("source = ? OR tags LIKE ?", "chatshot", "%chatshot%").
		Find(&chatNotes)

	if len(people) < 3 && len(chatNotes) < 5 {
		return habits
	}

	// 统计互动时间
	hourCounts := make(map[int]int)
	for _, note := range chatNotes {
		hourCounts[note.CreatedAt.Hour()]++
	}

	activeHours := findTopHours(hourCounts, 3)

	if len(activeHours) > 0 {
		habits = append(habits, UserHabit{
			Type:        "social",
			Pattern:     "社交互动模式",
			Frequency:   len(chatNotes),
			Confidence:  minFloatUserHabits(0.9, float64(len(chatNotes))/20.0),
			ActiveHours: activeHours,
			Metadata: map[string]interface{}{
				"people_count":  len(people),
				"chat_count":    len(chatNotes),
				"avg_per_week":  float64(len(chatNotes)) / float64(int(now.Sub(startDate).Hours()/(24*7))),
			},
			LastSeen: now,
		})
	}

	return habits
}

// analyzeRestHabits 分析休息习惯
func analyzeRestHabits(startDate, now time.Time) []UserHabit {
	var habits []UserHabit

	// 分析低活跃时间段（可能是休息时间）
	var allNotes []models.Note
	db.DB().Where("created_at >= ? AND created_at <= ?", startDate, now).Find(&allNotes)

	if len(allNotes) < 10 {
		return habits
	}

	hourCounts := make(map[int]int)
	for _, note := range allNotes {
		hourCounts[note.CreatedAt.Hour()]++
	}

	// 找出低活跃时间段（可能是休息时间）
	restHours := findLowHours(hourCounts, 3)

	if len(restHours) > 0 {
		habits = append(habits, UserHabit{
			Type:        "rest",
			Pattern:     "休息时间模式",
			Frequency:   0, // 休息时间不创建内容
			Confidence:  0.7,
			ActiveHours: restHours,
			Metadata: map[string]interface{}{
				"rest_hours": restHours,
			},
			LastSeen: now,
		})
	}

	return habits
}

// analyzeUsageHabits 分析功能使用习惯
func analyzeUsageHabits(startDate, now time.Time) []UserHabit {
	var habits []UserHabit

	// 分析常用功能（通过笔记来源、标签等）
	var notes []models.Note
	db.DB().Where("created_at >= ? AND created_at <= ?", startDate, now).Find(&notes)

	if len(notes) < 5 {
		return habits
	}

	// 统计来源分布
	sourceCounts := make(map[string]int)
	tagCounts := make(map[string]int)

	for _, note := range notes {
		if note.Source != "" {
			sourceCounts[note.Source]++
		}

		// 解析标签
		var tags []string
		if note.Tags != nil {
			json.Unmarshal(note.Tags, &tags)
			for _, tag := range tags {
				tagCounts[tag]++
			}
		}
	}

	// 找出最常用的来源和标签
	topSources := findTopStrings(sourceCounts, 3)
	topTags := findTopStrings(tagCounts, 5)

	if len(topSources) > 0 || len(topTags) > 0 {
		habits = append(habits, UserHabit{
			Type:       "usage",
			Pattern:    "功能使用模式",
			Frequency:  len(notes),
			Confidence: 0.8,
			Metadata: map[string]interface{}{
				"top_sources": topSources,
				"top_tags":    topTags,
			},
			LastSeen: notes[0].CreatedAt,
		})
	}

	return habits
}

// GetPersonalizedRecommendations 获取个性化推荐
func GetPersonalizedRecommendations(habits []UserHabit) ([]PersonalizedRecommendation, error) {
	var recommendations []PersonalizedRecommendation
	now := time.Now()

	// 基于习惯推荐相关笔记
	for _, habit := range habits {
		if habit.Type == "work" || habit.Type == "study" {
			// 推荐相关主题的笔记
			notes, _ := recommendNotesByHabit(habit)
			recommendations = append(recommendations, notes...)
		}

		if habit.Type == "social" {
			// 推荐相关联系人
			people, _ := recommendPeopleByHabit(habit)
			recommendations = append(recommendations, people...)
		}
	}

	// 基于活跃时间推荐提醒
	reminders, _ := recommendRemindersByHabits(habits, now)
	recommendations = append(recommendations, reminders...)

	return recommendations, nil
}

// PersonalizedRecommendation 个性化推荐
type PersonalizedRecommendation struct {
	Type        string                 `json:"type"`         // note/person/reminder
	Title       string                 `json:"title"`       // 推荐标题
	Content     string                 `json:"content"`     // 推荐内容
	ItemID      uint                   `json:"item_id"`     // 推荐项ID
	Reason      string                 `json:"reason"`      // 推荐理由
	Confidence  float64                `json:"confidence"` // 置信度
	Metadata    map[string]interface{} `json:"metadata"`    // 元数据
	CreatedAt   time.Time              `json:"created_at"`
}

// recommendNotesByHabit 基于习惯推荐笔记
func recommendNotesByHabit(habit UserHabit) ([]PersonalizedRecommendation, error) {
	var recommendations []PersonalizedRecommendation

	// 根据习惯类型推荐相关笔记
	var notes []models.Note
	query := db.DB().Order("created_at DESC").Limit(10)

	if habit.Type == "work" {
		query = query.Where("tags LIKE ? OR title LIKE ?", "%工作%", "%工作%")
	} else if habit.Type == "study" {
		query = query.Where("tags LIKE ? OR title LIKE ?", "%学习%", "%学习%")
	}

	query.Find(&notes)

	for _, note := range notes {
		recommendations = append(recommendations, PersonalizedRecommendation{
			Type:      "note",
			Title:     note.Title,
			Content:   note.Raw[:minInt(100, len(note.Raw))],
			ItemID:    note.ID,
			Reason:    fmt.Sprintf("基于您的%s习惯推荐", habit.Pattern),
			Confidence: habit.Confidence,
			Metadata: map[string]interface{}{
				"note_id": note.ID,
				"created_at": note.CreatedAt,
			},
			CreatedAt: time.Now(),
		})
	}

	return recommendations, nil
}

// recommendPeopleByHabit 基于习惯推荐联系人
func recommendPeopleByHabit(habit UserHabit) ([]PersonalizedRecommendation, error) {
	var recommendations []PersonalizedRecommendation

	// 推荐最近互动的联系人
	var people []models.Person
	db.DB().Order("updated_at DESC").Limit(5).Find(&people)

	for _, person := range people {
		recommendations = append(recommendations, PersonalizedRecommendation{
			Type:      "person",
			Title:     person.Name,
			Content:   fmt.Sprintf("最近与 %s 有互动", person.Name),
			ItemID:    person.ID,
			Reason:    "基于您的社交习惯推荐",
			Confidence: habit.Confidence,
			Metadata: map[string]interface{}{
				"person_id": person.ID,
			},
			CreatedAt: time.Now(),
		})
	}

	return recommendations, nil
}

// recommendRemindersByHabits 基于习惯推荐提醒
func recommendRemindersByHabits(habits []UserHabit, now time.Time) ([]PersonalizedRecommendation, error) {
	var recommendations []PersonalizedRecommendation

	// 找出工作/学习习惯的活跃时间段
	var activeHours []int
	for _, habit := range habits {
		if habit.Type == "work" || habit.Type == "study" {
			activeHours = append(activeHours, habit.ActiveHours...)
		}
	}

	// 如果用户通常在某个时间段工作/学习，建议在该时间段创建提醒
	if len(activeHours) > 0 {
		// 找出最常见的活跃时间
		hourCounts := make(map[int]int)
		for _, hour := range activeHours {
			hourCounts[hour]++
		}
		topHour := findTopHour(hourCounts)

		if topHour > 0 {
			recommendations = append(recommendations, PersonalizedRecommendation{
				Type:      "reminder",
				Title:     "建议创建提醒",
				Content:   fmt.Sprintf("基于您的工作习惯，建议在 %d:00 创建提醒", topHour),
				Reason:    "基于您的活跃时间段推荐",
				Confidence: 0.7,
				Metadata: map[string]interface{}{
					"suggested_hour": topHour,
				},
				CreatedAt: now,
			})
		}
	}

	return recommendations, nil
}

// 辅助函数
func findTopHours(hourCounts map[int]int, n int) []int {
	type hourCount struct {
		hour  int
		count int
	}
	counts := make([]hourCount, 0, len(hourCounts))
	for hour, count := range hourCounts {
		counts = append(counts, hourCount{hour, count})
	}

	// 简单排序
	for i := 0; i < len(counts); i++ {
		for j := i + 1; j < len(counts); j++ {
			if counts[i].count < counts[j].count {
				counts[i], counts[j] = counts[j], counts[i]
			}
		}
	}

	result := make([]int, 0, n)
	for i := 0; i < n && i < len(counts); i++ {
		result = append(result, counts[i].hour)
	}
	return result
}

func findTopDays(dayCounts map[int]int, n int) []int {
	type dayCount struct {
		day   int
		count int
	}
	counts := make([]dayCount, 0, len(dayCounts))
	for day, count := range dayCounts {
		counts = append(counts, dayCount{day, count})
	}

	for i := 0; i < len(counts); i++ {
		for j := i + 1; j < len(counts); j++ {
			if counts[i].count < counts[j].count {
				counts[i], counts[j] = counts[j], counts[i]
			}
		}
	}

	result := make([]int, 0, n)
	for i := 0; i < n && i < len(counts); i++ {
		result = append(result, counts[i].day)
	}
	return result
}

func findLowHours(hourCounts map[int]int, n int) []int {
	// 找出计数最低的时间段
	type hourCount struct {
		hour  int
		count int
	}
	counts := make([]hourCount, 0, 24)
	for hour := 0; hour < 24; hour++ {
		count := hourCounts[hour]
		counts = append(counts, hourCount{hour, count})
	}

	// 按计数升序排序
	for i := 0; i < len(counts); i++ {
		for j := i + 1; j < len(counts); j++ {
			if counts[i].count > counts[j].count {
				counts[i], counts[j] = counts[j], counts[i]
			}
		}
	}

	result := make([]int, 0, n)
	for i := 0; i < n && i < len(counts); i++ {
		result = append(result, counts[i].hour)
	}
	return result
}

func findTopStrings(strCounts map[string]int, n int) []string {
	type strCount struct {
		str   string
		count int
	}
	counts := make([]strCount, 0, len(strCounts))
	for str, count := range strCounts {
		counts = append(counts, strCount{str, count})
	}

	for i := 0; i < len(counts); i++ {
		for j := i + 1; j < len(counts); j++ {
			if counts[i].count < counts[j].count {
				counts[i], counts[j] = counts[j], counts[i]
			}
		}
	}

	result := make([]string, 0, n)
	for i := 0; i < n && i < len(counts); i++ {
		result = append(result, counts[i].str)
	}
	return result
}

func findTopHour(hourCounts map[int]int) int {
	maxCount := 0
	maxHour := 0
	for hour, count := range hourCounts {
		if count > maxCount {
			maxCount = count
			maxHour = hour
		}
	}
	return maxHour
}

func minFloatUserHabits(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

