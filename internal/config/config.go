package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	// 服务器配置
	Port        int    `json:"port"`
	Environment string `json:"environment"`
	LogLevel    string `json:"log_level"`

	// 认证配置
	Password    string `json:"password"`
	WebPassword string `json:"web_password"`

	// Gemini API配置
	GeminiAPIKeys  []string `json:"gemini_api_keys"`
	InvalidAPIKeys []string `json:"invalid_api_keys"`

	// 限流配置
	MaxRequestsPerMinute   int `json:"max_requests_per_minute"`
	MaxRequestsPerDayPerIP int `json:"max_requests_per_day_per_ip"`
	APIKeyDailyLimit       int `json:"api_key_daily_limit"`

	// 流式传输配置
	FakeStreaming         bool    `json:"fake_streaming"`
	FakeStreamingInterval float64 `json:"fake_streaming_interval"`

	// 并发配置
	ConcurrentRequests         int `json:"concurrent_requests"`
	IncreaseOncurrentOnFailure int `json:"increase_concurrent_on_failure"`
	MaxConcurrentRequests      int `json:"max_concurrent_requests"`

	// 缓存配置
	CacheExpiryTime       int  `json:"cache_expiry_time"`
	MaxCacheEntries       int  `json:"max_cache_entries"`
	CalculateCacheEntries int  `json:"calculate_cache_entries"`
	PreciseCache          bool `json:"precise_cache"`

	// Vertex AI配置
	EnableVertex          bool   `json:"enable_vertex"`
	GoogleCredentialsJSON string `json:"google_credentials_json"`
	EnableVertexExpress   bool   `json:"enable_vertex_express"`
	VertexExpressAPIKey   string `json:"vertex_express_api_key"`

	// 搜索配置
	SearchMode   bool   `json:"search_mode"`
	SearchPrompt string `json:"search_prompt"`

	// 随机字符串配置
	RandomString       bool `json:"random_string"`
	RandomStringLength int  `json:"random_string_length"`

	// 其他配置
	MaxEmptyResponses  int      `json:"max_empty_responses"`
	BlockedModels      []string `json:"blocked_models"`
	WhitelistModels    []string `json:"whitelist_models"`
	WhitelistUserAgent []string `json:"whitelist_user_agent"`
	PublicMode         bool     `json:"public_mode"`
	DashboardURL       string   `json:"dashboard_url"`
	AllowedOrigins     []string `json:"allowed_origins"`

	// 存储配置
	EnableStorage bool   `json:"enable_storage"`
	StorageDir    string `json:"storage_dir"`
}

func Load() (*Config, error) {
	// 尝试加载.env文件
	_ = godotenv.Load()

	cfg := &Config{
		// 默认值
		Port:        getEnvAsInt("PORT", 7860),
		Environment: getEnv("ENVIRONMENT", "development"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		Password:    getEnv("PASSWORD", "123"),
		WebPassword: getEnv("WEB_PASSWORD", ""),

		MaxRequestsPerMinute:   getEnvAsInt("MAX_REQUESTS_PER_MINUTE", 30),
		MaxRequestsPerDayPerIP: getEnvAsInt("MAX_REQUESTS_PER_DAY_PER_IP", 600),
		APIKeyDailyLimit:       getEnvAsInt("API_KEY_DAILY_LIMIT", 100),

		FakeStreaming:         getEnvAsBool("FAKE_STREAMING", true),
		FakeStreamingInterval: getEnvAsFloat("FAKE_STREAMING_INTERVAL", 1.0),

		ConcurrentRequests:         getEnvAsInt("CONCURRENT_REQUESTS", 1),
		IncreaseOncurrentOnFailure: getEnvAsInt("INCREASE_CONCURRENT_ON_FAILURE", 0),
		MaxConcurrentRequests:      getEnvAsInt("MAX_CONCURRENT_REQUESTS", 3),

		CacheExpiryTime:       getEnvAsInt("CACHE_EXPIRY_TIME", 21600),
		MaxCacheEntries:       getEnvAsInt("MAX_CACHE_ENTRIES", 500),
		CalculateCacheEntries: getEnvAsInt("CALCULATE_CACHE_ENTRIES", 6),
		PreciseCache:          getEnvAsBool("PRECISE_CACHE", false),

		EnableVertex:          getEnvAsBool("ENABLE_VERTEX", false),
		GoogleCredentialsJSON: getEnv("GOOGLE_CREDENTIALS_JSON", ""),
		EnableVertexExpress:   getEnvAsBool("ENABLE_VERTEX_EXPRESS", false),
		VertexExpressAPIKey:   getEnv("VERTEX_EXPRESS_API_KEY", ""),

		SearchMode:   getEnvAsBool("SEARCH_MODE", false),
		SearchPrompt: getEnv("SEARCH_PROMPT", "（使用搜索工具联网搜索，需要在content中结合搜索内容）"),

		RandomString:       getEnvAsBool("RANDOM_STRING", true),
		RandomStringLength: getEnvAsInt("RANDOM_STRING_LENGTH", 5),

		MaxEmptyResponses: getEnvAsInt("MAX_EMPTY_RESPONSES", 5),
		PublicMode:        getEnvAsBool("PUBLIC_MODE", false),
		DashboardURL:      getEnv("DASHBOARD_URL", ""),

		EnableStorage: getEnvAsBool("ENABLE_STORAGE", false),
		StorageDir:    getEnv("STORAGE_DIR", "/hajimi/settings/"),
	}

	// 设置WebPassword默认值
	if cfg.WebPassword == "" {
		cfg.WebPassword = cfg.Password
	}

	// 解析API密钥
	geminiKeys := getEnv("GEMINI_API_KEYS", "")
	if geminiKeys != "" {
		cfg.GeminiAPIKeys = strings.Split(geminiKeys, ",")
		for i, key := range cfg.GeminiAPIKeys {
			cfg.GeminiAPIKeys[i] = strings.TrimSpace(key)
		}
	}

	// 解析无效API密钥
	invalidKeys := getEnv("INVALID_API_KEYS", "")
	if invalidKeys != "" {
		cfg.InvalidAPIKeys = strings.Split(invalidKeys, ",")
		for i, key := range cfg.InvalidAPIKeys {
			cfg.InvalidAPIKeys[i] = strings.TrimSpace(key)
		}
	}

	// 解析屏蔽模型
	blockedModels := getEnv("BLOCKED_MODELS", "")
	if blockedModels != "" {
		cfg.BlockedModels = strings.Split(blockedModels, ",")
		for i, model := range cfg.BlockedModels {
			cfg.BlockedModels[i] = strings.TrimSpace(model)
		}
	}

	// 解析白名单模型
	whitelistModels := getEnv("WHITELIST_MODELS", "")
	if whitelistModels != "" {
		cfg.WhitelistModels = strings.Split(whitelistModels, ",")
		for i, model := range cfg.WhitelistModels {
			cfg.WhitelistModels[i] = strings.TrimSpace(model)
		}
	}

	// 解析白名单UserAgent
	whitelistUA := getEnv("WHITELIST_USER_AGENT", "")
	if whitelistUA != "" {
		cfg.WhitelistUserAgent = strings.Split(whitelistUA, ",")
		for i, ua := range cfg.WhitelistUserAgent {
			cfg.WhitelistUserAgent[i] = strings.ToLower(strings.TrimSpace(ua))
		}
	}

	// 解析允许的源
	allowedOrigins := getEnv("ALLOWED_ORIGINS", "")
	if allowedOrigins != "" {
		cfg.AllowedOrigins = strings.Split(allowedOrigins, ",")
		for i, origin := range cfg.AllowedOrigins {
			cfg.AllowedOrigins[i] = strings.TrimSpace(origin)
		}
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
		// 也支持字符串形式
		value = strings.ToLower(value)
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f
		}
	}
	return defaultValue
}
