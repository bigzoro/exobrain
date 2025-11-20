package util

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

/*
  人名抽取策略（优先级从高到低）：
  1)  名字 + 的 + 关键词： ([人名])的(生日|电话|微信|邮箱|会议|行程|安排|住址...)
      例：王小红的生日是哪天？  张三的电话   “李四”的邮箱
  2)  名字 + 关键词： ([人名])(生日|电话|微信|邮箱|会议...)
      例：王小红生日   张三电话
  3)  动词 + 名字： (和|与|找|约|见|拜访|对接|联系|会见|面谈|同|给|向)([人名])
      例：明天和王小红开会   给李四发邮件
  4)  回退：在全句中就近抓取 2~4 个连续汉字作为候选（过滤时间/代词等停用词）
*/

var (
	// 停用词，避免把时间词或泛称当作人名
	nameStop = map[string]struct{}{
		"今天": {}, "明天": {}, "后天": {}, "昨天": {}, "上周": {}, "下周": {}, "本周": {}, "本月": {}, "下月": {},
		"上午": {}, "下午": {}, "晚上": {}, "中午": {}, "早上": {}, "周一": {}, "周二": {}, "周三": {}, "周四": {}, "周五": {}, "周六": {}, "周日": {},
		"我们": {}, "大家": {}, "同事": {}, "客户": {}, "老板": {}, "朋友": {},
		"电话": {}, "手机": {}, "微信": {}, "邮箱": {}, "邮件": {}, "短信": {}, "消息": {}, "通知": {},
		"开会": {}, "会议": {}, "约会": {}, "行程": {}, "安排": {}, "提醒": {},
	}

	// 1) 名字的关键词
	reNameDe = regexp.MustCompile(`([\p{Han}A-Za-z·]{2,8})的(?:生日|电话|手机|微信|邮箱|mail|email|会议|约会|行程|安排|住址|地址)`)
	// 2) 名字关键词（无"的"）- 限制名字长度为2-4，避免匹配到"电话"等词
	// 注意：Go 的 regexp 不支持负向前瞻/后顾，所以用边界字符来限制
	// 匹配模式：名字(2-4字) + 关键词 + 边界
	reNameKeyword = regexp.MustCompile(`([\p{Han}A-Za-z·]{2,4})(?:生日|电话|手机|微信|邮箱|会议|约会|行程|安排)(?:\s|$|[，。！？、,\.!?])`)
	// 3) 动词后的人名（限制为2-4个字符，避免匹配到动作词）
	// 匹配模式：动词 + 人名(2-4字) + (空格/标点/动作词/结束)
	// 注意：使用非贪婪匹配，确保只匹配人名部分，不包含后面的动作词
	// Go 的 regexp 不支持非贪婪，所以需要明确指定边界
	// 修改：先匹配动词，然后匹配人名（2-4字），最后匹配边界（动作词或标点）
	// 修改：在边界检查中排除逗号、顿号，确保匹配到完整的人名
	// 修改：在边界检查中包含更多动作词和分隔符，确保匹配到完整的人名
	// 边界包括：空格、结束、标点、逗号顿号、以及各种动作词（包括复合动作词如"开会"、"见面"）
	// 注意：逗号、顿号作为边界，这样可以在多个人物时分别匹配
	reNameAfterVerb = regexp.MustCompile(`(?:和|与|找|约|见|拜访|对接|联系|会见|面谈|同|给|向)([\p{Han}A-Za-z·]{2,4})(?:\s|$|[。！？,\.!?]|、|，|打|发|送|回|写|看|说|做|去|来|开|关|电|微|邮|手|面|会|话|信|知|见|开会|见面|发邮件|打电话)`)
	// 4) 逗号、顿号后的人名（用于匹配多个人物，如"张三、李四"）
	// 注意：边界检查中，复合动作词（如"见面"、"开会"）需要放在最前面，确保优先匹配
	// 使用非捕获组，确保匹配到完整的人名
	// 注意：将复合动作词放在最前面，避免被单个字符（如"面"、"会"）截断
	// 简化边界检查，只保留必要的边界字符，避免过度匹配
	reNameAfterComma = regexp.MustCompile(`[、，,]([\p{Han}A-Za-z·]{2,4})(?:见面|开会|发邮件|打电话|\s|$|[。！？,\.!?]|、|，)`)

	// 回退：任意 2~4 连续汉字/带间隔点（蒙古/藏文姓名常见“·”）
	reHanCandidate = regexp.MustCompile(`([\p{Han}·]{2,4})`)
	// 兼容英文名、缩写
	reEngCandidate = regexp.MustCompile(`([A-Za-z][A-Za-z\s\.\-]{1,30})`)

	// 为兼容旧代码中可能引用到的 rePerson，这里保留一个等价匹配（首个候选）
	//rePerson = regexp.MustCompile(`^\s*([\p{Han}·]{2,4}|[A-Za-z][A-Za-z\s\.\-]{1,30})`)
)

// 统一清理标点
func normalizeQ(s string) string {
	r := strings.NewReplacer(
		"“", "", "”", "", "‘", "", "’", "",
		"：", ":", "？", "?", "，", ",", "。", ".", "！", "!",
		"（", "(", "）", ")",
	)
	return strings.TrimSpace(r.Replace(s))
}

func looksLikeName(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if _, bad := nameStop[s]; bad {
		return false
	}
	n := utf8.RuneCountInString(s)
	return n >= 2 && n <= 8
}

// ExtractLikelyPerson 尽量从一句中文问题中抽取“最可能的人名”
func ExtractLikelyPerson(q string) string {
	s := normalizeQ(q)

	// 1) “名字 的 关键词”
	if m := reNameDe.FindStringSubmatch(s); len(m) > 1 && looksLikeName(m[1]) {
		return m[1]
	}
	// 2) “名字 关键词”
	if m := reNameKeyword.FindStringSubmatch(s); len(m) > 1 && looksLikeName(m[1]) {
		return m[1]
	}
	// 3) “动词 名字”
	if m := reNameAfterVerb.FindStringSubmatch(s); len(m) > 1 && looksLikeName(m[1]) {
		return m[1]
	}

	// 4) 回退：若句中包含“生日/会议”等关键词，取其左侧最近的姓名候选
	keyIdx := strings.Index(s, "生日")
	if keyIdx < 0 {
		for _, kw := range []string{"会议", "约会", "行程", "安排"} {
			if i := strings.Index(s, kw); i >= 0 {
				keyIdx = i
				break
			}
		}
	}
	if keyIdx >= 0 {
		left := s[:keyIdx]
		if cans := reHanCandidate.FindAllString(left, -1); len(cans) > 0 {
			c := cans[len(cans)-1]
			if looksLikeName(c) {
				return c
			}
		}
		if cans := reEngCandidate.FindAllString(left, -1); len(cans) > 0 {
			c := strings.TrimSpace(cans[len(cans)-1])
			if looksLikeName(c) {
				return c
			}
		}
	}

	// 5) 全局回退：抓取首个汉字姓名候选
	if m := reHanCandidate.FindStringSubmatch(s); len(m) > 1 && looksLikeName(m[1]) {
		return m[1]
	}
	// 6) 再试英文名候选
	if m := reEngCandidate.FindStringSubmatch(s); len(m) > 1 && looksLikeName(strings.TrimSpace(m[1])) {
		return strings.TrimSpace(m[1])
	}
	return ""
}
