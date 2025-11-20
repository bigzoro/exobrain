package service

import (
	"fmt"
	"math"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// SM-2算法实现间隔重复
// Quality: 0=完全忘记, 1=困难, 2=困难但能回忆, 3=容易, 4=很容易, 5=完全掌握

// CalculateNextReview 根据SM-2算法计算下次复习时间
func CalculateNextReview(card *models.ReviewCard, quality int) (newEF float64, newInterval int, nextReview time.Time) {
	// 限制quality范围
	if quality < 0 {
		quality = 0
	}
	if quality > 5 {
		quality = 5
	}

	// 更新EaseFactor
	ef := card.EaseFactor
	ef = ef + (0.1 - (5-float64(quality))*(0.08+(5-float64(quality))*0.02))
	if ef < 1.3 {
		ef = 1.3 // 最小难度系数
	}

	// 计算新间隔
	var interval int
	if quality < 3 {
		// 回答错误或困难，重置间隔
		interval = 1
		card.Repetitions = 0
	} else {
		// 回答正确
		if card.Repetitions == 0 {
			interval = 1
		} else if card.Repetitions == 1 {
			interval = 6
		} else {
			interval = int(math.Round(float64(card.Interval) * ef))
		}
		card.Repetitions++
	}

	// 更新掌握程度（基于最近几次复习质量的平均值）
	updateMasteryLevel(card, quality)

	// 计算下次复习时间
	now := time.Now()
	nextReview = now.AddDate(0, 0, interval)

	return ef, interval, nextReview
}

// updateMasteryLevel 更新掌握程度（0-5）
func updateMasteryLevel(card *models.ReviewCard, quality int) {
	// 获取最近5次复习的质量
	var recentQualities []int
	db.DB().Model(&models.ReviewHistory{}).
		Where("card_id = ?", card.ID).
		Order("review_time DESC").
		Limit(5).
		Pluck("quality", &recentQualities)

	recentQualities = append([]int{quality}, recentQualities...)
	if len(recentQualities) > 5 {
		recentQualities = recentQualities[:5]
	}

	// 计算平均质量
	sum := 0
	for _, q := range recentQualities {
		sum += q
	}
	avg := float64(sum) / float64(len(recentQualities))

	// 映射到掌握程度 0-5
	if avg < 1 {
		card.MasteryLevel = 0
	} else if avg < 2 {
		card.MasteryLevel = 1
	} else if avg < 3 {
		card.MasteryLevel = 2
	} else if avg < 4 {
		card.MasteryLevel = 3
	} else if avg < 4.5 {
		card.MasteryLevel = 4
	} else {
		card.MasteryLevel = 5
	}
}

// CreateReviewCard 创建复习卡片
func CreateReviewCard(title, front, back string, sourceType string, sourceID *uint) (*models.ReviewCard, error) {
	now := time.Now()
	card := &models.ReviewCard{
		Title:        title,
		Front:        front,
		Back:         back,
		SourceType:   sourceType,
		SourceID:     sourceID,
		EaseFactor:   2.5,
		Interval:     1,
		Repetitions:  0,
		NextReviewAt: now, // 新卡片立即可以复习
		Status:       "active",
		MasteryLevel:  0,
	}

	if err := db.DB().Create(card).Error; err != nil {
		return nil, err
	}

	return card, nil
}

// GetDueCards 获取待复习的卡片
func GetDueCards(limit int) ([]models.ReviewCard, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	now := time.Now()
	var cards []models.ReviewCard
	err := db.DB().
		Where("status = ? AND next_review_at <= ?", "active", now).
		Order("next_review_at ASC").
		Limit(limit).
		Find(&cards).Error

	return cards, err
}

// SubmitReview 提交复习结果
func SubmitReview(cardID uint, quality int, sessionID *uint) error {
	if quality < 0 || quality > 5 {
		return fmt.Errorf("quality must be between 0 and 5")
	}

	var card models.ReviewCard
	if err := db.DB().First(&card, cardID).Error; err != nil {
		return err
	}

	// 保存复习前的状态
	oldEF := card.EaseFactor
	oldInterval := card.Interval

	// 计算新的复习参数
	newEF, newInterval, nextReview := CalculateNextReview(&card, quality)

	// 更新卡片
	now := time.Now()
	updates := map[string]interface{}{
		"ease_factor":   newEF,
		"interval":      newInterval,
		"repetitions":   card.Repetitions,
		"next_review_at": nextReview,
		"last_review_at": now,
		"mastery_level": card.MasteryLevel,
	}

	if err := db.DB().Model(&card).Updates(updates).Error; err != nil {
		return err
	}

	// 记录复习历史
	history := &models.ReviewHistory{
		CardID:      cardID,
		SessionID:   sessionID,
		Quality:     quality,
		OldEF:       oldEF,
		NewEF:       newEF,
		OldInterval: oldInterval,
		NewInterval: newInterval,
		ReviewTime:  now,
	}

	if err := db.DB().Create(history).Error; err != nil {
		return err
	}

	return nil
}

// CreateReviewSession 创建复习会话
func CreateReviewSession() (*models.ReviewSession, error) {
	session := &models.ReviewSession{
		StartedAt: time.Now(),
	}

	if err := db.DB().Create(session).Error; err != nil {
		return nil, err
	}

	return session, nil
}

// EndReviewSession 结束复习会话
func EndReviewSession(sessionID uint, totalCards, reviewedCards, newCards, reviewCards int) error {
	now := time.Now()
	session := &models.ReviewSession{}
	if err := db.DB().First(session, sessionID).Error; err != nil {
		return err
	}

	duration := int(now.Sub(session.StartedAt).Seconds())

	updates := map[string]interface{}{
		"ended_at":      now,
		"duration":      duration,
		"total_cards":   totalCards,
		"reviewed_cards": reviewedCards,
		"new_cards":     newCards,
		"review_cards":  reviewCards,
	}

	return db.DB().Model(session).Updates(updates).Error
}

// GetReviewStats 获取复习统计信息
func GetReviewStats() (map[string]interface{}, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrow := today.AddDate(0, 0, 1)

	stats := make(map[string]interface{})

	// 总卡片数
	var totalCards int64
	db.DB().Model(&models.ReviewCard{}).Where("status = ?", "active").Count(&totalCards)
	stats["total_cards"] = totalCards

	// 待复习卡片数
	var dueCards int64
	db.DB().Model(&models.ReviewCard{}).
		Where("status = ? AND next_review_at <= ?", "active", now).
		Count(&dueCards)
	stats["due_cards"] = dueCards

	// 今日复习数
	var todayReviews int64
	db.DB().Model(&models.ReviewHistory{}).
		Where("review_time >= ? AND review_time < ?", today, tomorrow).
		Count(&todayReviews)
	stats["today_reviews"] = todayReviews

	// 平均掌握程度
	var avgMastery float64
	db.DB().Model(&models.ReviewCard{}).
		Where("status = ?", "active").
		Select("AVG(mastery_level)").
		Scan(&avgMastery)
	stats["avg_mastery"] = math.Round(avgMastery*10) / 10

	// 最近7天复习统计
	var weeklyStats []struct {
		Date  string
		Count int64
	}
	weekAgo := today.AddDate(0, 0, -7)
	db.DB().Model(&models.ReviewHistory{}).
		Select("DATE(review_time) as date, COUNT(*) as count").
		Where("review_time >= ?", weekAgo).
		Group("DATE(review_time)").
		Order("date ASC").
		Scan(&weeklyStats)
	stats["weekly_stats"] = weeklyStats

	return stats, nil
}

// GenerateCardsFromNote 从笔记自动生成复习卡片
func GenerateCardsFromNote(noteID uint) ([]*models.ReviewCard, error) {
	var note models.Note
	if err := db.DB().First(&note, noteID).Error; err != nil {
		return nil, err
	}

	// 检查是否已存在卡片
	var existingCard models.ReviewCard
	if err := db.DB().Where("source_type = ? AND source_id = ?", "note", noteID).
		First(&existingCard).Error; err == nil {
		// 已存在，返回现有卡片
		return []*models.ReviewCard{&existingCard}, nil
	}

	// 生成卡片：使用标题作为问题，内容作为答案
	card, err := CreateReviewCard(
		note.Title,
		note.Title,
		note.Clean,
		"note",
		&noteID,
	)
	if err != nil {
		return nil, err
	}

	return []*models.ReviewCard{card}, nil
}

// GetCardReviewHistory 获取卡片的复习历史
func GetCardReviewHistory(cardID uint, limit int) ([]models.ReviewHistory, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var history []models.ReviewHistory
	err := db.DB().
		Where("card_id = ?", cardID).
		Order("review_time DESC").
		Limit(limit).
		Find(&history).Error

	return history, err
}

