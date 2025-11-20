package util

import (
	"regexp"
	"strings"
	"time"
)

type TimeRange struct {
	Start time.Time
	End   time.Time
	Label string // 例如 “明天”“下周二下午”
}

var (
	reDateYMD = regexp.MustCompile(`(\d{4})[年/\-](\d{1,2})[月/\-](\d{1,2})[日号]?`)
	reRelDay  = regexp.MustCompile(`(今天|明天|后天|大后天|昨天|前天)`)
	reRelWeek = regexp.MustCompile(`(?:(上上周|上周|本周|这周|下周|下下周)?)(?:周|星期|礼拜)([一二三四五六日天])`)
	reTOD     = regexp.MustCompile(`(凌晨|清晨|早上|上午|中午|下午|傍晚|晚上|夜里|夜晚)`)
)

var partWindows = map[string][2]string{
	"凌晨": {"00:00", "06:00"},
	"清晨": {"05:00", "08:00"},
	"早上": {"08:00", "10:00"},
	"上午": {"09:00", "12:00"},
	"中午": {"12:00", "14:00"},
	"下午": {"14:00", "18:00"},
	"傍晚": {"18:00", "20:00"},
	"晚上": {"20:00", "23:00"},
	"夜里": {"22:00", "24:00"},
	"夜晚": {"21:00", "23:59"},
}

func ParseTimeRangeCN(q string, now time.Time) TimeRange {
	ls := strings.ToLower(strings.TrimSpace(q))
	loc := now.Location()

	// 默认：如果问句里包含“明天”，优先走明天
	if m := reRelDay.FindStringIndex(q); m != nil {
		word := q[m[0]:m[1]]
		return dayRange(word, now, loc, q)
	}

	// 下周二/本周三
	if m := reRelWeek.FindStringSubmatchIndex(q); m != nil {
		mod := ""
		if m[2] != -1 && m[3] != -1 {
			mod = q[m[2]:m[3]]
		}
		dow := q[m[4]:m[5]]
		d := computeWeekdayDate(now, mod, dow)
		start := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
		end := start.Add(24 * time.Hour)
		label := strings.TrimSpace(mod + "周" + dow)
		// 时段缩窄
		if t := reTOD.FindString(q); t != "" {
			win := partWindows[t]
			start = mustHM(start, win[0])
			end = mustHM(start, win[1])
			label += t
		}
		return TimeRange{Start: start, End: end, Label: label}
	}

	// 绝对日期：YYYY-MM-DD / YYYY年MM月DD日
	if m := reDateYMD.FindStringSubmatch(q); m != nil {
		y, mo, d := atoi(m[1]), atoi(m[2]), atoi(m[3])
		start := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, loc)
		end := start.Add(24 * time.Hour)
		label := start.Format("2006-01-02")
		if t := reTOD.FindString(q); t != "" {
			win := partWindows[t]
			start = mustHM(start, win[0])
			end = mustHM(start, win[1])
			label += t
		}
		return TimeRange{Start: start, End: end, Label: label}
	}

	// 本周 / 下周
	if strings.Contains(q, "本周") || strings.Contains(q, "这周") || strings.Contains(ls, "this week") {
		st, ed := weekWindow(now)
		return TimeRange{Start: st, End: ed, Label: "本周"}
	}
	if strings.Contains(q, "下周") || strings.Contains(ls, "next week") {
		st, ed := weekWindow(now.AddDate(0, 0, 7))
		return TimeRange{Start: st, End: ed, Label: "下周"}
	}

	// 本月 / 下月
	if strings.Contains(q, "本月") || strings.Contains(ls, "this month") {
		st, ed := monthWindow(now)
		return TimeRange{Start: st, End: ed, Label: "本月"}
	}
	if strings.Contains(q, "下月") || strings.Contains(ls, "next month") {
		st, ed := monthWindow(now.AddDate(0, 1, 0))
		return TimeRange{Start: st, End: ed, Label: "下月"}
	}

	// 周末
	if strings.Contains(q, "周末") {
		// 找到本周六/周日
		st, ed := weekendWindow(now)
		return TimeRange{Start: st, End: ed, Label: "本周末"}
	}

	// 兜底：今天
	return dayRange("今天", now, loc, q)
}

func dayRange(word string, now time.Time, loc *time.Location, q string) TimeRange {
	delta := map[string]int{"今天": 0, "明天": 1, "后天": 2, "大后天": 3, "昨天": -1, "前天": -2}[word]
	base := now.AddDate(0, 0, delta)
	start := time.Date(base.Year(), base.Month(), base.Day(), 0, 0, 0, 0, loc)
	end := start.Add(24 * time.Hour)
	label := word

	if t := reTOD.FindString(q); t != "" {
		win := partWindows[t]
		start = mustHM(start, win[0])
		end = mustHM(start, win[1])
		label += t
	}
	return TimeRange{Start: start, End: end, Label: label}
}

func weekWindow(now time.Time) (time.Time, time.Time) {
	loc := now.Location()
	wd := int(now.Weekday())
	if wd == 0 {
		wd = 7
	}
	mon := now.AddDate(0, 0, 1-wd)
	start := time.Date(mon.Year(), mon.Month(), mon.Day(), 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 7)
	return start, end
}
func weekendWindow(now time.Time) (time.Time, time.Time) {
	loc := now.Location()
	wd := int(now.Weekday())
	if wd == 0 {
		wd = 7
	}
	// 周六
	sat := now.AddDate(0, 0, 6-wd)
	start := time.Date(sat.Year(), sat.Month(), sat.Day(), 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 2)
	return start, end
}
func monthWindow(now time.Time) (time.Time, time.Time) {
	loc := now.Location()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 1, 0)
	return start, end
}
func computeWeekdayDate(now time.Time, modZh, dowZh string) time.Time {
	wdMap := map[string]time.Weekday{"一": time.Monday, "二": time.Tuesday, "三": time.Wednesday, "四": time.Thursday, "五": time.Friday, "六": time.Saturday, "日": time.Sunday, "天": time.Sunday}
	wd, ok := wdMap[dowZh]
	if !ok {
		return time.Time{}
	}
	cur := int(now.Weekday())
	if cur == 0 {
		cur = 7
	}
	diffToMon := 1 - cur
	mon := now.AddDate(0, 0, diffToMon)
	weekDelta := 0
	switch modZh {
	case "上上周":
		weekDelta = -2
	case "上周":
		weekDelta = -1
	case "本周", "这周", "":
		weekDelta = 0
	case "下周":
		weekDelta = 1
	case "下下周":
		weekDelta = 2
	}
	baseMon := mon.AddDate(0, 0, 7*weekDelta)
	offset := int(wd) - int(time.Monday)
	if offset < 0 {
		offset += 7
	}
	return baseMon.AddDate(0, 0, offset)
}
func atoi(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}
func mustHM(d time.Time, hm string) time.Time {
	hh := atoi(hm[:2])
	mm := atoi(hm[3:5])
	return time.Date(d.Year(), d.Month(), d.Day(), hh, mm, 0, 0, d.Location())
}

// 提取可能的人名（2~3个汉字），仅用于 LIKE 辅助
var rePerson = regexp.MustCompile(`([\p{Han}]{2,3})`)

//func ExtractLikelyPerson(q string) string {
//	// 很粗糙：出现“和/与/找/约/见/拜访/对接/联系”等动词后面的 2~3 字
//	verbs := []string{"和", "与", "找", "约", "见", "拜访", "对接", "联系", "会见", "面谈", "同"}
//	for _, v := range verbs {
//		if idx := strings.Index(q, v); idx >= 0 && idx+len(v) < len(q) {
//			rest := q[idx+len(v):]
//			if m := rePerson.FindStringSubmatch(rest); m != nil {
//				return m[1]
//			}
//		}
//	}
//	return ""
//}
