package util

import (
	"regexp"
	"strconv"
	"strings"
)

type BdayCandidate struct {
	Person     string // 可能的人名（空则未知）
	Year       *int
	Month      int
	Day        int
	Confidence float32
}

// 常见文本样式（微信 OCR 友好）：
// 1) 「小红：我生日是 1998年5月20日 / 5月20日 / 5-20 / 5.20」
// 2) 「小红 生日 在 5月20日」
// 3) 「我 的 生日 是 5月20」(无名，默认不入库以免脏数据)
// 4) 「生日 0520」(弱匹配，默认不入库)

var (
	reNamedBirthday = regexp.MustCompile(`(?m)([\p{Han}A-Za-z0-9_]{2,16})[:：].{0,12}?(?:我?的?生日|生日|出生[日日期]|生日是|生日在)[^\d]*(?:(\d{4})[年/\.-])?\s*(\d{1,2})[月/\.-](\d{1,2})[日号]?`)
	reInlineNamed   = regexp.MustCompile(`(?m)([\p{Han}A-Za-z0-9_]{2,16}).{0,10}?(?:的)?生日[^\d]*(?:(\d{4})[年/\.-])?\s*(\d{1,2})[月/\.-](\d{1,2})[日号]?`)
	reFirstPerson   = regexp.MustCompile(`(?m)我(?:的)?生日(?:是|在)?[^\d]*(?:(\d{4})[年/\.-])?\s*(\d{1,2})[月/\.-](\d{1,2})[日号]?`)
	reCompactMD     = regexp.MustCompile(`生日.{0,6}?(\d{2})(\d{2})`)
)

func atoiPtr(s string) *int {
	if s == "" {
		return nil
	}
	i := atoi(s)
	return &i
}

func ExtractBirthdays(text string) []BdayCandidate {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil
	}
	var out []BdayCandidate

	// 1) 小红：我生日是 5月20
	for _, m := range reNamedBirthday.FindAllStringSubmatch(t, -1) {
		out = append(out, BdayCandidate{
			Person:     strings.TrimSpace(m[1]),
			Year:       atoiPtr(m[2]),
			Month:      atoi(m[3]),
			Day:        atoi(m[4]),
			Confidence: 0.95,
		})
	}
	// 2) 小红 生日 5月20
	for _, m := range reInlineNamed.FindAllStringSubmatch(t, -1) {
		out = append(out, BdayCandidate{
			Person:     strings.TrimSpace(m[1]),
			Year:       atoiPtr(m[2]),
			Month:      atoi(m[3]),
			Day:        atoi(m[4]),
			Confidence: 0.9,
		})
	}
	// 3) 我 的 生日 …（无名：默认仅返回候选，不入库）
	for _, m := range reFirstPerson.FindAllStringSubmatch(t, -1) {
		out = append(out, BdayCandidate{
			Person:     "",
			Year:       atoiPtr(m[1]),
			Month:      atoi(m[2]),
			Day:        atoi(m[3]),
			Confidence: 0.8,
		})
	}
	// 4) 生日 0520（弱）
	for _, m := range reCompactMD.FindAllStringSubmatch(t, -1) {
		out = append(out, BdayCandidate{
			Person:     "",
			Year:       nil,
			Month:      atoi(m[1]),
			Day:        atoi(m[2]),
			Confidence: 0.6,
		})
	}
	return out
}

func FormatBirthday(year *int, month, day int) string {
	if year != nil && *year > 0 {
		return strconv.Itoa(*year) + "年" + strconv.Itoa(month) + "月" + strconv.Itoa(day) + "日"
	}
	return strconv.Itoa(month) + "月" + strconv.Itoa(day) + "日"
}
