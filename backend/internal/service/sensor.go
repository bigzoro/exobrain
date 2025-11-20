package service

import (
	"encoding/json"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// SaveSensorData 保存传感器数据
func SaveSensorData(dataType string, value float64, unit string, metadata map[string]interface{}) (*models.SensorData, error) {
	metadataJSON, _ := json.Marshal(metadata)

	sensorData := &models.SensorData{
		Type:       dataType,
		Value:      value,
		Unit:       unit,
		Metadata:   string(metadataJSON),
		RecordedAt: time.Now(),
	}

	if err := db.DB().Create(sensorData).Error; err != nil {
		return nil, err
	}

	return sensorData, nil
}

// GetSensorData 获取传感器数据
func GetSensorData(dataType string, startDate, endDate time.Time, limit int) ([]models.SensorData, error) {
	var data []models.SensorData
	query := db.DB().Where("type = ? AND recorded_at >= ? AND recorded_at < ?", dataType, startDate, endDate).
		Order("recorded_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&data).Error; err != nil {
		return nil, err
	}

	return data, nil
}

// GetSensorStats 获取传感器统计
func GetSensorStats(dataType string, days int) (*SensorStats, error) {
	now := time.Now()
	startDate := now.AddDate(0, 0, -days)

	var data []models.SensorData
	db.DB().Where("type = ? AND recorded_at >= ?", dataType, startDate).
		Order("recorded_at DESC").
		Find(&data)

	if len(data) == 0 {
		return &SensorStats{
			Type:      dataType,
			Count:     0,
			Total:     0,
			Average:   0,
			Max:       0,
			Min:       0,
		}, nil
	}

	stats := &SensorStats{
		Type:   dataType,
		Count:  len(data),
		Total:  0,
		Max:    data[0].Value,
		Min:    data[0].Value,
	}

	for _, d := range data {
		stats.Total += d.Value
		if d.Value > stats.Max {
			stats.Max = d.Value
		}
		if d.Value < stats.Min {
			stats.Min = d.Value
		}
	}

	stats.Average = stats.Total / float64(stats.Count)

	return stats, nil
}

// SensorStats 传感器统计
type SensorStats struct {
	Type    string  `json:"type"`
	Count   int     `json:"count"`
	Total   float64 `json:"total"`
	Average float64 `json:"average"`
	Max     float64 `json:"max"`
	Min     float64 `json:"min"`
}

