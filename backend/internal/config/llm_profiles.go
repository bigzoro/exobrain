package config

import (
	"os"
	"strings"
)

type LLMProfile struct {
	Name    string
	APIKey  string
	BaseURL string
	Model   string
}

// ResolveLLMProfile 从 provider + 可选模型覆盖，解析 API Key / BaseURL / Model。
//
// 支持：
//   - "" / "openai"   → LLM_API_KEY / LLM_BASE_URL / LLM_MODEL
//   - "deepseek"      → DEEPSEEK_API_KEY / DEEPSEEK_BASE_URL(默认 https://api.deepseek.com/v1) / DEEPSEEK_MODEL
//   - "openrouter"    → OPENROUTER_API_KEY / OPENROUTER_BASE_URL(默认 https://openrouter.ai/api/v1) / OPENROUTER_MODEL
//   - "qwen"/"dashscope"/"tongyi"
//     → QWEN_API_KEY(或 DASHSCOPE_API_KEY)
//     QWEN_BASE_URL(或 DASHSCOPE_BASE_URL，默认 https://dashscope.aliyuncs.com/compatible-mode/v1)
//     QWEN_MODEL(默认 qwen-plus)
//   - 其他值          → 回落全局 LLM_*
func ResolveLLMProfile(cfg *Config, provider string, modelOverride string) LLMProfile {
	p := strings.ToLower(strings.TrimSpace(provider))
	m := strings.TrimSpace(modelOverride)

	var apiKey, baseURL, model string
	switch p {
	case "", "openai":
		apiKey = firstNonEmpty(os.Getenv("LLM_API_KEY"), cfg.LLMAPIKey)
		baseURL = firstNonEmpty(os.Getenv("LLM_BASE_URL"), cfg.LLMBaseURL)
		model = firstNonEmptyNonBlank(m, os.Getenv("LLM_MODEL"), cfg.LLMModel)

	case "deepseek":
		apiKey = firstNonEmpty(os.Getenv("DEEPSEEK_API_KEY"), cfg.LLMAPIKey)
		baseURL = firstNonEmpty(os.Getenv("DEEPSEEK_BASE_URL"), "https://api.deepseek.com/v1")
		model = firstNonEmptyNonBlank(m, os.Getenv("DEEPSEEK_MODEL"), "deepseek-chat")

	case "openrouter":
		apiKey = firstNonEmpty(os.Getenv("OPENROUTER_API_KEY"))
		baseURL = firstNonEmpty(os.Getenv("OPENROUTER_BASE_URL"), "https://openrouter.ai/api/v1")
		model = firstNonEmptyNonBlank(m, os.Getenv("OPENROUTER_MODEL"), "openai/gpt-4o-mini")

	case "qwen", "dashscope", "tongyi":
		// 支持两套变量名，便于迁移
		apiKey = firstNonEmpty(os.Getenv("QWEN_API_KEY"), os.Getenv("DASHSCOPE_API_KEY"), cfg.LLMAPIKey)
		// 国内北京区；若你走国际版可设 QWEN_BASE_URL=https://dashscope-intl.aliyuncs.com/compatible-mode/v1
		baseURL = firstNonEmpty(
			os.Getenv("QWEN_BASE_URL"),
			os.Getenv("DASHSCOPE_BASE_URL"),
			"https://dashscope.aliyuncs.com/compatible-mode/v1",
		)
		model = firstNonEmptyNonBlank(m, os.Getenv("QWEN_MODEL"), "qwen-turbo")

	default:
		apiKey = firstNonEmpty(os.Getenv("LLM_API_KEY"), cfg.LLMAPIKey)
		baseURL = firstNonEmpty(os.Getenv("LLM_BASE_URL"), cfg.LLMBaseURL)
		model = firstNonEmptyNonBlank(m, os.Getenv("LLM_MODEL"), cfg.LLMModel)
	}

	return LLMProfile{
		Name:    p,
		APIKey:  strings.TrimSpace(apiKey),
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Model:   strings.TrimSpace(model),
	}
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}
func firstNonEmptyNonBlank(values ...string) string { return firstNonEmpty(values...) }
