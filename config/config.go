package config

import (
	"encoding/json"
	"os"
	"strconv"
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
	TelegramBotToken      string
	TikTokClientKey       string
	TikTokClientSecret    string
	TikTokEnvironment     string
	TikTokRedirectURI     string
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
	// Processing Settings
	DailyVideoLimit       int
	MinVideoDuration      int
	MaxVideoDuration      int
	PreferredDuration     int
	// Subtitle Settings
	SubtitleFontName      string
	SubtitleFontSize      int
	SubtitleMarginV       int
	SubtitleOutline       int
	// FFmpeg Settings
	FFmpegPreset          string
	FFmpegCRF             int
	VideoOutputWidth      int
	VideoOutputHeight     int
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
		TelegramBotToken:      getEnv("TELEGRAM_BOT_TOKEN", ""),
		TikTokClientKey:       getEnv("TIKTOK_CLIENT_KEY", ""),
		TikTokClientSecret:    getEnv("TIKTOK_CLIENT_SECRET", ""),
		TikTokEnvironment:     getEnv("TIKTOK_ENVIRONMENT", "sandbox"),
		TikTokRedirectURI:     getEnv("TIKTOK_REDIRECT_URI", "http://localhost:8080/tiktok/callback"),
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
		// Processing Settings
		DailyVideoLimit:       getEnvInt("DAILY_VIDEO_LIMIT", 25),
		MinVideoDuration:      getEnvInt("MIN_VIDEO_DURATION_SECONDS", 300),
		MaxVideoDuration:      getEnvInt("MAX_VIDEO_DURATION_SECONDS", 900),
		PreferredDuration:     getEnvInt("PREFERRED_DURATION_SECONDS", 600),
		// Subtitle Settings
		SubtitleFontName:      getEnv("SUBTITLE_FONT_NAME", "Arial Bold"),
		SubtitleFontSize:      getEnvInt("SUBTITLE_FONT_SIZE", 14),
		SubtitleMarginV:       getEnvInt("SUBTITLE_MARGIN_V", 60),
		SubtitleOutline:       getEnvInt("SUBTITLE_OUTLINE", 2),
		// FFmpeg Settings
		FFmpegPreset:          getEnv("FFMPEG_PRESET", "ultrafast"),
		FFmpegCRF:             getEnvInt("FFMPEG_CRF", 28),
		VideoOutputWidth:      getEnvInt("VIDEO_OUTPUT_WIDTH", 1080),
		VideoOutputHeight:     getEnvInt("VIDEO_OUTPUT_HEIGHT", 1920),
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
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true"
	}
	return defaultValue
}