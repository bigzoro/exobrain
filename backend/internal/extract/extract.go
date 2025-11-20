package extract

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

type Entity struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	Norm  string `json:"norm"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

type SuggestReminder struct {
	When string `json:"when"`
	Text string `json:"text"`
}

type Result struct {
	Entities         []Entity          `json:"entities"`
	Tags             []string          `json:"tags"`
	SuggestReminders []SuggestReminder `json:"suggest_reminders"`
}

var (
	reDateYMD = regexp.MustCompile(`(\d{4})[年/\-](\d{1,2})[月/\-](\d{1,2})[日号]?`)
	reTimeHM1 = regexp.MustCompile(`\b(\d{1,2})[:：](\d{2})\b`)
	reTimeHM2 = regexp.MustCompile(`(\d{1,2})点(?:(\d{1,2})分?|半)?`)

	reRelDay  = regexp.MustCompile(`(今天|明天|后天|大后天|昨天|前天)`)
	reRelWeek = regexp.MustCompile(`(?:(上上周|上周|本周|这周|下周|下下周)?)(?:周|星期|礼拜)([一二三四五六日天])`)
	rePartDay = regexp.MustCompile(`(凌晨|清晨|早上|上午|中午|下午|傍晚|晚上|夜里|夜晚)`)

	reMoney = regexp.MustCompile(`([¥￥$]?)(\d+(?:\.\d+)?)\s*(元|人民币|CNY|USD|美金|美元)?`)
	reURL   = regexp.MustCompile(`https?://[^\s]+`)

	rePerson         = regexp.MustCompile(`(?:和|与|跟|找|约|致|联系|联络|给|拜访|会见|面谈|对接|同|与)?\s*([\p{Han}]{2,3})(?:董事长|总经理|经理|主任|老师|博士|先生|女士|同学|总|哥|姐)?`)
	reOrg            = regexp.MustCompile(`([\p{Han}A-Za-z0-9·]{2,30}?)(公司|集团|大学|学院|研究院|研究所|委员会|中心|银行|证券|基金|科技|网络|信息|有限责任公司|有限公司)`)
	reLocationSuffix = regexp.MustCompile(`(?:在|到|于)\s*([\p{Han}A-Za-z0-9·\-·\s]{2,30}?(?:市|区|县|镇|乡|村|路|街|道|大道|大街|大厦|广场|中心|园区|酒店|宾馆|机场|火车站|地铁站|会议室|会客室|礼堂|报告厅|室|楼|馆))`)
)

var relDayDelta = map[string]int{"今天": 0, "明天": 1, "后天": 2, "大后天": 3, "昨天": -1, "前天": -2}
var weekdayMap = map[string]time.Weekday{"一": time.Monday, "二": time.Tuesday, "三": time.Wednesday, "四": time.Thursday, "五": time.Friday, "六": time.Saturday, "日": time.Sunday, "天": time.Sunday}
var partOfDayHM = map[string]string{"凌晨": "02:00", "清晨": "06:00", "早上": "08:30", "上午": "09:00", "中午": "12:00", "下午": "15:00", "傍晚": "18:00", "晚上": "20:00", "夜里": "22:00", "夜晚": "21:00"}

// anyDateToReminder：是否在“只要有日期（不必有会议词）”时就生成提醒建议
func ExtractByRules(raw string, meetingKeywords []string, defaultHM string, anyDateToReminder bool) Result {
	out := Result{}
	loc := time.Local
	now := time.Now().In(loc)

	// 绝对日期
	dateSubs := reDateYMD.FindAllStringSubmatch(raw, -1)
	dateIdxs := reDateYMD.FindAllStringIndex(raw, -1)
	for i := range dateSubs {
		sub := dateSubs[i]
		span := dateIdxs[i]
		y, mo, d := sub[1], sub[2], sub[3]
		norm := fmt.Sprintf("%s-%02s-%02s", y, pad2(mo), pad2(d))
		out.Entities = append(out.Entities, Entity{Type: "date", Text: raw[span[0]:span[1]], Norm: norm, Start: span[0], End: span[1]})
	}

	// 相对日期（今天/明天/…）
	if m := reRelDay.FindStringIndex(raw); m != nil {
		word := raw[m[0]:m[1]]
		if delta, ok := relDayDelta[word]; ok {
			dt := now.AddDate(0, 0, delta)
			out.Entities = append(out.Entities, Entity{Type: "date", Text: word, Norm: dt.Format("2006-01-02"), Start: m[0], End: m[1]})
		}
	}

	// 周几 + 相对周（下周二…）
	if sub := reRelWeek.FindStringSubmatchIndex(raw); sub != nil {
		mod := ""
		if sub[2] != -1 && sub[3] != -1 {
			mod = raw[sub[2]:sub[3]]
		}
		dow := raw[sub[4]:sub[5]]
		target := computeWeekdayDate(now, mod, dow)
		if !target.IsZero() {
			out.Entities = append(out.Entities, Entity{Type: "date", Text: raw[sub[0]:sub[1]], Norm: target.Format("2006-01-02"), Start: sub[0], End: sub[1]})
		}
	}

	// 绝对时间
	var timeNorm string
	if sub := reTimeHM1.FindStringSubmatch(raw); sub != nil {
		span := reTimeHM1.FindStringIndex(raw)
		h, min := sub[1], sub[2]
		timeNorm = fmt.Sprintf("%02s:%s", pad2(h), min)
		out.Entities = append(out.Entities, Entity{Type: "time", Text: raw[span[0]:span[1]], Norm: timeNorm, Start: span[0], End: span[1]})
	} else if sub := reTimeHM2.FindStringSubmatch(raw); sub != nil {
		span := reTimeHM2.FindStringIndex(raw)
		h := sub[1]
		min := "00"
		if len(sub) >= 3 && sub[2] != "" {
			min = sub[2]
		} else if strings.Contains(sub[0], "半") {
			min = "30"
		}
		timeNorm = fmt.Sprintf("%02s:%s", pad2(h), pad2(min))
		out.Entities = append(out.Entities, Entity{Type: "time", Text: raw[span[0]:span[1]], Norm: timeNorm, Start: span[0], End: span[1]})
	}

	// 时段
	var partHM string
	if m := rePartDay.FindStringIndex(raw); m != nil {
		word := raw[m[0]:m[1]]
		if hm, ok := partOfDayHM[word]; ok {
			partHM = hm
			out.Entities = append(out.Entities, Entity{Type: "time", Text: word, Norm: hm, Start: m[0], End: m[1]})
		}
	}

	// 金额/URL
	for _, m := range reMoney.FindAllStringIndex(raw, -1) {
		out.Entities = append(out.Entities, Entity{Type: "money", Text: raw[m[0]:m[1]], Norm: raw[m[0]:m[1]], Start: m[0], End: m[1]})
	}
	for _, m := range reURL.FindAllStringIndex(raw, -1) {
		out.Entities = append(out.Entities, Entity{Type: "url", Text: raw[m[0]:m[1]], Norm: raw[m[0]:m[1]], Start: m[0], End: m[1]})
	}

	// 人物/机构/地点
	for _, m := range rePerson.FindAllStringSubmatchIndex(raw, -1) {
		if len(m) >= 4 && m[2] != -1 && m[3] != -1 {
			name := raw[m[2]:m[3]]
			if isLikelyPerson(name) {
				out.Entities = append(out.Entities, Entity{Type: "person", Text: name, Norm: name, Start: m[2], End: m[3]})
			}
		}
	}
	for _, m := range reOrg.FindAllStringSubmatchIndex(raw, -1) {
		if len(m) >= 6 && m[2] != -1 && m[3] != -1 && m[4] != -1 && m[5] != -1 {
			org := raw[m[2]:m[3]] + raw[m[4]:m[5]]
			out.Entities = append(out.Entities, Entity{Type: "org", Text: org, Norm: org, Start: m[0], End: m[1]})
		}
	}
	for _, m := range reLocationSuffix.FindAllStringSubmatchIndex(raw, -1) {
		if len(m) >= 4 && m[2] != -1 && m[3] != -1 {
			locText := strings.TrimSpace(raw[m[2]:m[3]])
			out.Entities = append(out.Entities, Entity{Type: "location", Text: locText, Norm: locText, Start: m[2], End: m[3]})
		}
	}

	// 标签
	lower := strings.ToLower(raw)
	if containsAny(lower, meetingKeywords) {
		out.Tags = append(out.Tags, "会议", "日程")
	}
	if hasEntity(out.Entities, "person") {
		out.Tags = append(out.Tags, "人物")
	}
	if hasEntity(out.Entities, "location") {
		out.Tags = append(out.Tags, "地点")
	}
	if len(out.Tags) > 1 {
		out.Tags = uniq(out.Tags)
	}

	// —— 生成提醒建议 —— //
	dateNorm := firstEntityNorm(out.Entities, "date")
	if dateNorm != "" {
		hm := firstEntityNorm(out.Entities, "time")
		if hm == "" {
			if partHM != "" {
				hm = partHM
			} else {
				hm = defaultHM
			}
		}
		// 条件：有会议标签 或 anyDateToReminder 开启
		if hasTag(out.Tags, "会议") || anyDateToReminder {
			label := "会议"
			if !hasTag(out.Tags, "会议") {
				label = "" // 让上层用标题作为提醒文案
			}
			out.SuggestReminders = append(out.SuggestReminders, SuggestReminder{
				When: dateNorm + " " + hm,
				Text: label,
			})
		}
	}

	return out
}

/************ helpers ************/
func uniq(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
func pad2(s string) string {
	if len(s) == 1 {
		return "0" + s
	}
	return s
}
func containsAny(lower string, keys []string) bool {
	for _, k := range keys {
		k = strings.ToLower(strings.TrimSpace(k))
		if k != "" && strings.Contains(lower, k) {
			return true
		}
	}
	return false
}
func hasTag(tags []string, want string) bool {
	for _, t := range tags {
		if strings.EqualFold(t, want) {
			return true
		}
	}
	return false
}
func hasEntity(ents []Entity, t string) bool {
	for _, e := range ents {
		if e.Type == t {
			return true
		}
	}
	return false
}
func firstEntityNorm(ents []Entity, t string) string {
	for _, e := range ents {
		if e.Type == t && e.Norm != "" {
			return e.Norm
		}
	}
	return ""
}

func computeWeekdayDate(now time.Time, modZh, dowZh string) time.Time {
	wd, ok := weekdayMap[dowZh]
	if !ok {
		return time.Time{}
	}
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	diffToMon := 1 - weekday
	monday := now.AddDate(0, 0, diffToMon)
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
	targetMonday := monday.AddDate(0, 0, 7*weekDelta)
	offset := int(wd) - int(time.Monday)
	if offset < 0 {
		offset += 7
	}
	return time.Date(targetMonday.Year(), targetMonday.Month(), targetMonday.Day()+offset, 0, 0, 0, 0, now.Location())
}

func isLikelyPerson(name string) bool {
	bad := []string{"公司", "集团", "大学", "学院", "中心", "银行", "广场", "酒店", "大厦", "路", "街", "道", "馆", "站", "室", "楼"}
	for _, x := range bad {
		if strings.Contains(name, x) {
			return false
		}
	}
	r := []rune(name)
	return len(r) >= 2 && len(r) <= 3
}

// Marshal helper
func MustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
