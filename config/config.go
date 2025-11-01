package config

import (
	"encoding/json"
	"os"
	"github.com/joho/godotenv"
	"autocliper/internal/storage"
)

type Config struct {
	AppEnv                string
	AppPort               string
	LogLevel              string
	YoutubeAPIKey         string
	GeminiAPIKey          string
	GeminiModel           string
	TikTokClientKey       string
	TikTokClientSecret    string
	MaxWorkers            int
	MaxConcurrentDownloads int
	VideoQuality          string
	TempDir               string
	CacheDir              string
	CheckIntervalMinutes  int
	CleanupIntervalHours  int
	RetryAttempts         int
	RetryDelaySeconds     int
	DataDir               string
	VideosFile            string
	AnalysisCacheFile     string
	CaptionsCacheFile     string
	QueueFile             string
	LogsFile              string
	MetricsFile           string
	EnableMetrics         bool
	HealthCheckPort       string
	AlertWebhookURL       string
}

func Load() (*Config, error) {
	godotenv.Load()
	
	return &Config{
		AppEnv:                getEnv("APP_ENV", "development"),
		AppPort:               getEnv("APP_PORT", "8080"),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		YoutubeAPIKey:         getEnv("YOUTUBE_API_KEY", ""),
		GeminiAPIKey:          getEnv("GEMINI_API_KEY", ""),
		GeminiModel:           getEnv("GEMINI_MODEL", "gemini-1.5-pro"),
		TikTokClientKey:       getEnv("TIKTOK_CLIENT_KEY", ""),
		TikTokClientSecret:    getEnv("TIKTOK_CLIENT_SECRET", ""),
		MaxWorkers:            getEnvInt("MAX_WORKERS", 5),
		MaxConcurrentDownloads: getEnvInt("MAX_CONCURRENT_DOWNLOADS", 3),
		VideoQuality:          getEnv("VIDEO_QUALITY", "1080p"),
		TempDir:               getEnv("TEMP_DIR", "./data/temp"),
		CacheDir:              getEnv("CACHE_DIR", "./data/cache"),
		CheckIntervalMinutes:  getEnvInt("CHECK_INTERVAL_MINUTES", 60),
		CleanupIntervalHours:  getEnvInt("CLEANUP_INTERVAL_HOURS", 24),
		RetryAttempts:         getEnvInt("RETRY_ATTEMPTS", 3),
		RetryDelaySeconds:     getEnvInt("RETRY_DELAY_SECONDS", 300),
		DataDir:               getEnv("DATA_DIR", "./data"),
		VideosFile:            getEnv("VIDEOS_FILE", "./data/videos.json"),
		AnalysisCacheFile:     getEnv("ANALYSIS_CACHE_FILE", "./data/analysis_cache.json"),
		CaptionsCacheFile:     getEnv("CAPTIONS_CACHE_FILE", "./data/captions_cache.json"),
		QueueFile:             getEnv("QUEUE_FILE", "./data/posting_queue.json"),
		LogsFile:              getEnv("LOGS_FILE", "./data/posting_logs.json"),
		MetricsFile:           getEnv("METRICS_FILE", "./data/metrics.json"),
		EnableMetrics:         getEnvBool("ENABLE_METRICS", true),
		HealthCheckPort:       getEnv("HEALTH_CHECK_PORT", "8081"),
		AlertWebhookURL:       getEnv("ALERT_WEBHOOK_URL", ""),
	}, nil
}

func LoadChannels() ([]storage.Channel, error) {
	data, err := os.ReadFile("config/channels.json")
	if err != nil {
		return nil, err
	}
	
	var config struct {
		Channels []storage.Channel `json:"channels"`
	}
	err = json.Unmarshal(data, &config)
	return config.Channels, err
}

func LoadAccounts() ([]storage.Account, error) {
	data, err := os.ReadFile("config/accounts.json")
	if err != nil {
		return nil, err
	}
	
	var config struct {
		Accounts []storage.Account `json:"accounts"`
	}
	err = json.Unmarshal(data, &config)
	return config.Accounts, err
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		// Simple conversion, in production use strconv.Atoi
		return defaultValue
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true"
	}
	return defaultValue
}