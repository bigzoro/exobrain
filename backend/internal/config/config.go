package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"exobrain/backend/internal/logger"
)

type Config struct {
	AppPort string
	AppEnv  string // 环境：development, production, etc.

	// CORS
	CORSOrigins []string

	// Upload / OCR
	UploadDir    string
	TesseractCmd string
	OCRLangs     string
	TessdataDir  string

	// Extract / Reminder
	MeetingKeywords     []string
	DefaultReminderHM   string
	AutoReminder        bool
	AutoReminderAnyDate bool

	DBHost   string
	DBPort   string
	DBUser   string
	DBPass   string
	DBName   string
	DBParams string

	// ---------- LLM （P3 新增） ----------
	LLMEnabled bool   // 是否启用 /api/chat/agent
	LLMBaseURL string // OpenAI 兼容端点（可空=官方）
	LLMAPIKey  string
	LLMModel   string // 默认 gpt-4o-mini / deepseek-chat / qwen-turbo 等

	// ---------- Embedding + Qdrant（语义检索） ----------
	EmbedEnabled     bool   // 是否启用语义检索与写入
	EmbedBaseURL     string // OpenAI 兼容端点，可留空用官方
	EmbedAPIKey      string
	EmbedModel       string // 如 text-embedding-3-small
	QdrantURL        string // 如 http://localhost:6333
	QdrantCollection string // 默认 notes

	// ---------- 地图服务（地理编码） ----------
	MapProvider   string // 地图服务商：baidu, amap（高德）, tencent（腾讯），默认 baidu
	BaiduMapAK    string // 百度地图 API Key
	AmapKey       string // 高德地图 API Key
	TencentMapKey string // 腾讯地图 API Key
}

func getenv(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func parseBoolEnv(key string, def bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		l := strings.ToLower(v)
		return l == "1" || l == "true" || l == "yes" || l == "on"
	}
	return def
}

// New 创建配置实例
func New() *Config {
	cfg := &Config{
		AppPort: getenv("APP_PORT", "7070"),
		AppEnv:  getenv("APP_ENV", "development"),

		CORSOrigins: func() []string {
			v := getenv("CORS_ORIGINS", "http://localhost:5174,http://127.0.0.1:5174")
			parts := strings.Split(v, ",")
			out := make([]string, 0, len(parts))
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					out = append(out, p)
				}
			}
			return out
		}(),

		UploadDir:    getenv("UPLOAD_DIR", "uploads"),
		TesseractCmd: getenv("TESSERACT_CMD", "tesseract"),
		OCRLangs:     getenv("OCR_LANGS", "chi_sim+eng"),
		TessdataDir:  getenv("TESSDATA_DIR", ""),

		MeetingKeywords:     strings.Split(getenv("MEETING_KEYWORDS", "会议,复盘,纪要,meeting"), ","),
		DefaultReminderHM:   getenv("DEFAULT_REMINDER_HM", "09:00"),
		AutoReminder:        parseBoolEnv("AUTO_REMINDER", true),
		AutoReminderAnyDate: parseBoolEnv("AUTO_REMINDER_ANY_DATE", false),

		// DB（新增）
		DBHost:   getenv("DB_HOST", "127.0.0.1"),
		DBPort:   getenv("DB_PORT", "3306"),
		DBUser:   getenv("DB_USER", "root"),
		DBPass:   getenv("DB_PASS", "root"),
		DBName:   getenv("DB_NAME", "exobrain"),
		DBParams: getenv("DB_PARAMS", "charset=utf8mb4&parseTime=True&loc=Local"),

		LLMEnabled: parseBoolEnv("LLM_ENABLED", true),
		LLMBaseURL: getenv("LLM_BASE_URL", ""),
		LLMAPIKey:  getenv("LLM_API_KEY", ""),
		LLMModel:   getenv("LLM_MODEL", "gpt-4o-mini"),

		EmbedEnabled:     parseBoolEnv("EMBED_ENABLED", true),
		EmbedBaseURL:     getenv("EMBED_BASE_URL", ""),
		EmbedAPIKey:      getenv("EMBED_API_KEY", ""),
		EmbedModel:       getenv("EMBED_MODEL", "text-embedding-3-small"),
		QdrantURL:        getenv("QDRANT_URL", "http://localhost:6333"),
		QdrantCollection: getenv("QDRANT_COLLECTION", "notes"),

		// 地图服务配置
		MapProvider:   getenv("MAP_PROVIDER", "baidu"),                            // baidu, amap, tencent
		BaiduMapAK:    getenv("BAIDU_MAP_AK", "BwSfNRca1pcp0y45GdgIpnlimAFwdQ1u"), // 百度地图 API Key
		AmapKey:       getenv("AMAP_KEY", ""),                                     // 高德地图 API Key
		TencentMapKey: getenv("TENCENT_MAP_KEY", ""),                              // 腾讯地图 API Key
	}

	// 验证配置
	if err := cfg.Validate(); err != nil {
		logger.Warn("config validation failed", logger.ErrorField(err))
		// 在开发环境可以继续，生产环境应该返回错误
	}

	return cfg
}

// Validate 验证配置
func (c *Config) Validate() error {
	var errors []string

	// 验证端口
	if port := getenv("APP_PORT", "7070"); port != "" {
		if p, err := strconv.Atoi(port); err != nil || p <= 0 || p > 65535 {
			errors = append(errors, fmt.Sprintf("invalid APP_PORT: %s", port))
		}
	}

	// 验证上传目录
	if c.UploadDir != "" {
		if info, err := os.Stat(c.UploadDir); err != nil {
			// 如果目录不存在，尝试创建
			if err := os.MkdirAll(c.UploadDir, 0755); err != nil {
				errors = append(errors, fmt.Sprintf("cannot create upload directory: %v", err))
			}
		} else if !info.IsDir() {
			errors = append(errors, fmt.Sprintf("upload directory is not a directory: %s", c.UploadDir))
		}
	}

	// 验证LLM配置（如果启用）
	if c.LLMEnabled {
		if c.LLMAPIKey == "" {
			errors = append(errors, "LLM_ENABLED is true but LLM_API_KEY is empty")
		}
		if c.LLMModel == "" {
			errors = append(errors, "LLM_ENABLED is true but LLM_MODEL is empty")
		}
	}

	// 验证Embedding配置（如果启用）
	if c.EmbedEnabled {
		if c.EmbedAPIKey == "" {
			errors = append(errors, "EMBED_ENABLED is true but EMBED_API_KEY is empty")
		}
		if c.EmbedModel == "" {
			errors = append(errors, "EMBED_ENABLED is true but EMBED_MODEL is empty")
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("config validation errors: %s", strings.Join(errors, "; "))
	}

	return nil
}

func MustParseDuration(key string, def time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}

func MustParseInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}
