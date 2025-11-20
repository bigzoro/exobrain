package service

import (
	"encoding/json"
	"math"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// PatternStats 模式统计信息
type PatternStats struct {
	Type        string    `json:"type"`
	Name        string    `json:"name"`
	Frequency   int       `json:"frequency"`
	Confidence  float64   `json:"confidence"`
	LastSeen    time.Time `json:"last_seen"`
	AvgInterval float64   `json:"avg_interval"` // 平均间隔（天）
	NextPredicted time.Time `json:"next_predicted"` // 预测下次出现时间
}

// SavePattern 保存或更新识别的模式
func SavePattern(patternType, name, description string, confidence float64, frequency int, metadata map[string]interface{}) error {
	var pattern models.Pattern
	
	// 查找是否已存在相同类型的模式
	err := db.DB().Where("type = ? AND name = ?", patternType, name).First(&pattern).Error
	
	if err != nil {
		// 不存在，创建新记录
		metadataJSON, _ := json.Marshal(metadata)
		pattern = models.Pattern{
			Type:        patternType,
			Name:        name,
			Description: description,
			Confidence:  confidence,
			Frequency:   frequency,
			LastSeen:    time.Now(),
			Metadata:    metadataJSON,
			IsActive:    true,
			IsCustom:    false,
		}
		return db.DB().Create(&pattern).Error
	} else {
		// 存在，更新记录
		metadataJSON, _ := json.Marshal(metadata)
		updates := map[string]interface{}{
			"description": description,
			"confidence":  confidence,
			"frequency":   frequency,
			"last_seen":   time.Now(),
			"metadata":    metadataJSON,
			"updated_at":  time.Now(),
		}
		return db.DB().Model(&pattern).Updates(updates).Error
	}
}

// PredictPatterns 预测未来可能出现的模式
func PredictPatterns(daysAhead int) ([]PatternStats, error) {
	var patterns []models.Pattern
	if err := db.DB().Where("is_active = ?", true).
		Order("frequency DESC").
		Find(&patterns).Error; err != nil {
		return nil, err
	}

	var predictions []PatternStats
	now := time.Now()

	for _, p := range patterns {
		stats := PatternStats{
			Type:       p.Type,
			Name:       p.Name,
			Frequency:  p.Frequency,
			Confidence: p.Confidence,
			LastSeen:   p.LastSeen,
		}

		// 计算平均间隔
		avgInterval := calculateAvgInterval(p)
		stats.AvgInterval = avgInterval

		// 预测下次出现时间
		if avgInterval > 0 {
			nextPredicted := p.LastSeen.AddDate(0, 0, int(avgInterval))
			stats.NextPredicted = nextPredicted

			// 如果预测时间在未来指定天数内，包含在结果中
			if nextPredicted.After(now) && nextPredicted.Before(now.AddDate(0, 0, daysAhead)) {
				predictions = append(predictions, stats)
			}
		}
	}

	// 按预测时间排序
	for i := 0; i < len(predictions); i++ {
		for j := i + 1; j < len(predictions); j++ {
			if predictions[i].NextPredicted.After(predictions[j].NextPredicted) {
				predictions[i], predictions[j] = predictions[j], predictions[i]
			}
		}
	}

	return predictions, nil
}

// calculateAvgInterval 计算模式的平均间隔
func calculateAvgInterval(pattern models.Pattern) float64 {
	// 从元数据中提取历史间隔信息
	var metadata map[string]interface{}
	if err := json.Unmarshal(pattern.Metadata, &metadata); err != nil {
		return 0
	}

	// 如果有历史间隔数据，使用它
	if intervals, ok := metadata["intervals"].([]interface{}); ok && len(intervals) > 0 {
		var sum float64
		for _, v := range intervals {
			if interval, ok := v.(float64); ok {
				sum += interval
			}
		}
		return sum / float64(len(intervals))
	}

	// 否则根据频率估算
	// 如果频率高，间隔短；频率低，间隔长
	if pattern.Frequency >= 20 {
		return 1.0 // 每天
	} else if pattern.Frequency >= 10 {
		return 3.0 // 每3天
	} else if pattern.Frequency >= 5 {
		return 7.0 // 每周
	} else {
		return 14.0 // 每两周
	}
}

// AnalyzePatternHistory 分析模式历史，提取间隔信息
func AnalyzePatternHistory(patternType, name string, notes []models.Note) []float64 {
	var intervals []float64
	
	// 找出匹配该模式的笔记
	var matchingNotes []time.Time
	for _, note := range notes {
		if matchesPattern(note, patternType, name) {
			matchingNotes = append(matchingNotes, note.CreatedAt)
		}
	}

	// 计算间隔
	if len(matchingNotes) < 2 {
		return intervals
	}

	// 按时间排序
	for i := 0; i < len(matchingNotes); i++ {
		for j := i + 1; j < len(matchingNotes); j++ {
			if matchingNotes[i].After(matchingNotes[j]) {
				matchingNotes[i], matchingNotes[j] = matchingNotes[j], matchingNotes[i]
			}
		}
	}

	// 计算相邻时间点的间隔
	for i := 1; i < len(matchingNotes); i++ {
		interval := matchingNotes[i].Sub(matchingNotes[i-1]).Hours() / 24.0
		intervals = append(intervals, interval)
	}

	return intervals
}

// matchesPattern 检查笔记是否匹配模式
func matchesPattern(note models.Note, patternType, name string) bool {
	text := strings.ToLower(note.Title + " " + note.Raw)
	
	switch patternType {
	case "meeting":
		keywords := []string{"会议", "周会", "例会", "讨论", "review", "meeting", "standup", "sync"}
		for _, kw := range keywords {
			if strings.Contains(text, kw) {
				return true
			}
		}
	case "learning":
		keywords := []string{"学习", "笔记", "总结", "复习", "阅读", "课程", "教程", "知识点"}
		for _, kw := range keywords {
			if strings.Contains(text, kw) {
				return true
			}
		}
	case "workday":
		keywords := []string{"工作", "项目", "任务", "代码", "开发", "bug", "需求"}
		for _, kw := range keywords {
			if strings.Contains(text, kw) {
				return true
			}
		}
	case "social":
		return strings.Contains(text, name)
	case "topic":
		// 从元数据中获取关键词
		return strings.Contains(text, name)
	}
	
	return false
}

// UpdatePatternWithHistory 使用历史数据更新模式
func UpdatePatternWithHistory(patternType, name, description string, notes []models.Note) error {
	// 分析历史间隔
	intervals := AnalyzePatternHistory(patternType, name, notes)
	
	// 计算统计信息
	frequency := len(notes)
	var avgInterval float64
	if len(intervals) > 0 {
		var sum float64
		for _, interval := range intervals {
			sum += interval
		}
		avgInterval = sum / float64(len(intervals))
	}

	// 计算置信度（基于数据量和一致性）
	confidence := calculateConfidence(frequency, intervals)

	// 构建元数据
	metadata := map[string]interface{}{
		"intervals":     intervals,
		"avg_interval":  avgInterval,
		"sample_count":  frequency,
		"last_updated":  time.Now().Unix(),
	}

	return SavePattern(patternType, name, description, confidence, frequency, metadata)
}

// calculateConfidence 计算模式置信度
func calculateConfidence(frequency int, intervals []float64) float64 {
	if frequency < 3 {
		return 0.3 // 数据太少，置信度低
	}

	// 基础置信度基于频率
	baseConfidence := math.Min(0.9, 0.3+float64(frequency)*0.05)

	// 如果间隔数据一致，提高置信度
	if len(intervals) >= 3 {
		// 计算间隔的标准差
		var sum, sumSq float64
		for _, interval := range intervals {
			sum += interval
			sumSq += interval * interval
		}
		mean := sum / float64(len(intervals))
		variance := (sumSq / float64(len(intervals))) - (mean * mean)
		stdDev := math.Sqrt(variance)

		// 标准差越小，一致性越高
		consistency := 1.0 - math.Min(1.0, stdDev/mean)
		baseConfidence = baseConfidence * (0.7 + 0.3*consistency)
	}

	return math.Min(1.0, baseConfidence)
}

// RecordPatternOccurrence 记录模式实际发生
func RecordPatternOccurrence(patternID uint, occurred bool) error {
	// 查找最近的预测
	var prediction models.PatternPrediction
	if err := db.DB().Where("pattern_id = ? AND actual_occurred IS NULL", patternID).
		Order("predicted_at DESC").
		First(&prediction).Error; err != nil {
		return nil // 没有找到预测，忽略
	}

	// 更新预测结果
	return db.DB().Model(&prediction).Update("actual_occurred", occurred).Error
}

// GetPatternAccuracy 获取模式预测准确率
func GetPatternAccuracy(patternID uint) (float64, error) {
	var predictions []models.PatternPrediction
	if err := db.DB().Where("pattern_id = ? AND actual_occurred IS NOT NULL", patternID).
		Find(&predictions).Error; err != nil {
		return 0, err
	}

	if len(predictions) == 0 {
		return 0, nil
	}

	correct := 0
	for _, p := range predictions {
		if p.ActualOccurred {
			correct++
		}
	}

	return float64(correct) / float64(len(predictions)), nil
}

// GeneratePredictions 生成未来预测
func GeneratePredictions(daysAhead int) ([]models.PatternPrediction, error) {
	stats, err := PredictPatterns(daysAhead)
	if err != nil {
		return nil, err
	}

	var predictions []models.PatternPrediction

	for _, stat := range stats {
		// 查找对应的模式
		var pattern models.Pattern
		if err := db.DB().Where("type = ? AND name = ?", stat.Type, stat.Name).First(&pattern).Error; err != nil {
			continue
		}

		// 检查是否已有相同时间的预测
		var existing models.PatternPrediction
		if err := db.DB().Where("pattern_id = ? AND predicted_at = ?", pattern.ID, stat.NextPredicted).First(&existing).Error; err == nil {
			continue // 已存在，跳过
		}

		// 创建新预测
		prediction := models.PatternPrediction{
			PatternID:   pattern.ID,
			PredictedAt: stat.NextPredicted,
			Confidence:  stat.Confidence,
			ActualOccurred: false, // 待验证
		}

		if err := db.DB().Create(&prediction).Error; err == nil {
			predictions = append(predictions, prediction)
		}
	}

	return predictions, nil
}

