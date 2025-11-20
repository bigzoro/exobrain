package service

import (
	"testing"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupMLPatternTest(t *testing.T) {
	t.Helper()
	d, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetDBForTest(d)
	
	if err := models.AutoMigrate(db.DB()); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
}

func TestSavePattern(t *testing.T) {
	setupMLPatternTest(t)

	metadata := map[string]interface{}{
		"keywords": []string{"会议", "讨论"},
		"interval": 3.0,
	}

	err := SavePattern("meeting", "定期会议", "检测到定期会议模式", 0.8, 10, metadata)
	if err != nil {
		t.Fatalf("SavePattern failed: %v", err)
	}

	// 验证模式已保存
	var pattern models.Pattern
	if err := db.DB().Where("type = ? AND name = ?", "meeting", "定期会议").First(&pattern).Error; err != nil {
		t.Fatalf("pattern not found: %v", err)
	}

	if pattern.Confidence != 0.8 {
		t.Errorf("expected confidence 0.8, got %f", pattern.Confidence)
	}

	if pattern.Frequency != 10 {
		t.Errorf("expected frequency 10, got %d", pattern.Frequency)
	}
}

func TestPredictPatterns(t *testing.T) {
	setupMLPatternTest(t)

	// 创建测试模式
	pattern := models.Pattern{
		Type:       "meeting",
		Name:       "定期会议",
		Confidence: 0.8,
		Frequency:  10,
		LastSeen:   time.Now().AddDate(0, 0, -3),
		IsActive:   true,
	}
	db.DB().Create(&pattern)

	// 测试预测
	predictions, err := PredictPatterns(7)
	if err != nil {
		t.Fatalf("PredictPatterns failed: %v", err)
	}

	if len(predictions) == 0 {
		t.Error("expected at least one prediction")
	}

	found := false
	for _, pred := range predictions {
		if pred.Name == "定期会议" {
			found = true
			if pred.AvgInterval <= 0 {
				t.Error("expected avgInterval > 0")
			}
			break
		}
	}

	if !found {
		t.Error("expected to find '定期会议' prediction")
	}
}

func TestUpdatePatternWithHistory(t *testing.T) {
	setupMLPatternTest(t)

	// 创建测试笔记
	notes := []models.Note{
		{
			Title:     "周会",
			Raw:       "今天开了周会，讨论了项目进度",
			Source:    "text",
			CreatedAt: time.Now().AddDate(0, 0, -7),
		},
		{
			Title:     "周会",
			Raw:       "今天的周会讨论了新需求",
			Source:    "text",
			CreatedAt: time.Now().AddDate(0, 0, -4),
		},
		{
			Title:     "周会",
			Raw:       "本周周会总结",
			Source:    "text",
			CreatedAt: time.Now(),
		},
	}
	for _, note := range notes {
		db.DB().Create(&note)
	}

	err := UpdatePatternWithHistory("meeting", "定期会议", "检测到定期会议模式", notes)
	if err != nil {
		t.Fatalf("UpdatePatternWithHistory failed: %v", err)
	}

	// 验证模式已更新
	var pattern models.Pattern
	if err := db.DB().Where("type = ? AND name = ?", "meeting", "定期会议").First(&pattern).Error; err != nil {
		t.Fatalf("pattern not found: %v", err)
	}

	if pattern.Frequency != 3 {
		t.Errorf("expected frequency 3, got %d", pattern.Frequency)
	}
}

func TestCalculateConfidence(t *testing.T) {
	setupMLPatternTest(t)

	// 测试高频率、一致间隔
	intervals := []float64{3.0, 3.1, 2.9, 3.0, 3.2}
	confidence := calculateConfidence(5, intervals)
	if confidence < 0.5 {
		t.Errorf("expected reasonable confidence for consistent intervals, got %f", confidence)
	}

	// 测试低频率
	confidence2 := calculateConfidence(2, []float64{})
	if confidence2 >= 0.5 {
		t.Errorf("expected low confidence for low frequency, got %f", confidence2)
	}

	// 测试不一致间隔
	intervals3 := []float64{1.0, 10.0, 2.0, 8.0, 5.0}
	confidence3 := calculateConfidence(5, intervals3)
	if confidence3 >= 0.9 {
		t.Errorf("expected lower confidence for inconsistent intervals, got %f", confidence3)
	}
}

