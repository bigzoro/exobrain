package api

import (
	"fmt"
	"strings"
	"time"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/util"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type chatReq struct {
	Query string `json:"query" binding:"required"`
}
type chatResp struct {
	Answer string            `json:"answer"`
	Items  []models.Reminder `json:"items,omitempty"`
	Range  map[string]string `json:"range,omitempty"`
}

func mountChat(g *gin.RouterGroup) { g.POST("/chat", handleChat) }

func handleChat(c *gin.Context) {
	var req chatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}
	q := strings.TrimSpace(req.Query)
	if q == "" {
		c.JSON(400, resp.ERR("query is empty"))
		return
	}

	// 1) 生日问答
	if isBirthdayQuery(q) {
		handleBirthdayQA(c, q)
		return
	}

	// 2) “过往事件回顾 / 会议要点 / 聊了什么”
	if looksLikeRecall(q) {
		handleRecallNotes(c, q)
		return
	}

	// 3) 日程/提醒问答（已有）
	handleScheduleQA(c, q)
}

func isBirthdayQuery(q string) bool {
	ls := strings.ToLower(q)
	return strings.Contains(ls, "生日") || strings.Contains(ls, "birthday")
}

func looksLikeRecall(q string) bool {
	ls := strings.ToLower(q)
	keyHints := []string{"聊了什么", "说了什么", "回顾", "要点", "总结", "会议", "纪要", "复盘", "review"}
	for _, k := range keyHints {
		if strings.Contains(ls, k) {
			return true
		}
	}
	return false
}

// ---------- 生日 ----------
func handleBirthdayQA(c *gin.Context, q string) {
	person := util.ExtractLikelyPerson(q)
	if person == "" {
		type Row struct {
			Name  string
			Year  *int
			Month int
			Day   int
		}
		var rows []Row
		err := db.DB().Table("birthdays b").
			Select("p.name, b.year, b.month, b.day").
			Joins("JOIN people p ON p.id = b.person_id").
			Order("p.name asc").
			Find(&rows).Error
		if err != nil {
			c.JSON(500, resp.ERR(err.Error()))
			return
		}
		if len(rows) == 0 {
			c.JSON(200, resp.OK(chatResp{Answer: "还没有记录任何生日。上传聊天截图或保存笔记，我会自动识别并保存。"}))
			return
		}
		var b strings.Builder
		b.WriteString("已记录的生日：\n")
		for i, r := range rows {
			fmt.Fprintf(&b, "%d) %s：%s\n", i+1, r.Name, util.FormatBirthday(r.Year, r.Month, r.Day))
		}
		c.JSON(200, resp.OK(chatResp{Answer: b.String()}))
		return
	}
	type Row struct {
		Name  string
		Year  *int
		Month int
		Day   int
	}
	var row Row
	err := db.DB().Raw(`
SELECT p.name, b.year, b.month, b.day
FROM people p
JOIN birthdays b ON b.person_id = p.id
WHERE p.name = ?
LIMIT 1
`, person).Scan(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}
	if row.Name == "" {
		c.JSON(200, resp.OK(chatResp{Answer: fmt.Sprintf("还没有记录 %s 的生日。你可以上传她/他的聊天截图，我会自动识别。", person)}))
		return
	}
	c.JSON(200, resp.OK(chatResp{Answer: fmt.Sprintf("%s 的生日是：%s", row.Name, util.FormatBirthday(row.Year, row.Month, row.Day))}))
}

// ---------- 过往事件回顾 ----------
func handleRecallNotes(c *gin.Context, q string) {
	now := time.Now()
	rng := util.ParseTimeRangeCN(q, now)
	person := util.ExtractLikelyPerson(q)
	searchQ := strings.TrimSpace(person)
	if searchQ == "" {
		// 无明确人名，则用原始问题做搜索
		searchQ = q
	}

	//items, err := KeywordSearch(searchQ, &rng.Start, &rng.End, 8)
	//if err != nil {
	//	c.JSON(500, resp.ERR(err.Error()))
	//	return
	//}
	//if len(items) == 0 {
	//	msg := fmt.Sprintf("%s未找到相关记录。", rng.Label)
	//	c.JSON(200, resp.OK(chatResp{
	//		Answer: msg,
	//		Range:  map[string]string{"start": rng.Start.Format(time.RFC3339), "end": rng.End.Format(time.RFC3339)},
	//	}))
	//	return
	//}

	var b strings.Builder
	//fmt.Fprintf(&b, "%s与“%s”相关的记录，共 %d 条：\n", rng.Label, searchQ, len(items))
	//for i, it := range items {
	//	//fmt.Fprintf(&b, "%d) %s —— %s\n", i+1, it.CreatedAt.Format("01-02 15:04"), trimLine(it.Snippet, 80))
	//}
	c.JSON(200, resp.OK(chatResp{
		Answer: b.String(),
		Range:  map[string]string{"start": rng.Start.Format(time.RFC3339), "end": rng.End.Format(time.RFC3339)},
	}))
}

// ---------- 日程 ----------
func handleScheduleQA(c *gin.Context, q string) {
	now := time.Now()
	rng := util.ParseTimeRangeCN(q, now)

	filterMeeting := containsAnyFold(q, []string{"会议", "meeting", "日程"})
	person := util.ExtractLikelyPerson(q)

	var items []models.Reminder
	d := db.DB().Model(&models.Reminder{}).
		Where("when_at >= ? AND when_at < ?", rng.Start, rng.End).
		Order("when_at ASC").
		Limit(200)
	if filterMeeting {
		d = d.Where("text LIKE ?", "%会%")
	}
	if person != "" {
		d = d.Where("text LIKE ?", "%"+person+"%")
	}
	if err := d.Find(&items).Error; err != nil {
		c.JSON(500, resp.ERR(err.Error()))
		return
	}
	if len(items) == 0 {
		msg := fmt.Sprintf("%s没有安排。", rng.Label)
		c.JSON(200, resp.OK(chatResp{
			Answer: msg,
			Items:  items,
			Range:  map[string]string{"start": rng.Start.Format(time.RFC3339), "end": rng.End.Format(time.RFC3339)},
		}))
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s共有 %d 条安排：\n", rng.Label, len(items))
	for i, it := range items {
		fmt.Fprintf(&b, "%d) %s —— %s\n", i+1, it.WhenAt.Format("2006-01-02 15:04"), strings.TrimSpace(it.Text))
	}
	c.JSON(200, resp.OK(chatResp{
		Answer: b.String(),
		Items:  items,
		Range:  map[string]string{"start": rng.Start.Format(time.RFC3339), "end": rng.End.Format(time.RFC3339)},
	}))
}

func containsAnyFold(s string, ks []string) bool {
	ls := strings.ToLower(s)
	for _, k := range ks {
		if strings.Contains(ls, strings.ToLower(k)) {
			return true
		}
	}
	return false
}
