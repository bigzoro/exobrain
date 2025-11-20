package service

import (
	"crypto/sha1"
	"encoding/hex"
	"regexp"
	"strings"
	"time"

	"exobrain/backend/internal/models"

	"gorm.io/gorm"
)

// ExtractAndCreatePromisesForNote 从 Note 文本中抽取“承诺/跟进”，并以幂等方式写入 Promise 表。
func ExtractAndCreatePromisesForNote(tx *gorm.DB, n *models.Note) error {
	if n == nil {
		return nil
	}
	text := strings.TrimSpace(firstNonEmpty(n.Clean, n.Raw, n.Title))
	if text == "" {
		return nil
	}

	// 找到涉及的人（简单策略：匹配已存在的 person 名字）
	personID := uint(0)
	var persons []models.Person
	_ = tx.Model(&models.Person{}).Select("id, name").Find(&persons).Error
	for _, p := range persons {
		if p.Name != "" && strings.Contains(text, p.Name) {
			personID = p.ID
			break
		}
	}
	// 未命中人名也允许创建（PersonID=0），后续在界面归属或合并

	// 抽取候选句子（按句号/换行分句）
	sents := splitSentences(text)

	// 规则：含“会/要/尽快/马上/安排/处理/提交/发送/回复/对接/更新/给到/给我/给他/给她”之一视为承诺句
	rxVerb := regexp.MustCompile(`(?i)(会|要|尽快|马上|安排|处理|提交|发送|发给|回复|对接|更新|给到|给我|给他|给她)`)

	// 提取日期
	now := time.Now()
	for _, s := range sents {
		// 过滤太短的句子
		rs := []rune(strings.TrimSpace(s))
		if len(rs) < 4 {
			continue
		}
		if !rxVerb.MatchString(s) {
			continue
		}
		due := parseDueDate(s, now)
		// 生成幂等指纹
		fpr := promiseFingerprint(uint64(personID), n.ID, s, due)
		var exist int64
		_ = tx.Model(&models.Promise{}).Where("source_note_id = ? AND status = ? AND text_hash = ?", n.ID, "pending", fpr).Count(&exist).Error
		if exist > 0 {
			continue
		}
		row := models.Promise{
			PersonID:   personID,
			Text:       strings.TrimSpace(s),
			DueAt:      due,
			Status:     "pending",
			SourceNote: &n.ID,
		}
		if err := tx.Create(&row).Error; err != nil {
			continue
		}
		// 写入文本指纹，确保幂等
		_ = tx.Model(&row).Updates(map[string]any{"text_hash": fpr}).Error

		_ = EnsureReminderForPromise(tx, &row)
	}
	return nil
}

// --- 内部工具 ---

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func splitSentences(s string) []string {
	// 以中文标点与换行分句
	re := regexp.MustCompile(`[。；;！!？?\n\r]+`)
	parts := re.Split(s, -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func promiseFingerprint(personID uint64, noteID uint, text string, due *time.Time) string {
	h := sha1.New()
	h.Write([]byte(strings.TrimSpace(text)))
	h.Write([]byte{0})
	h.Write([]byte(strings.TrimSpace(timeToKey(due))))
	h.Write([]byte{0})
	h.Write([]byte(strings.TrimSpace(string(rune(personID)))))
	h.Write([]byte{0})
	h.Write([]byte(strings.TrimSpace(string(rune(noteID)))))
	return hex.EncodeToString(h.Sum(nil))
}

func timeToKey(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// parseDueDate 支持：YYYY-MM-DD、MM-DD、“明天/后天/今天”、周一..周日/下周一..下周日、“月底”
func parseDueDate(s string, now time.Time) *time.Time {
	s = strings.TrimSpace(s)
	// 绝对日期：YYYY-MM-DD / YYYY年M月D日
	if m := regexp.MustCompile(`(\d{4})[-/年](\d{1,2})[-/月](\d{1,2})日?`).FindStringSubmatch(s); len(m) == 4 {
		y := atoi(m[1])
		mo := atoi(m[2])
		d := atoi(m[3])
		t := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, now.Location())
		return &t
	}
	// 月-日：MM-DD / M月D日
	if m := regexp.MustCompile(`(\d{1,2})[-/月](\d{1,2})日?`).FindStringSubmatch(s); len(m) == 3 {
		mo := atoi(m[1])
		d := atoi(m[2])
		y := now.Year()
		t := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, now.Location())
		// 若已过去，推到明年
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if !t.After(today) {
			t = time.Date(y+1, time.Month(mo), d, 0, 0, 0, 0, now.Location())
		}
		return &t
	}
	// 相对日期
	switch {
	case strings.Contains(s, "今天"):
		t := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		return &t
	case strings.Contains(s, "明天"):
		t := now.Add(24 * time.Hour)
		t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, now.Location())
		return &t
	case strings.Contains(s, "后天"):
		t := now.Add(48 * time.Hour)
		t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, now.Location())
		return &t
	case strings.Contains(s, "月底"):
		firstNext := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
		t := firstNext.Add(-24 * time.Hour)
		t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, now.Location())
		return &t
	}

	// 周几 / 下周几
	weekMap := map[string]time.Weekday{"一": time.Monday, "二": time.Tuesday, "三": time.Wednesday, "四": time.Thursday, "五": time.Friday, "六": time.Saturday, "日": time.Sunday, "天": time.Sunday}
	if m := regexp.MustCompile(`(下周|下星期)?(周|星期)([一二三四五六日天])`).FindStringSubmatch(s); len(m) == 4 {
		next := m[1] != "" // 是否“下周X”
		target := weekMap[m[3]]
		// 找到下一个目标 weekday（若今天恰好，取今天；若 next=true 再加 7 天）
		delta := int(target - now.Weekday())
		if delta < 0 {
			delta += 7
		}
		if next {
			delta += 7
		}
		t := now.Add(time.Duration(delta) * 24 * time.Hour)
		t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, now.Location())
		return &t
	}

	return nil
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
		}
	}
	return n
}
