package api

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/vec"
)

type SearchReq struct {
	Q      string   `form:"q" json:"q" binding:"required"`
	Limit  int      `form:"limit" json:"limit"`
	From   string   `form:"from" json:"from"`   // 可选：YYYY-MM-DD
	To     string   `form:"to" json:"to"`        // 可选
	Kinds  []string `form:"kinds" json:"kinds"` // 可选：note,reminder,promise 等
	Tags   []string `form:"tags" json:"tags"`   // 可选：标签筛选
	Source string   `form:"source" json:"source"` // 可选：来源筛选
	SortBy string   `form:"sort_by" json:"sort_by"` // 可选：time,relevance
}

type SearchItem struct {
	ID        uint      `json:"id"`
	Kind      string    `json:"kind"` // note|reminder|promise
	Title     string    `json:"title"`
	Snippet   string    `json:"snippet"`
	Score     float64   `json:"score,omitempty"` // 相关性得分
	CreatedAt time.Time `json:"created_at"`
	Source    string    `json:"source,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	// 高亮字段
	HighlightedTitle   string   `json:"highlighted_title,omitempty"`   // 高亮后的标题
	HighlightedSnippet string   `json:"highlighted_snippet,omitempty"`  // 高亮后的摘要
	MatchedTerms       []string `json:"matched_terms,omitempty"`        // 匹配的关键词
}

func mountSearch(g *gin.RouterGroup, cfg *config.Config) {
	g.GET("/search", func(c *gin.Context) { handleSearch(c, cfg) })
	g.GET("/search/advanced", func(c *gin.Context) { handleAdvancedSearch(c, cfg) })
}

func handleSearch(c *gin.Context, cfg *config.Config) {
	var req SearchReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}
	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var fromTime, toTime *time.Time
	if strings.TrimSpace(req.From) != "" {
		if t, err := time.Parse("2006-01-02", req.From); err == nil {
			fromTime = &t
		}
	}
	if strings.TrimSpace(req.To) != "" {
		if t, err := time.Parse("2006-01-02", req.To); err == nil {
			toTime = &t
		}
	}

	like := "%" + req.Q + "%"

	var items []SearchItem

	// 优化：尝试使用向量检索（优先 Qdrant，否则本地 TF-IDF）
	var noteIDs []uint
	
	if vec.QdrantEnabled(cfg) && cfg.EmbedEnabled {
		// 使用 Qdrant 向量搜索
		embedder := vec.NewEmbedder(cfg)
		hits, err := vec.SearchWithFallback(c.Request.Context(), cfg, req.Q, limit*2, embedder)
		if err == nil && len(hits) > 0 {
			noteIDs = make([]uint, 0, len(hits))
			for _, hit := range hits {
				noteIDs = append(noteIDs, hit.ID)
			}
		}
	}
	
	// 如果 Qdrant 未启用或搜索失败，使用本地 TF-IDF
	if len(noteIDs) == 0 {
		_ = vec.EnsureIndex()
		noteIDs = vec.SearchTopK(req.Q, limit*2)
	}

	// Notes - 优化：优先使用向量检索结果
	{
		var notes []models.Note
		d := db.DB().Model(&models.Note{})
		
		// 如果有向量检索结果，优先使用
		if len(noteIDs) > 0 {
			d = d.Where("id IN ?", noteIDs)
		} else {
			// 回退到 LIKE 查询
			d = d.Where("title LIKE ? OR raw LIKE ? OR clean LIKE ?", like, like, like)
		}
		
		if fromTime != nil {
			d = d.Where("created_at >= ?", *fromTime)
		}
		if toTime != nil {
			d = d.Where("created_at < ?", *toTime)
		}
		if strings.TrimSpace(req.Source) != "" {
			d = d.Where("source = ?", req.Source)
		}
		
		// 排序：如果有向量结果，按 ID 顺序（相关性）；否则按时间
		if len(noteIDs) > 0 {
			// 保持向量检索的顺序（相关性排序）- 使用 GORM 的 Order 和 CASE WHEN
			// 构建 CASE WHEN 语句来保持顺序
			orderClause := "CASE id"
			for i, id := range noteIDs {
				orderClause += fmt.Sprintf(" WHEN %d THEN %d", id, i)
			}
			orderClause += " ELSE 999999 END"
			d = d.Order(orderClause)
		} else {
			d = d.Order("created_at DESC")
		}
		
		d = d.Limit(limit).Find(&notes)
		
		for _, n := range notes {
			// 计算相关性得分（简单实现）
			fullText := n.Title + " " + firstNonEmpty(n.Clean, n.Raw)
			score := calculateRelevanceScore(fullText, req.Q)
			
			// 生成高亮
			highlightedTitle, titleTerms := highlightText(n.Title, req.Q)
			snippet, highlightedSnippet := makeHighlightedSnippet(firstNonEmpty(n.Clean, n.Raw), req.Q)
			
			// 合并匹配的关键词
			matchedTerms := titleTerms
			_, snippetTerms := highlightText(snippet, req.Q)
			termMap := make(map[string]bool)
			for _, term := range matchedTerms {
				termMap[strings.ToLower(term)] = true
			}
			for _, term := range snippetTerms {
				lowerTerm := strings.ToLower(term)
				if !termMap[lowerTerm] {
					matchedTerms = append(matchedTerms, term)
					termMap[lowerTerm] = true
				}
			}
			
			items = append(items, SearchItem{
				ID:                n.ID,
				Kind:              "note",
				Title:             n.Title,
				Snippet:           snippet,
				Score:             score,
				CreatedAt:         n.CreatedAt,
				Source:            n.Source,
				HighlightedTitle:  highlightedTitle,
				HighlightedSnippet: highlightedSnippet,
				MatchedTerms:      matchedTerms,
			})
		}
	}

	// Reminders
	{
		var rs []models.Reminder
		d := db.DB().Model(&models.Reminder{})
		if fromTime != nil {
			d = d.Where("created_at >= ?", *fromTime)
		}
		if toTime != nil {
			d = d.Where("created_at < ?", *toTime)
		}
		d = d.Where("text LIKE ?", like).
			Order("created_at DESC").
			Limit(limit).
			Find(&rs)
		for _, r := range rs {
			title := r.Text
			score := calculateRelevanceScore(title, req.Q)
			highlightedTitle, titleTerms := highlightText(title, req.Q)
			snippet, highlightedSnippet := makeHighlightedSnippet(title, req.Q)
			
			items = append(items, SearchItem{
				ID:                r.ID,
				Kind:              "reminder",
				Title:             title,
				Snippet:           snippet,
				Score:             score,
				CreatedAt:         r.CreatedAt,
				HighlightedTitle:  highlightedTitle,
				HighlightedSnippet: highlightedSnippet,
				MatchedTerms:      titleTerms,
			})
		}
	}

	// Promises（新增）
	{
		var prom []models.Promise
		d := db.DB().Model(&models.Promise{})
		if fromTime != nil {
			d = d.Where("created_at >= ?", *fromTime)
		}
		if toTime != nil {
			d = d.Where("created_at < ?", *toTime)
		}
		d = d.Where("text LIKE ?", like).
			Order("created_at DESC").
			Limit(limit).
			Find(&prom)
		for _, p := range prom {
			score := calculateRelevanceScore(p.Text, req.Q)
			highlightedTitle, titleTerms := highlightText(p.Text, req.Q)
			snippet, highlightedSnippet := makeHighlightedSnippet(p.Text, req.Q)
			
			items = append(items, SearchItem{
				ID:                p.ID,
				Kind:              "promise",
				Title:             p.Text,
				Snippet:           snippet,
				Score:             score,
				CreatedAt:         p.CreatedAt,
				HighlightedTitle:  highlightedTitle,
				HighlightedSnippet: highlightedSnippet,
				MatchedTerms:      titleTerms,
			})
		}
	}

	// 排序：根据 sort_by 参数
	sortBy := strings.ToLower(strings.TrimSpace(req.SortBy))
	if sortBy == "relevance" {
		// 按相关性得分排序
		sort.Slice(items, func(i, j int) bool {
			if items[i].Score != items[j].Score {
				return items[i].Score > items[j].Score
			}
			return items[i].CreatedAt.After(items[j].CreatedAt)
		})
	} else {
		// 默认按时间降序
		sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	}
	
	if len(items) > limit {
		items = items[:limit]
	}

	c.JSON(200, resp.OK(gin.H{
		"items": items,
		"total": len(items),
		"query": req.Q,
	}))
}

// makeSnippet 生成摘要（不包含高亮）
func makeSnippet(text, q string) string {
	if text == "" || q == "" {
		if len(text) > 180 {
			return text[:180] + "…"
		}
		return text
	}
	low := strings.ToLower(text)
	q2 := strings.ToLower(q)
	idx := strings.Index(low, q2)
	if idx < 0 {
		if len(text) > 180 {
			return text[:180] + "…"
		}
		return text
	}
	start := idx - 60
	if start < 0 {
		start = 0
	}
	end := idx + len(q) + 60
	if end > len(text) {
		end = len(text)
	}
	snip := text[start:end]
	if start > 0 {
		snip = "…" + snip
	}
	if end < len(text) {
		snip = snip + "…"
	}
	return snip
}

// highlightText 高亮文本中的关键词
// 返回高亮后的HTML字符串和匹配的关键词列表
func highlightText(text, query string) (highlighted string, matchedTerms []string) {
	if text == "" || query == "" {
		return text, nil
	}

	// 分词查询（支持空格分隔的多个关键词）
	terms := strings.Fields(strings.TrimSpace(query))
	if len(terms) == 0 {
		return text, nil
	}

	// 去重并转换为小写用于匹配
	termMap := make(map[string]bool)
	lowerTerms := make([]string, 0, len(terms))
	for _, term := range terms {
		term = strings.TrimSpace(term)
		if term == "" {
			continue
		}
		lowerTerm := strings.ToLower(term)
		if !termMap[lowerTerm] {
			termMap[lowerTerm] = true
			lowerTerms = append(lowerTerms, lowerTerm)
			matchedTerms = append(matchedTerms, term) // 保留原始大小写
		}
	}

	if len(lowerTerms) == 0 {
		return text, nil
	}

	// 构建正则表达式（不区分大小写）
	// 对每个关键词进行转义，然后组合
	escapedTerms := make([]string, len(lowerTerms))
	for i, term := range lowerTerms {
		escapedTerms[i] = regexp.QuoteMeta(term)
	}
	pattern := "(" + strings.Join(escapedTerms, "|") + ")"
	re := regexp.MustCompile("(?i)" + pattern)
	
	// 替换为高亮标记（使用特殊标记，前端再转换为HTML）
	highlighted = re.ReplaceAllStringFunc(text, func(match string) string {
		return "{{HIGHLIGHT_START}}" + match + "{{HIGHLIGHT_END}}"
	})

	return highlighted, matchedTerms
}

// makeHighlightedSnippet 生成带高亮的摘要
func makeHighlightedSnippet(text, q string) (snippet string, highlighted string) {
	if text == "" || q == "" {
		if len(text) > 180 {
			snippet = text[:180] + "…"
		} else {
			snippet = text
		}
		highlighted = snippet
		return
	}

	low := strings.ToLower(text)
	q2 := strings.ToLower(q)
	idx := strings.Index(low, q2)
	if idx < 0 {
		if len(text) > 180 {
			snippet = text[:180] + "…"
		} else {
			snippet = text
		}
		highlighted = snippet
		return
	}

	start := idx - 60
	if start < 0 {
		start = 0
	}
	end := idx + len(q) + 60
	if end > len(text) {
		end = len(text)
	}
	snip := text[start:end]
	if start > 0 {
		snip = "…" + snip
	}
	if end < len(text) {
		snip = snip + "…"
	}
	snippet = snip

	// 对摘要进行高亮
	highlighted, _ = highlightText(snip, q)
	return
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// handleAdvancedSearch 高级搜索接口
func handleAdvancedSearch(c *gin.Context, cfg *config.Config) {
	var req SearchReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}
	
	// 解析 kinds（支持逗号分隔）
	kinds := req.Kinds
	if len(kinds) == 0 {
		// 从 query 参数解析
		if kindsStr := c.Query("kinds"); kindsStr != "" {
			kinds = strings.Split(kindsStr, ",")
			for i := range kinds {
				kinds[i] = strings.TrimSpace(kinds[i])
			}
		}
	}
	
	// 解析 tags
	tags := req.Tags
	if len(tags) == 0 {
		if tagsStr := c.Query("tags"); tagsStr != "" {
			tags = strings.Split(tagsStr, ",")
			for i := range tags {
				tags[i] = strings.TrimSpace(tags[i])
			}
		}
	}
	
	limit := req.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	
	var fromTime, toTime *time.Time
	if strings.TrimSpace(req.From) != "" {
		if t, err := time.Parse("2006-01-02", req.From); err == nil {
			fromTime = &t
		}
	}
	if strings.TrimSpace(req.To) != "" {
		if t, err := time.Parse("2006-01-02", req.To); err == nil {
			t = t.AddDate(0, 0, 1) // 包含结束日期
			toTime = &t
		}
	}
	
	like := "%" + req.Q + "%"
	var items []SearchItem
	
	// 根据 kinds 筛选
	wantNote := len(kinds) == 0 || contains(kinds, "note")
	wantReminder := len(kinds) == 0 || contains(kinds, "reminder")
	wantPromise := len(kinds) == 0 || contains(kinds, "promise")
	
	// Notes
	if wantNote {
		var notes []models.Note
		d := db.DB().Model(&models.Note{})
		if fromTime != nil {
			d = d.Where("created_at >= ?", *fromTime)
		}
		if toTime != nil {
			d = d.Where("created_at <= ?", *toTime)
		}
		if strings.TrimSpace(req.Source) != "" {
			d = d.Where("source = ?", req.Source)
		}
		// 标签筛选（JSON 字段）
		if len(tags) > 0 {
			for _, tag := range tags {
				d = d.Where("JSON_CONTAINS(tags, ?)", `"`+tag+`"`)
			}
		}
		if req.Q != "" {
			d = d.Where("title LIKE ? OR raw LIKE ? OR clean LIKE ?", like, like, like)
		}
		d = d.Order("created_at DESC").Limit(limit).Find(&notes)
		
		for _, n := range notes {
			fullText := n.Title + " " + firstNonEmpty(n.Clean, n.Raw)
			score := calculateRelevanceScore(fullText, req.Q)
			highlightedTitle, titleTerms := highlightText(n.Title, req.Q)
			snippet, highlightedSnippet := makeHighlightedSnippet(firstNonEmpty(n.Clean, n.Raw), req.Q)
			
			matchedTerms := titleTerms
			_, snippetTerms := highlightText(snippet, req.Q)
			termMap := make(map[string]bool)
			for _, term := range matchedTerms {
				termMap[strings.ToLower(term)] = true
			}
			for _, term := range snippetTerms {
				lowerTerm := strings.ToLower(term)
				if !termMap[lowerTerm] {
					matchedTerms = append(matchedTerms, term)
					termMap[lowerTerm] = true
				}
			}
			
			items = append(items, SearchItem{
				ID:                n.ID,
				Kind:              "note",
				Title:             n.Title,
				Snippet:           snippet,
				Score:             score,
				CreatedAt:         n.CreatedAt,
				Source:            n.Source,
				HighlightedTitle:  highlightedTitle,
				HighlightedSnippet: highlightedSnippet,
				MatchedTerms:      matchedTerms,
			})
		}
	}
	
	// Reminders
	if wantReminder {
		var rs []models.Reminder
		d := db.DB().Model(&models.Reminder{})
		if fromTime != nil {
			d = d.Where("created_at >= ?", *fromTime)
		}
		if toTime != nil {
			d = d.Where("created_at <= ?", *toTime)
		}
		if req.Q != "" {
			d = d.Where("text LIKE ?", like)
		}
		d = d.Order("created_at DESC").Limit(limit).Find(&rs)
		
		for _, r := range rs {
			score := calculateRelevanceScore(r.Text, req.Q)
			items = append(items, SearchItem{
				ID:        r.ID,
				Kind:      "reminder",
				Title:     r.Text,
				Snippet:   makeSnippet(r.Text, req.Q),
				Score:     score,
				CreatedAt: r.CreatedAt,
			})
		}
	}
	
	// Promises
	if wantPromise {
		var prom []models.Promise
		d := db.DB().Model(&models.Promise{})
		if fromTime != nil {
			d = d.Where("created_at >= ?", *fromTime)
		}
		if toTime != nil {
			d = d.Where("created_at <= ?", *toTime)
		}
		if req.Q != "" {
			d = d.Where("text LIKE ?", like)
		}
		d = d.Order("created_at DESC").Limit(limit).Find(&prom)
		
		for _, p := range prom {
			score := calculateRelevanceScore(p.Text, req.Q)
			highlightedTitle, titleTerms := highlightText(p.Text, req.Q)
			snippet, highlightedSnippet := makeHighlightedSnippet(p.Text, req.Q)
			
			items = append(items, SearchItem{
				ID:                p.ID,
				Kind:              "promise",
				Title:             p.Text,
				Snippet:           snippet,
				Score:             score,
				CreatedAt:         p.CreatedAt,
				HighlightedTitle:  highlightedTitle,
				HighlightedSnippet: highlightedSnippet,
				MatchedTerms:      titleTerms,
			})
		}
	}
	
	// 排序
	sortBy := strings.ToLower(strings.TrimSpace(req.SortBy))
	if sortBy == "relevance" {
		sort.Slice(items, func(i, j int) bool {
			if items[i].Score != items[j].Score {
				return items[i].Score > items[j].Score
			}
			return items[i].CreatedAt.After(items[j].CreatedAt)
		})
	} else {
		sort.Slice(items, func(i, j int) bool {
			return items[i].CreatedAt.After(items[j].CreatedAt)
		})
	}
	
	if len(items) > limit {
		items = items[:limit]
	}
	
	c.JSON(200, resp.OK(gin.H{
		"items": items,
		"total": len(items),
		"query": req.Q,
		"filters": gin.H{
			"kinds":  kinds,
			"tags":   tags,
			"source": req.Source,
			"from":   req.From,
			"to":     req.To,
		},
	}))
}

// 辅助函数
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, item) {
			return true
		}
	}
	return false
}

func calculateRelevanceScore(text, query string) float64 {
	if query == "" {
		return 0
	}
	textLower := strings.ToLower(text)
	queryLower := strings.ToLower(query)
	
	// 简单相关性计算：关键词出现次数和位置
	score := 0.0
	queryWords := strings.Fields(queryLower)
	
	for _, word := range queryWords {
		if word == "" {
			continue
		}
		count := strings.Count(textLower, word)
		if count > 0 {
			// 标题中的匹配权重更高
			if strings.Contains(strings.ToLower(text[:min(len(text), 100)]), word) {
				score += float64(count) * 2.0
			} else {
				score += float64(count) * 1.0
			}
		}
	}
	
	return score
}


func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
