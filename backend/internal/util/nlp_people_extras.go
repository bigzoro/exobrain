package util

import (
	"exobrain/backend/internal/cache"
	"regexp"
	"strings"
)

func uniq(ss []string) []string {
	m := map[string]struct{}{}
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		// 去重时，如果已经有更短的同名前缀，则跳过较长的
		// 例如：如果已有 "小李"，则跳过 "小李打"
		skip := false
		for existing := range m {
			if strings.HasPrefix(s, existing) && len([]rune(s)) > len([]rune(existing)) {
				skip = true
				break
			}
			if strings.HasPrefix(existing, s) && len([]rune(existing)) > len([]rune(s)) {
				// 如果已有更长的，移除它，保留短的
				delete(m, existing)
				for i := range out {
					if out[i] == existing {
						out = append(out[:i], out[i+1:]...)
						break
					}
				}
			}
		}
		if skip {
			continue
		}
		if _, ok := m[s]; ok {
			continue
		}
		m[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// ExtractPeopleAll 从一段文本中尽量多地抽人名（2~8 字/含·/英文名）
// 使用缓存提升性能，避免重复计算
func ExtractPeopleAll(q string) []string {
	if q == "" {
		return nil
	}
	
	// 尝试从缓存获取
	if cached, found := cache.GetCachedPeople(q); found {
		return cached
	}
	
	s := normalizeQ(q)
	var cans []string

	// 高优先：名字的关键词 / 名字关键词 / 动词后名字 / 逗号后名字
	for _, re := range []*regexp.Regexp{reNameDe, reNameKeyword, reNameAfterVerb, reNameAfterComma} {
		ms := re.FindAllStringSubmatch(s, -1)
		for _, m := range ms {
			if len(m) > 1 {
				name := strings.TrimSpace(m[1])
				// 清理名字：移除逗号、顿号等分隔符
				name = strings.Trim(name, "，、,，")
				
				// 对于 reNameAfterVerb，可能需要进一步处理，因为可能匹配到"小李打"而不是"小李"
				// 如果匹配到的名字包含动作词，尝试提取前面的人名部分
				if re == reNameAfterVerb {
					// 移除开头的动词（如果正则匹配时包含了）
					verbs := []string{"和", "与", "找", "约", "见", "拜访", "对接", "联系", "会见", "面谈", "同", "给", "向"}
					for _, verb := range verbs {
						if strings.HasPrefix(name, verb) {
							name = strings.TrimPrefix(name, verb)
							break
						}
					}
					
					runes := []rune(name)
					// 常见的中文人名通常是2-3个字符，如果匹配到的名字超过3个字符，可能是匹配到了动作词
					// 动作词列表（包括复合动作词，按长度从长到短排序，优先匹配长的）
					actionWords := []string{"打电话", "发邮件", "发短信", "发消息", "发通知", "开会", "见面", "打", "发", "送", "回", "写", "看", "说", "做", "去", "来", "开", "关", "电", "微", "邮", "手", "面", "会", "话", "信", "知", "见"}
					
					// 先检查是否以动作词结尾（优先检查长的复合词）
					matchedAction := ""
					for _, action := range actionWords {
						if strings.HasSuffix(name, action) {
							matchedAction = action
							break
						}
					}
					if matchedAction != "" {
						// 移除动作词
						name = strings.TrimSuffix(name, matchedAction)
						runes = []rune(name)
					}
					
					// 如果名字长度超过3个字符（包括正好4个字符），尝试截取前2-3个字符
					if len(runes) >= 4 {
						// 先尝试2个字符
						candidate := string(runes[:2])
						// 检查是否以动作词结尾
						hasAction := false
						for _, action := range actionWords {
							if strings.HasSuffix(candidate, action) {
								hasAction = true
								break
							}
						}
						if !hasAction {
							name = candidate
						} else if len(runes) >= 3 {
							// 如果2个字符以动作词结尾，尝试3个字符
							candidate = string(runes[:3])
							hasAction = false
							for _, action := range actionWords {
								if strings.HasSuffix(candidate, action) {
									hasAction = true
									break
								}
							}
							if !hasAction {
								name = candidate
							}
						}
					} else if len(runes) == 3 {
						// 如果正好是3个字符，检查是否以动作词结尾
						for _, action := range actionWords {
							if strings.HasSuffix(name, action) {
								// 截取前面的部分
								name = string(runes[:len(runes)-len([]rune(action))])
								break
							}
						}
					}
				}
				
				// 再次清理：移除任何残留的标点符号和动词
				name = strings.Trim(name, "，、,，。.！!？?")
				verbs := []string{"和", "与", "找", "约", "见", "拜访", "对接", "联系", "会见", "面谈", "同", "给", "向"}
				for _, verb := range verbs {
					name = strings.TrimPrefix(name, verb)
				}
				
				// 最终检查：如果名字长度超过3个字符，很可能是错误的，只取前2个字符
				runes := []rune(name)
				if len(runes) > 3 {
					name = string(runes[:2])
				}
				
				// 严格过滤停用词和无效词
				if name != "" && looksLikeName(name) && !isStopWord(name) {
					cans = append(cans, name)
				}
			}
		}
	}
	// 退化：全局候选（只在没有高优先级匹配时才使用，避免提取太多非人名）
	// 如果已经有高优先级匹配，就不使用全局候选
	if len(cans) == 0 {
		for _, re := range []*regexp.Regexp{reHanCandidate, reEngCandidate} {
			ms := re.FindAllStringSubmatch(s, -1)
			for _, m := range ms {
				if len(m) > 1 {
					name := strings.TrimSpace(m[1])
					// 严格过滤停用词和无效词
					if name != "" && looksLikeName(name) && !isStopWord(name) {
						cans = append(cans, name)
					}
				}
			}
		}
	}
	result := uniq(cans)
	
	// 保存到缓存
	if len(result) > 0 {
		cache.SetCachedPeople(q, result)
	}
	
	return result
}

// isStopWord 检查是否是停用词（额外的检查，确保过滤掉所有停用词）
func isStopWord(s string) bool {
	stopWords := []string{
		"电话", "手机", "微信", "邮箱", "邮件", "短信", "消息", "通知",
		"开会", "会议", "约会", "行程", "安排", "提醒",
		"今天", "明天", "后天", "昨天", "上周", "下周", "本周", "本月", "下月",
		"上午", "下午", "晚上", "中午", "早上",
		"我们", "大家", "同事", "客户", "老板", "朋友",
		"打电话", "发邮件", "发短信", "发消息", "发通知",
		"打", "发", "送", "回", "写", "看", "说", "做", "去", "来", "开", "关",
	}
	s = strings.TrimSpace(s)
	for _, stop := range stopWords {
		if s == stop {
			return true
		}
	}
	// 额外检查：如果包含"电话"、"手机"等关键词，也过滤掉
	badKeywords := []string{"电话", "手机", "微信", "邮箱", "邮件", "短信", "消息", "通知"}
	for _, keyword := range badKeywords {
		if strings.Contains(s, keyword) {
			return true
		}
	}
	return false
}
