package service

import (
	"errors"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/util"

	"gorm.io/gorm"
)

// 从文本抽取生日并写入 Person/Birthday（仅在人名明确时入库）
func SaveBirthdaysFromText(db *gorm.DB, text string, sourceNoteID *uint) error {
	cands := util.ExtractBirthdays(text)
	for _, c := range cands {
		if c.Person == "" {
			continue
		}
		// 找人；没有则创建
		var p models.Person
		err := db.Where("name = ?", c.Person).First(&p).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				p = models.Person{Name: c.Person}
				if e2 := db.Create(&p).Error; e2 != nil {
					return e2
				}
			} else {
				return err
			}
		}
		// 查已有生日（取最近的一条）
		var b models.Birthday
		err = db.Where("person_id = ?", p.ID).Order("updated_at DESC").First(&b).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 新建
				b = models.Birthday{
					PersonID:   p.ID,
					Year:       c.Year,
					Month:      c.Month,
					Day:        c.Day,
					SourceNote: sourceNoteID,
					Confidence: c.Confidence,
				}
				_ = db.Create(&b).Error
				continue
			}
			return err
		}
		// 更新
		b.Year = c.Year
		b.Month = c.Month
		b.Day = c.Day
		b.SourceNote = sourceNoteID
		b.Confidence = c.Confidence
		_ = db.Save(&b).Error
	}
	return nil
}

// GetLatestBirthdayForPerson 通过姓名获取该人的最近一条生日记录
func GetLatestBirthdayForPerson(db *gorm.DB, name string) (*models.Person, *models.Birthday, error) {
	var p models.Person
	if err := db.Where("name = ?", name).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	var b models.Birthday
	if err := db.Where("person_id = ?", p.ID).Order("updated_at DESC").First(&b).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &p, nil, nil
		}
		return nil, nil, err
	}
	return &p, &b, nil
}

// NextBirthday 计算下次生日的日期与距离天数（基于给定时区 loc）
//func NextBirthday(month, day int, loc *time.Location) (time.Time, int) {
//	now := time.Now().In(loc)
//	y := now.Year()
//	next := time.Date(y, time.Month(month), day, 0, 0, 0, 0, loc)
//	if !next.After(now) {
//		next = time.Date(y+1, time.Month(month), day, 0, 0, 0, 0, loc)
//	}
//	days := int(next.Sub(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)).Hours() / 24)
//	if days < 0 {
//		days = 0
//	}
//	return next, days
//}
