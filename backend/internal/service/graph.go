package service

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/util"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	NodePerson   = "person"
	NodeNote     = "note"
	NodeReminder = "reminder"

	LabelMentions    = "mentions"     // note/reminder -> person
	LabelCoMention   = "co_mention"   // person <-> person（同文共现）
	LabelDerivedFrom = "derived_from" // reminder -> note
)

var (
	reHanCandidate = regexp.MustCompile(`([\p{Han}·]{2,4})`)
	reEngCandidate = regexp.MustCompile(`([A-Za-z][A-Za-z\s\.-]{1,30})`)
)

// —— 辅助 —— //

func looksLikeName(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	// 一些常见非人名词，粗过滤
	bad := []string{
		"今天", "明天", "后天", "昨天", "上周", "下周", "本周", "本月", "下月",
		"上午", "下午", "晚上", "中午", "早上",
		"我们", "大家", "同事", "客户", "老板", "朋友",
		"电话", "手机", "微信", "邮箱", "邮件", "短信", "消息", "通知",
		"开会", "会议", "约会", "行程", "安排", "提醒",
		"打电话", "发邮件", "发短信", "发消息", "发通知",
		"打", "发", "送", "回", "写", "看", "说", "做", "去", "来", "开", "关",
	}
	for _, b := range bad {
		if s == b {
			return false
		}
	}
	// 额外检查：如果包含"电话"、"手机"等关键词，也过滤掉
	badKeywords := []string{"电话", "手机", "微信", "邮箱", "邮件", "短信", "消息", "通知"}
	for _, keyword := range badKeywords {
		if strings.Contains(s, keyword) {
			return false
		}
	}
	r := []rune(s)
	return len(r) >= 2 && len(r) <= 8
}

func extractPeopleFromText(t string) []string {
	s := strings.TrimSpace(t)
	set := map[string]struct{}{}
	add := func(x string) {
		x = strings.TrimSpace(x)
		// 严格过滤：必须通过 looksLikeName 检查，且不在停用词列表中
		if x != "" && looksLikeName(x) && !isStopWordInGraph(x) {
			set[x] = struct{}{}
		}
	}
	for _, m := range reHanCandidate.FindAllStringSubmatch(s, -1) {
		if len(m) > 1 {
			add(m[1])
		}
	}
	for _, m := range reEngCandidate.FindAllStringSubmatch(s, -1) {
		if len(m) > 1 {
			add(m[1])
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	return out
}

// isStopWordInGraph 检查是否是停用词（用于 graph.go）
func isStopWordInGraph(s string) bool {
	stopWords := []string{
		"电话", "手机", "微信", "邮箱", "邮件", "短信", "消息", "通知",
		"开会", "会议", "约会", "行程", "安排", "提醒",
		"今天", "明天", "后天", "昨天", "上周", "下周", "本周", "本月", "下月",
		"上午", "下午", "晚上", "中午", "早上",
		"我们", "大家", "同事", "客户", "老板", "朋友",
		"打电话", "发邮件", "发短信", "发消息", "发通知",
		"打", "发", "送", "回", "写", "看", "说", "做", "去", "来", "开", "关",
		"记一下", "帮我", "给", "向", "和", "与", "找", "约", "见", "拜访", "对接", "联系", "会见", "面谈", "同",
	}
	s = strings.TrimSpace(s)
	for _, stop := range stopWords {
		if s == stop {
			return true
		}
	}
	// 额外检查：如果包含"电话"、"手机"等关键词，也过滤掉
	badKeywords := []string{"电话", "手机", "微信", "邮箱", "邮件", "短信", "消息", "通知", "打", "记", "帮", "给", "向"}
	for _, keyword := range badKeywords {
		if strings.Contains(s, keyword) && len([]rune(s)) <= 4 {
			// 如果包含这些关键词且长度较短，很可能是非人名
			return true
		}
	}
	return false
}

// —— 写库操作 —— //

// EnsurePerson 确保人物存在，不存在则创建（使用默认数据库连接）
func EnsurePerson(name string) (uint, error) {
	return EnsurePersonTx(db.DB(), name)
}

// EnsurePersonTx 在事务中确保人物存在，不存在则创建
func EnsurePersonTx(tx *gorm.DB, name string) (uint, error) {
	if tx == nil {
		tx = db.DB()
	}
	if name == "" {
		return 0, errors.New("empty person name")
	}
	
	var row struct {
		ID uint
	}
	err := tx.Table("people").Where("name = ?", name).Take(&row).Error
	if err == nil && row.ID != 0 {
		return row.ID, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, fmt.Errorf("查询人物失败: %w", err)
	}
	
	// 创建新人物
	person := &models.Person{Name: name}
	if err := tx.Create(person).Error; err != nil {
		return 0, fmt.Errorf("创建人物失败: %w", err)
	}
	
	return person.ID, nil
}

// EnsureEdge 确保边存在，不存在则创建（使用默认数据库连接）
func EnsureEdge(fromType string, fromID uint, toType string, toID uint, label string, weight float64) error {
	return EnsureEdgeTx(db.DB(), fromType, fromID, toType, toID, label, weight)
}

// EnsureEdgeTx 在事务中确保边存在，不存在则创建
func EnsureEdgeTx(tx *gorm.DB, fromType string, fromID uint, toType string, toID uint, label string, weight float64) error {
	if tx == nil {
		tx = db.DB()
	}
	if fromType == "" || toType == "" || label == "" || fromID == 0 || toID == 0 {
		return errors.New("invalid edge parameters")
	}
	e := &models.Edge{
		FromType: fromType, FromID: fromID,
		ToType: toType, ToID: toID,
		Label: label, Weight: weight,
	}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(e).Error; err != nil {
		return fmt.Errorf("创建边失败: %w", err)
	}
	return nil
}

// —— 自动建图 —— //

func AutoEdgesForNote(noteID uint, title string, raw string) {
	if noteID == 0 {
		return
	}
	people := extractPeopleFromText(title + "\n" + raw)
	if len(people) == 0 {
		return
	}
	ids := make([]uint, 0, len(people))
	for _, name := range people {
		pid, err := EnsurePerson(name)
		if err != nil || pid == 0 {
			continue
		}
		_ = EnsureEdge(NodeNote, noteID, NodePerson, pid, LabelMentions, 1)
		ids = append(ids, pid)
	}
	// 同文共现，建立人物双向共现边
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			_ = EnsureEdge(NodePerson, ids[i], NodePerson, ids[j], LabelCoMention, 1)
			_ = EnsureEdge(NodePerson, ids[j], NodePerson, ids[i], LabelCoMention, 1)
		}
	}
}

// AutoEdgesForReminder 自动为提醒建立知识图谱关联（使用默认数据库连接）
func AutoEdgesForReminder(reminderID uint, noteID *uint, text string) {
	if reminderID == 0 {
		return
	}
	AutoEdgesForReminderTx(db.DB(), reminderID, noteID, text)
}

// AutoEdgesForReminderTx 在事务中自动为提醒建立知识图谱关联
// 支持事务，确保数据一致性
func AutoEdgesForReminderTx(tx *gorm.DB, reminderID uint, noteID *uint, text string) error {
	if reminderID == 0 {
		return nil
	}
	if tx == nil {
		tx = db.DB()
	}
	
	// 使用更完善的人物提取方法
	// 只使用 util.ExtractPeopleAll，因为它已经足够准确且有完善的过滤逻辑
	// 不再使用 extractPeopleFromText 作为回退，因为它会匹配太多非人名（如"给小李打"、"帮我记一"等）
	peopleSet := map[string]struct{}{}
	
	// 使用 util 包中更完善的提取方法
	utilPeople := util.ExtractPeopleAll(text)
	for _, name := range utilPeople {
		name = strings.TrimSpace(name)
		if name != "" && !isStopWordInGraph(name) {
			peopleSet[name] = struct{}{}
		}
	}
	
	// 创建人物并建立关联（在事务中）
	for name := range peopleSet {
		pid, err := EnsurePersonTx(tx, name)
		if err != nil || pid == 0 {
			logger.LogWarn("auto_edges_ensure_person_failed", map[string]interface{}{
				"reminder_id": reminderID,
				"person_name": name,
				"error":       err,
			})
			continue
		}
		if err := EnsureEdgeTx(tx, NodeReminder, reminderID, NodePerson, pid, LabelMentions, 1); err != nil {
			logger.LogWarn("auto_edges_create_edge_failed", map[string]interface{}{
				"reminder_id": reminderID,
				"person_id":   pid,
				"error":       err,
			})
			// 继续处理其他人物，不中断
		}
	}
	
	// 建立提醒与笔记的关联
	if noteID != nil && *noteID != 0 {
		if err := EnsureEdgeTx(tx, NodeReminder, reminderID, NodeNote, *noteID, LabelDerivedFrom, 1); err != nil {
			logger.LogWarn("auto_edges_create_note_edge_failed", map[string]interface{}{
				"reminder_id": reminderID,
				"note_id":     *noteID,
				"error":       err,
			})
		}
	}
	
	return nil
}

// —— 读图 —— //

type GraphNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Type  string `json:"type"`
	RawID uint   `json:"raw_id"`
}

type GraphEdge struct {
	From  string  `json:"from"`
	To    string  `json:"to"`
	Label string  `json:"label"`
	W     float64 `json:"w"`
}

// EgoNetwork：返回以某个节点为中心的ego网络
func EgoNetwork(seedType string, seedID uint, depth int, limit int) (nodes []GraphNode, edges []GraphEdge, err error) {
	if depth <= 0 {
		depth = 1
	}
	if limit <= 0 || limit > 2000 {
		limit = 1000
	}

	key := func(t string, id uint) string { return fmt.Sprintf("%s:%d", t, id) }
	seenN := map[string]struct{}{}
	seenE := map[string]struct{}{}

	front := []struct {
		T  string
		ID uint
	}{{seedType, seedID}}
	next := make([]struct {
		T  string
		ID uint
	}, 0)

	addNode := func(t string, id uint) {
		k := key(t, id)
		if _, ok := seenN[k]; ok {
			return
		}
		seenN[k] = struct{}{}
		nodes = append(nodes, GraphNode{ID: k, Type: t, RawID: id})
	}
	addEdge := func(ft string, fid uint, tt string, tid uint, label string, w float64) {
		k := fmt.Sprintf("%s:%d->%s:%d|%s", ft, fid, tt, tid, label)
		if _, ok := seenE[k]; ok {
			return
		}
		seenE[k] = struct{}{}
		edges = append(edges, GraphEdge{From: key(ft, fid), To: key(tt, tid), Label: label, W: w})
	}

	addNode(seedType, seedID)

	for d := 0; d < depth; d++ {
		// 防御：当上一层没有任何前沿节点时，提前结束
		if len(front) == 0 {
			break
		}
		next = next[:0]

		// 优化：批量查询所有前沿节点的边，而不是只查询第一个
		// 构建查询条件：所有前沿节点的边
		if len(front) == 1 {
			// 单个节点的情况，保持原有逻辑
			var es []models.Edge
			if err = db.DB().
				Where("(from_type = ? AND from_id = ?) OR (to_type = ? AND to_id = ?)",
					front[0].T, front[0].ID, front[0].T, front[0].ID).
				Limit(limit).Find(&es).Error; err != nil {
				return
			}
			for _, e := range es {
				addNode(e.FromType, e.FromID)
				addNode(e.ToType, e.ToID)
				addEdge(e.FromType, e.FromID, e.ToType, e.ToID, e.Label, e.Weight)
				// 扩边界
				if e.FromType == front[0].T && e.FromID == front[0].ID {
					next = append(next, struct {
						T  string
						ID uint
					}{e.ToType, e.ToID})
				} else {
					next = append(next, struct {
						T  string
						ID uint
					}{e.FromType, e.FromID})
				}
			}
		} else {
			// 多个节点：批量查询
			// 构建 OR 条件列表
			var conditions []string
			var args []interface{}
			for _, f := range front {
				conditions = append(conditions, "(from_type = ? AND from_id = ?) OR (to_type = ? AND to_id = ?)")
				args = append(args, f.T, f.ID, f.T, f.ID)
			}
			query := "(" + strings.Join(conditions, " OR ") + ")"
			
			var es []models.Edge
			if err = db.DB().Where(query, args...).Limit(limit).Find(&es).Error; err != nil {
				return
			}

			// 构建前沿节点映射，用于快速查找
			frontMap := make(map[string]struct{})
			for _, f := range front {
				frontMap[fmt.Sprintf("%s:%d", f.T, f.ID)] = struct{}{}
			}

			for _, e := range es {
				addNode(e.FromType, e.FromID)
				addNode(e.ToType, e.ToID)
				addEdge(e.FromType, e.FromID, e.ToType, e.ToID, e.Label, e.Weight)
				
				// 扩边界：检查边的两端是否在前沿节点中
				fromKey := fmt.Sprintf("%s:%d", e.FromType, e.FromID)
				toKey := fmt.Sprintf("%s:%d", e.ToType, e.ToID)
				
				if _, ok := frontMap[fromKey]; ok {
					// from 是前沿节点，添加 to 到下一层
					next = append(next, struct {
						T  string
						ID uint
					}{e.ToType, e.ToID})
				}
				if _, ok := frontMap[toKey]; ok {
					// to 是前沿节点，添加 from 到下一层
					next = append(next, struct {
						T  string
						ID uint
					}{e.FromType, e.FromID})
				}
			}
		}

		// 去重 next（避免重复的前沿节点）
		nextMap := make(map[string]struct{})
		uniqueNext := make([]struct {
			T  string
			ID uint
		}, 0, len(next))
		for _, n := range next {
			key := fmt.Sprintf("%s:%d", n.T, n.ID)
			if _, exists := nextMap[key]; !exists {
				nextMap[key] = struct{}{}
				uniqueNext = append(uniqueNext, n)
			}
		}

		front = uniqueNext
	}

	fillLabels(nodes)
	return
}

func fillLabels(nodes []GraphNode) {
	var pIDs, nIDs, rIDs []uint
	for _, n := range nodes {
		switch n.Type {
		case NodePerson:
			pIDs = append(pIDs, n.RawID)
		case NodeNote:
			nIDs = append(nIDs, n.RawID)
		case NodeReminder:
			rIDs = append(rIDs, n.RawID)
		}
	}
	if len(pIDs) > 0 {
		var rows []struct {
			ID   uint
			Name string
		}
		_ = db.DB().Table("people").Where("id IN ?", pIDs).Scan(&rows).Error
		mp := map[uint]string{}
		for _, r := range rows {
			mp[r.ID] = r.Name
		}
		for i := range nodes {
			if nodes[i].Type == NodePerson {
				nodes[i].Label = mp[nodes[i].RawID]
			}
		}
	}
	if len(nIDs) > 0 {
		var rows []struct {
			ID    uint
			Title string
		}
		_ = db.DB().Table("notes").Where("id IN ?", nIDs).Scan(&rows).Error
		mp := map[uint]string{}
		for _, r := range rows {
			mp[r.ID] = r.Title
		}
		for i := range nodes {
			if nodes[i].Type == NodeNote {
				nodes[i].Label = mp[nodes[i].RawID]
			}
		}
	}
	if len(rIDs) > 0 {
		var rows []struct {
			ID   uint
			Text string
		}
		_ = db.DB().Table("reminders").Where("id IN ?", rIDs).Scan(&rows).Error
		mp := map[uint]string{}
		for _, r := range rows {
			mp[r.ID] = r.Text
		}
		for i := range nodes {
			if nodes[i].Type == NodeReminder {
				nodes[i].Label = mp[nodes[i].RawID]
			}
		}
	}
}
