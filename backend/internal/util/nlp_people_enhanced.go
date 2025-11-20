package util

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
)

// ExtractPeopleEnhanced 增强版人物提取，使用混合方法：
// 1. 优先使用 LLM（如果可用）
// 2. 回退到正则表达式 + 词典验证
// 3. 使用已有的人物数据库进行验证和补充
func ExtractPeopleEnhanced(ctx context.Context, cfg *config.Config, text string) []string {
	if text == "" {
		return nil
	}

	// 方法1: 如果 LLM 可用，优先使用 LLM 提取
	if cfg.LLMEnabled && cfg.LLMBaseURL != "" && cfg.LLMAPIKey != "" {
		if people := extractPeopleWithLLM(ctx, cfg, text); len(people) > 0 {
			// 验证和规范化提取的人物
			return validateAndNormalizePeople(people)
		}
	}

	// 方法2: 回退到正则表达式提取
	people := ExtractPeopleAll(text)
	if len(people) > 0 {
		return validateAndNormalizePeople(people)
	}

	return nil
}

// extractPeopleWithLLM 使用 LLM 提取人物
func extractPeopleWithLLM(ctx context.Context, cfg *config.Config, text string) []string {
	// 构建 LLM 请求
	reqBody := map[string]any{
		"model": cfg.LLMModel,
		"messages": []map[string]string{
			{
				"role": "system",
				"content": `你是一个专业的中文实体提取助手。从用户输入中提取所有人物姓名（人名）。
要求：
1. 只提取真实的人名（2-4个汉字，或英文名）
2. 不要提取：动作词（如"电话"、"邮件"）、时间词（如"明天"、"下午"）、泛称（如"客户"、"同事"）
3. 对于"给小李打电话"这样的句子，只提取"小李"，不要提取"电话"
4. 对于"和张三、李四开会"，提取"张三"和"李四"
5. 返回 JSON 格式：{"people": ["人名1", "人名2", ...]}
6. 如果没有人物，返回 {"people": []}`,
			},
			{
				"role":    "user",
				"content": text,
			},
		},
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0.1, // 低温度，更准确
		"max_tokens":      200,
	}

	// 发送请求（简化版，实际应该复用已有的 HTTP 客户端）
	// 这里使用已有的 SummarizeText 逻辑作为参考
	// 为了简化，我们直接调用一个辅助函数
	return extractPeopleWithLLMRequest(ctx, cfg, reqBody)
}

// extractPeopleWithLLMRequest 执行 LLM 请求并解析结果
func extractPeopleWithLLMRequest(ctx context.Context, cfg *config.Config, reqBody map[string]any) []string {
	bs, _ := json.Marshal(reqBody)

	// 发送 HTTP 请求
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(cfg.LLMBaseURL, "/")+"/v1/chat/completions",
		bytes.NewReader(bs))
	if err != nil {
		return nil
	}

	httpReq.Header.Set("Authorization", "Bearer "+cfg.LLMAPIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	httpCli := &http.Client{Timeout: 5 * time.Second}
	resp, err := httpCli.Do(httpReq)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	// 解析响应
	var raw struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil
	}
	if len(raw.Choices) == 0 {
		return nil
	}

	// 解析 JSON 内容
	var result struct {
		People []string `json:"people"`
	}
	content := strings.TrimSpace(raw.Choices[0].Message.Content)
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil
	}

	return result.People
}

// validateAndNormalizePeople 验证和规范化提取的人物
func validateAndNormalizePeople(people []string) []string {
	if len(people) == 0 {
		return nil
	}

	validated := make([]string, 0, len(people))
	seen := make(map[string]struct{})

	for _, name := range people {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}

		// 规范化：移除常见的后缀和前缀
		name = normalizePersonName(name)

		// 验证：检查是否是有效的人名
		if !isValidPersonName(name) {
			continue
		}

		// 去重
		key := strings.ToLower(name)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}

		// 检查数据库中是否已存在（可选，用于验证）
		if isPersonInDatabase(name) {
			validated = append(validated, name)
			continue
		}

		// 即使不在数据库中，也接受（可能是新人物）
		validated = append(validated, name)
	}

	return validated
}

// normalizePersonName 规范化人名
func normalizePersonName(name string) string {
	// 移除常见的前缀
	prefixes := []string{"和", "与", "找", "约", "见", "拜访", "对接", "联系", "会见", "面谈", "同", "给", "向"}
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, prefix) {
			name = strings.TrimPrefix(name, prefix)
		}
	}

	// 移除常见的后缀
	suffixes := []string{"的", "电话", "手机", "微信", "邮箱", "邮件", "短信", "消息", "通知"}
	for _, suffix := range suffixes {
		if strings.HasSuffix(name, suffix) {
			name = strings.TrimSuffix(name, suffix)
		}
	}

	// 移除动作词
	actionWords := []string{"打", "发", "送", "回", "写", "看", "说", "做", "去", "来", "开", "关", "电", "微", "邮", "手", "面", "会", "话", "信", "知", "见", "开会", "见面", "发邮件", "打电话"}
	for _, action := range actionWords {
		if strings.HasSuffix(name, action) {
			name = strings.TrimSuffix(name, action)
		}
	}

	return strings.TrimSpace(name)
}

// isValidPersonName 验证是否是有效的人名
func isValidPersonName(name string) bool {
	if name == "" {
		return false
	}

	runes := []rune(name)
	length := len(runes)

	// 长度检查：中文名通常 2-4 个字符，英文名可以更长
	if length < 2 || length > 20 {
		return false
	}

	// 停用词检查
	stopWords := map[string]struct{}{
		"电话": {}, "手机": {}, "微信": {}, "邮箱": {}, "邮件": {}, "短信": {}, "消息": {}, "通知": {},
		"开会": {}, "会议": {}, "约会": {}, "行程": {}, "安排": {}, "提醒": {},
		"今天": {}, "明天": {}, "后天": {}, "昨天": {}, "上周": {}, "下周": {}, "本周": {}, "本月": {}, "下月": {},
		"上午": {}, "下午": {}, "晚上": {}, "中午": {}, "早上": {},
		"我们": {}, "大家": {}, "同事": {}, "客户": {}, "老板": {}, "朋友": {},
		"打": {}, "发": {}, "送": {}, "回": {}, "写": {}, "看": {}, "说": {}, "做": {}, "去": {}, "来": {}, "开": {}, "关": {},
	}
	if _, isStop := stopWords[name]; isStop {
		return false
	}

	// 检查是否包含停用词
	for stop := range stopWords {
		if strings.Contains(name, stop) && length <= 4 {
			return false
		}
	}

	// 如果长度超过 3 个字符，很可能是错误的
	if length > 3 {
		// 检查是否是复合词（如"小李打"）
		// 如果是，尝试截取前 2-3 个字符
		return false // 暂时拒绝，让调用者处理
	}

	return true
}

// isPersonInDatabase 检查数据库中是否已存在该人物（用于验证）
func isPersonInDatabase(name string) bool {
	// 这里可以查询数据库，但为了性能，可以缓存或跳过
	// 实际实现时，可以考虑使用缓存
	var person models.Person
	err := db.DB().Where("name = ?", name).First(&person).Error
	return err == nil
}

// ExtractPeopleHybrid 混合方法：结合 LLM 和正则表达式
// 这是推荐的默认方法
func ExtractPeopleHybrid(ctx context.Context, cfg *config.Config, text string) []string {
	if text == "" {
		return nil
	}

	// 1. 尝试使用 LLM（如果可用且文本较长/复杂）
	useLLM := cfg.LLMEnabled && cfg.LLMBaseURL != "" && cfg.LLMAPIKey != "" && len([]rune(text)) > 10

	if useLLM {
		// 使用带超时的上下文
		llmCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		if people := extractPeopleWithLLM(llmCtx, cfg, text); len(people) > 0 {
			validated := validateAndNormalizePeople(people)
			if len(validated) > 0 {
				return validated
			}
		}
	}

	// 2. 回退到正则表达式（快速、可靠）
	people := ExtractPeopleAll(text)
	return validateAndNormalizePeople(people)
}
