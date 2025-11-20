package service

import "time"

// NextBirthday 计算下一个生日日期与剩余天数（以本地时区为准）
func NextBirthday(month int, day int, loc *time.Location) (time.Time, int) {
	if loc == nil {
		loc = time.Local
	}
	now := time.Now().In(loc)
	year := now.Year()
	target := time.Date(year, time.Month(month), day, 0, 0, 0, 0, loc)
	if !target.After(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)) {
		target = time.Date(year+1, time.Month(month), day, 0, 0, 0, 0, loc)
	}
	// 以日粒度计算差值
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	diff := int(target.Sub(start).Hours() / 24)
	return target, diff
}
