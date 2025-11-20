package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"exobrain/backend/internal/config"
)

type SummarizeOutput struct {
	Title    string              `json:"title"`
	Summary  string              `json:"summary"`
	Keywords []string            `json:"keywords"`
	Entities map[string][]string `json:"entities"` // people/dates/topics…
}

func SummarizeText(ctx context.Context, cfg *config.Config, text string) (*SummarizeOutput, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, errors.New("empty text")
	}

	// 若未启用 LLM，则提供保底策略（取前几句 + 粗糙关键词）
	if !cfg.LLMEnabled || cfg.LLMBaseURL == "" || cfg.LLMAPIKey == "" {
		out := &SummarizeOutput{
			Title:    cut(runes(text), 28),
			Summary:  cut(runes(text), 320),
			Keywords: topWords(text, 8),
			Entities: map[string][]string{"topics": topWords(text, 6)},
		}
		return out, nil
	}

	// 走 OpenAI 兼容接口（你项目已在 config 里支持）
	reqBody := map[string]any{
		"model": cfg.LLMModel,
		"messages": []map[string]string{
			{"role": "system", "content": "请把用户内容提炼成 JSON：{title,summary,keywords,entities:{people,dates,topics}}，不要多余文本。"},
			{"role": "user", "content": text},
		},
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0.2,
	}
	bs, _ := json.Marshal(reqBody)

	httpReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(cfg.LLMBaseURL, "/")+"/v1/chat/completions", bytes.NewReader(bs))
	httpReq.Header.Set("Authorization", "Bearer "+cfg.LLMAPIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	httpCli := &http.Client{Timeout: 60 * time.Second}
	resp, err := httpCli.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var raw struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	if len(raw.Choices) == 0 {
		return nil, errors.New("empty choices")
	}
	var out SummarizeOutput
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw.Choices[0].Message.Content)), &out); err != nil {
		// 当模型未严格 JSON 时，兜底
		out = SummarizeOutput{
			Title:    cut(runes(text), 28),
			Summary:  cut(runes(text), 320),
			Keywords: topWords(text, 8),
			Entities: map[string][]string{"topics": topWords(text, 6)},
		}
	}
	return &out, nil
}

// 下面是轻量小工具（保底/关键词）
func runes(s string) []rune { return []rune(s) }
func cut(rs []rune, n int) string {
	if len(rs) <= n {
		return string(rs)
	}
	return string(rs[:n]) + "…"
}
func topWords(text string, n int) []string {
	text = strings.ToLower(text)
	seps := " ,.;:!?，。；：！？\n\t()[]{}\"“”‘’"
	for _, ch := range seps {
		text = strings.ReplaceAll(text, string(ch), " ")
	}
	ws := strings.Fields(text)
	freq := map[string]int{}
	stop := map[string]struct{}{"the": {}, "and": {}, "你": {}, "我": {}, "的": {}, "在": {}, "是": {}, "了": {}, "有": {}}
	for _, w := range ws {
		if len(w) <= 1 {
			continue
		}
		if _, ok := stop[w]; ok {
			continue
		}
		freq[w]++
	}
	type kv struct {
		k string
		v int
	}
	arr := make([]kv, 0, len(freq))
	for k, v := range freq {
		arr = append(arr, kv{k, v})
	}
	// 简单排序
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[j].v > arr[i].v {
				arr[i], arr[j] = arr[j], arr[i]
			}
		}
	}
	out := []string{}
	for i := 0; i < len(arr) && i < n; i++ {
		out = append(out, arr[i].k)
	}
	return out
}
