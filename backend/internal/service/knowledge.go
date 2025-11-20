package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/extract"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/vec"
)

// =====================
//  对外能力
// =====================

// IngestNote: 将 Note 归纳为一条 KnowledgeItem（不依赖 extract.Result 的具体字段）
func IngestNote(n *models.Note) error {
	if n == nil {
		return errors.New("nil note")
	}

	title := strings.TrimSpace(n.Title)
	if title == "" {
		title = safeCut(strings.TrimSpace(n.Raw), 120)
	}
	text := strings.TrimSpace(n.Raw)
	if text == "" {
		text = strings.TrimSpace(n.Clean)
	}

	// 可选：跑规则抽取，但本函数不读取具体字段，避免字段不匹配导致编译错误
	_ = extract.ExtractByRules(text, nil, "09:00", false)

	kws := topKeywords(title + " " + text)

	ki := models.KnowledgeItem{
		Kind:  "note",
		RefID: &n.ID,
		Title: title,
		Text:  text,
	}
	if b, _ := json.Marshal(kws); len(b) > 0 {
		ki.Keywords = b
	}

	// 尝试生成嵌入（若未正确配置，将静默跳过，不阻断主流程）
	if emb, _ := tryEmbed(text); len(emb) > 0 {
		if b, _ := json.Marshal(emb); len(b) > 0 {
			ki.Embedding = b
		}
	}

	return db.DB().Create(&ki).Error
}

// IngestChat: 将一次问答归纳为 KnowledgeItem
func IngestChat(threadID uint, userQ, assistantA string) error {
	u := strings.TrimSpace(userQ)
	a := strings.TrimSpace(assistantA)
	if u == "" && a == "" {
		return errors.New("empty qa")
	}

	title := u
	if len([]rune(title)) > 60 {
		title = string([]rune(title)[:60])
	}
	text := a
	if text == "" {
		text = u
	}

	// 不依赖 extract.Result 的字段
	_ = extract.ExtractByRules(u+"\n"+a, nil, "09:00", false)

	kws := topKeywords(u + " " + a)

	ki := models.KnowledgeItem{
		Kind:  "chat",
		Title: safeCut(title, 120),
		Text:  text,
	}
	if b, _ := json.Marshal(kws); len(b) > 0 {
		ki.Keywords = b
	}
	if emb, _ := tryEmbed(u + " " + a); len(emb) > 0 {
		if b, _ := json.Marshal(emb); len(b) > 0 {
			ki.Embedding = b
		}
	}
	return db.DB().Create(&ki).Error
}

// BuildContext: 为提问构建“外脑上下文”（关键词检索 + 可选向量重排）
func BuildContext(q string, limit int) ([]string, error) {
	if limit <= 0 || limit > 8 {
		limit = 5
	}
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, nil
	}

	terms := tokenizeForQuery(q)
	if len(terms) == 0 {
		terms = []string{q}
	}

	type row struct {
		ID    uint
		Title string
		Text  string
		Score float64
	}
	var rows []row

	// Note 搜索
	{
		var notes []models.Note
		db.DB().Model(&models.Note{}).
			Select("id,title,raw as content").
			Where("title LIKE ? OR raw LIKE ?", like(q), like(q)).
			Order("updated_at DESC").
			Limit(40).
			Find(&notes)

		for _, n := range notes {
			score := keywordScore(n.Title+" "+n.Raw, terms)
			rows = append(rows, row{ID: n.ID, Title: n.Title, Text: n.Raw, Score: score})
		}
	}

	// KnowledgeItem 搜索
	{
		var kis []models.KnowledgeItem
		db.DB().Model(&models.KnowledgeItem{}).
			Select("id,title,text").
			Where("title LIKE ? OR text LIKE ?", like(q), like(q)).
			Order("updated_at DESC").
			Limit(80).
			Find(&kis)

		for _, k := range kis {
			score := keywordScore(k.Title+" "+k.Text, terms)
			rows = append(rows, row{ID: k.ID, Title: k.Title, Text: k.Text, Score: score})
		}
	}

	// 如果需要，你可以在此读取 KnowledgeItem.Embedding 做向量重排
	// 为了避免与你现有 vec 包接口不匹配，这里只保留关键词得分排序
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Score > rows[j].Score })
	if len(rows) > limit {
		rows = rows[:limit]
	}

	out := make([]string, 0, len(rows))
	for _, r := range rows {
		snippet := firstNLines(r.Text, 6)
		if r.Title != "" {
			out = append(out, fmt.Sprintf("【%s】\n%s", r.Title, snippet))
		} else {
			out = append(out, snippet)
		}
	}
	return out, nil
}

// GenerateDailySummary: 生成某天的知识摘要（无需 LLM 的兜底版）
func GenerateDailySummary(day time.Time) (models.KnowledgeSummary, error) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	end := start.Add(24 * time.Hour)

	var exist models.KnowledgeSummary
	if err := db.DB().Where("period = ? AND start = ?", "day", start).First(&exist).Error; err == nil {
		return exist, nil
	}

	var items []models.KnowledgeItem
	if err := db.DB().
		Where("updated_at >= ? AND updated_at < ?", start, end).
		Order("updated_at ASC").
		Find(&items).Error; err != nil {
		return models.KnowledgeSummary{}, err
	}

	var notes []models.Note
	db.DB().
		Where("updated_at >= ? AND updated_at < ?", start, end).
		Order("updated_at ASC").
		Find(&notes)

	b := &strings.Builder{}
	fmt.Fprintf(b, "今天的素材：\n")
	for _, n := range notes {
		fmt.Fprintf(b, "- Note: %s\n", safeCut(strings.TrimSpace(n.Title+" "+n.Raw), 400))
	}
	for _, k := range items {
		fmt.Fprintf(b, "- Knowledge: %s\n", safeCut(strings.TrimSpace(k.Title+" "+k.Text), 400))
	}

	bullets := naiveSummarize(b.String())
	title := start.Format("2006-01-02") + " 知识小结"

	sum := models.KnowledgeSummary{
		Period:  "day",
		Start:   start,
		End:     end,
		Title:   title,
		Summary: strings.Join(bullets, "\n"),
	}
	if pb, _ := json.Marshal(bullets); len(pb) > 0 {
		sum.Bullets = pb
	}
	if err := db.DB().Create(&sum).Error; err != nil {
		return models.KnowledgeSummary{}, err
	}
	return sum, nil
}

// GenerateWeeklySummary 生成周总结
func GenerateWeeklySummary(weekStart time.Time) (models.KnowledgeSummary, error) {
	// 计算周的开始和结束（周一到周日）
	weekday := int(weekStart.Weekday())
	if weekday == 0 {
		weekday = 7 // 周日作为第7天
	}
	start := time.Date(weekStart.Year(), weekStart.Month(), weekStart.Day()-weekday+1, 0, 0, 0, 0, weekStart.Location())
	end := start.AddDate(0, 0, 7)

	var exist models.KnowledgeSummary
	if err := db.DB().Where("period = ? AND start = ?", "week", start).First(&exist).Error; err == nil {
		return exist, nil
	}

	// 获取该周的所有日总结
	var dailySummaries []models.KnowledgeSummary
	if err := db.DB().
		Where("period = ? AND start >= ? AND start < ?", "day", start, end).
		Order("start ASC").
		Find(&dailySummaries).Error; err != nil {
		return models.KnowledgeSummary{}, err
	}

	// 如果没有日总结，生成它们
	if len(dailySummaries) == 0 {
		for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
			if daily, err := GenerateDailySummary(d); err == nil {
				dailySummaries = append(dailySummaries, daily)
			}
		}
	}

	// 聚合周总结
	b := &strings.Builder{}
	fmt.Fprintf(b, "本周（%s 至 %s）知识总结：\n\n", start.Format("2006-01-02"), end.AddDate(0, 0, -1).Format("2006-01-02"))
	
	var allBullets []string
	var refIDs []uint
	
	for _, daily := range dailySummaries {
		fmt.Fprintf(b, "【%s】\n%s\n\n", daily.Start.Format("01-02"), daily.Summary)
		
		// 提取每日的关键点
		var bullets []string
		if err := json.Unmarshal(daily.Bullets, &bullets); err == nil {
			allBullets = append(allBullets, bullets...)
		}
		
		// 收集引用ID
		var dailyRefIDs []uint
		if err := json.Unmarshal(daily.RefIDs, &dailyRefIDs); err == nil {
			refIDs = append(refIDs, dailyRefIDs...)
		}
	}

	// 生成周总结的关键点（去重并限制数量）
	uniqueBullets := uniqStrings(allBullets)
	if len(uniqueBullets) > 20 {
		uniqueBullets = uniqueBullets[:20]
	}

	title := start.Format("2006-01-02") + " 至 " + end.AddDate(0, 0, -1).Format("2006-01-02") + " 知识周结"

	sum := models.KnowledgeSummary{
		Period:  "week",
		Start:   start,
		End:     end,
		Title:   title,
		Summary: b.String(),
	}
	if pb, _ := json.Marshal(uniqueBullets); len(pb) > 0 {
		sum.Bullets = pb
	}
	if refIDsJSON, _ := json.Marshal(refIDs); len(refIDsJSON) > 0 {
		sum.RefIDs = refIDsJSON
	}
	
	if err := db.DB().Create(&sum).Error; err != nil {
		return models.KnowledgeSummary{}, err
	}
	return sum, nil
}

// GenerateMonthlySummary 生成月总结
func GenerateMonthlySummary(monthStart time.Time) (models.KnowledgeSummary, error) {
	// 计算月的开始和结束
	start := time.Date(monthStart.Year(), monthStart.Month(), 1, 0, 0, 0, 0, monthStart.Location())
	end := start.AddDate(0, 1, 0)

	var exist models.KnowledgeSummary
	if err := db.DB().Where("period = ? AND start = ?", "month", start).First(&exist).Error; err == nil {
		return exist, nil
	}

	// 获取该月的所有周总结
	var weeklySummaries []models.KnowledgeSummary
	if err := db.DB().
		Where("period = ? AND start >= ? AND start < ?", "week", start, end).
		Order("start ASC").
		Find(&weeklySummaries).Error; err != nil {
		return models.KnowledgeSummary{}, err
	}

	// 如果没有周总结，生成它们
	if len(weeklySummaries) == 0 {
		for w := start; w.Before(end); {
			weekEnd := w.AddDate(0, 0, 7)
			if weekEnd.After(end) {
				weekEnd = end
			}
			if weekly, err := GenerateWeeklySummary(w); err == nil {
				weeklySummaries = append(weeklySummaries, weekly)
			}
			w = weekEnd
		}
	}

	// 聚合月总结
	b := &strings.Builder{}
	fmt.Fprintf(b, "本月（%s）知识总结：\n\n", start.Format("2006年01月"))
	
	var allBullets []string
	var refIDs []uint
	
	for _, weekly := range weeklySummaries {
		fmt.Fprintf(b, "【第%d周 %s 至 %s】\n%s\n\n", 
			(int(weekly.Start.Sub(start).Hours())/24/7)+1,
			weekly.Start.Format("01-02"), 
			weekly.End.AddDate(0, 0, -1).Format("01-02"),
			firstNLines(weekly.Summary, 10))
		
		// 提取每周的关键点
		var bullets []string
		if err := json.Unmarshal(weekly.Bullets, &bullets); err == nil {
			allBullets = append(allBullets, bullets...)
		}
		
		// 收集引用ID
		var weeklyRefIDs []uint
		if err := json.Unmarshal(weekly.RefIDs, &weeklyRefIDs); err == nil {
			refIDs = append(refIDs, weeklyRefIDs...)
		}
	}

	// 生成月总结的关键点（去重并限制数量）
	uniqueBullets := uniqStrings(allBullets)
	if len(uniqueBullets) > 30 {
		uniqueBullets = uniqueBullets[:30]
	}

	title := start.Format("2006年01月") + " 知识月结"

	sum := models.KnowledgeSummary{
		Period:  "month",
		Start:   start,
		End:     end,
		Title:   title,
		Summary: b.String(),
	}
	if pb, _ := json.Marshal(uniqueBullets); len(pb) > 0 {
		sum.Bullets = pb
	}
	if refIDsJSON, _ := json.Marshal(refIDs); len(refIDsJSON) > 0 {
		sum.RefIDs = refIDsJSON
	}
	
	if err := db.DB().Create(&sum).Error; err != nil {
		return models.KnowledgeSummary{}, err
	}
	return sum, nil
}

// =====================
//  辅助函数
// =====================

func like(q string) string { return "%" + strings.TrimSpace(q) + "%" }

func safeCut(s string, n int) string {
	s = strings.TrimSpace(s)
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n])
}

func firstNLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.Join(lines, "\n")
}

func uniqStrings(xs []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		x = strings.TrimSpace(x)
		if x == "" {
			continue
		}
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	return out
}

// 非依赖 vec.TokenizeForQuery：本地实现一个够用的 tokenizer
func tokenizeForQuery(q string) []string {
	q = strings.ToLower(q)
	// 简易切词：按空白和常见分隔符拆
	seps := " ,.;:!?，。；：！？（）()[]【】{}<>《》\"'|\t\r\n"
	fields := strings.FieldsFunc(q, func(r rune) bool { return strings.ContainsRune(seps, r) })
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		// 过滤掉过短 token
		if len([]rune(f)) >= 2 {
			out = append(out, f)
		}
	}
	return uniqStrings(out)
}

// 简易关键词打分
func keywordScore(text string, terms []string) float64 {
	s := strings.ToLower(text)
	score := 0.0
	for _, t := range terms {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" {
			continue
		}
		if strings.Contains(s, t) {
			score += 1.0
		}
	}
	return score
}

// 简易关键词提取：用于 KnowledgeItem.Keywords
func topKeywords(text string) []string {
	terms := tokenizeForQuery(text)
	// 去重后前 12 个
	if len(terms) > 12 {
		terms = terms[:12]
	}
	return terms
}

// 封装嵌入：按你项目签名使用 vec.NewEmbedder(*config.Config)
func tryEmbed(text string) ([]float32, error) {
	cfg := config.New()
	emb := vec.NewEmbedder(cfg) // 你的 vec.NewEmbedder 要求 *config.Config
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return emb.EmbedText(ctx, text)
}

// 基于纯文本的朴素摘要（无 LLM 兜底）
func naiveSummarize(s string) []string {
	lines := strings.Split(s, "\n")
	bullets := make([]string, 0, 6)
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		bullets = append(bullets, "- "+safeCut(l, 120))
		if len(bullets) >= 6 {
			break
		}
	}
	if len(bullets) == 0 {
		bullets = []string{"- 当天没有可用素材"}
	}
	return bullets
}
