package storage

import (
	"time"
	"github.com/lib/pq"
)

type Video struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	ChannelID   string    `json:"channel_id"`
	URL         string    `json:"url"`
	Duration    int       `json:"duration"`
	PublishedAt time.Time `json:"published_at"`
	DownloadedAt *time.Time `json:"downloaded_at,omitempty"`
	Processed   bool      `json:"processed"`
	ClipsCreated int      `json:"clips_created"`
	Status      string    `json:"status"`
}

type Segment struct {
	ID              int    `json:"id"`
	StartTime       string `json:"start_time"`
	EndTime         string `json:"end_time"`
	Duration        int    `json:"duration"`
	Score           float64 `json:"score"`
	Reason          string `json:"reason"`
	SuggestedCaption string `json:"suggested_caption"`
	HasFace         bool   `json:"has_face"`
	FacePosition    string `json:"face_position"`
	Topic           string `json:"topic"`
}

type Analysis struct {
	VideoID         string              `json:"video_id"`
	Title           string              `json:"title"`
	AnalyzedAt      time.Time           `json:"analyzed_at"`
	Segments        []Segment           `json:"segments"`
	PostingSchedule []PostingSchedule   `json:"posting_schedule"`
}

type PostingSchedule struct {
	SegmentID   int       `json:"segment_id"`
	OptimalTime time.Time `json:"optimal_time"`
	Reason      string    `json:"reason"`
}

type QueueItem struct {
	ID          string    `json:"id"`
	VideoID     string    `json:"video_id"`
	SegmentID   int       `json:"segment_id"`
	ClipPath    string    `json:"clip_path"`
	Caption     string    `json:"caption"`
	AccountID   string    `json:"account_id"`
	ScheduledAt time.Time `json:"scheduled_at"`
	Priority    int       `json:"priority"`
	Status      string    `json:"status"`
	RetryCount  int       `json:"retry_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type Channel struct {
	ID                   string   `json:"id"`
	YoutubeID           string   `json:"youtube_id"`
	Name                string   `json:"name"`
	TargetAccounts      []string `json:"target_accounts"`
	Topic               string   `json:"topic"`
	Enabled             bool     `json:"enabled"`
	MinDuration         int      `json:"min_duration"`
	MaxDuration         int      `json:"max_duration"`
	PreferredDuration   int      `json:"preferred_duration"`
	CheckIntervalMinutes int     `json:"check_interval_minutes"`
}

type Account struct {
	ID              string    `json:"id"`
	Username        string    `json:"username"`
	AccessToken     string    `json:"access_token"`
	RefreshToken    string    `json:"refresh_token"`
	TokenExpiresAt  time.Time `json:"token_expires_at"`
	Topics          []string  `json:"topics"`
	PostingTimes    []string  `json:"posting_times"`
	Timezone        string    `json:"timezone"`
	MaxPostsPerDay  int       `json:"max_posts_per_day"`
	Enabled         bool      `json:"enabled"`
}

type Metrics struct {
	Timestamp              time.Time `json:"timestamp"`
	VideosProcessed        int       `json:"videos_processed"`
	ClipsCreated          int       `json:"clips_created"`
	PostsPublished        int       `json:"posts_published"`
	PostsFailed           int       `json:"posts_failed"`
	AvgProcessingTimeSeconds float64 `json:"avg_processing_time_seconds"`
	CacheHitRate          float64   `json:"cache_hit_rate"`
	ActiveWorkers         int       `json:"active_workers"`
	QueueSize             int       `json:"queue_size"`
}

// Database models for Supabase
type User struct {
	ID                   int64     `db:"id" json:"id"`
	TelegramID          int64     `db:"telegram_id" json:"telegram_id"`
	Username            *string   `db:"username" json:"username"`
	FirstName           *string   `db:"first_name" json:"first_name"`
	SubscriptionPlan    string    `db:"subscription_plan" json:"subscription_plan"`
	CreditsRemaining    int       `db:"credits_remaining" json:"credits_remaining"`
	CreditsUsedThisMonth int      `db:"credits_used_this_month" json:"credits_used_this_month"`
	CreatedAt           time.Time `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time `db:"updated_at" json:"updated_at"`
}

type VideoDB struct {
	ID               string     `db:"id" json:"id"`
	UserID           int64      `db:"user_id" json:"user_id"`
	Title            string     `db:"title" json:"title"`
	URL              string     `db:"url" json:"url"`
	Duration         int        `db:"duration" json:"duration"`
	PublishedAt      *time.Time `db:"published_at" json:"published_at"`
	DownloadedAt     *time.Time `db:"downloaded_at" json:"downloaded_at"`
	OriginalFilePath *string    `db:"original_file_path" json:"original_file_path"`
	Processed        bool       `db:"processed" json:"processed"`
	ClipsCreated     int        `db:"clips_created" json:"clips_created"`
	Status           string     `db:"status" json:"status"`
	CreatedAt        time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time  `db:"updated_at" json:"updated_at"`
}

type ClipDB struct {
	ID           string     `db:"id" json:"id"`
	VideoID      string     `db:"video_id" json:"video_id"`
	SegmentID    int        `db:"segment_id" json:"segment_id"`
	FilePath     string     `db:"file_path" json:"file_path"`
	SubtitlePath *string    `db:"subtitle_path" json:"subtitle_path"`
	StartTime    string     `db:"start_time" json:"start_time"`
	EndTime      string     `db:"end_time" json:"end_time"`
	Duration     int        `db:"duration" json:"duration"`
	Score        *float64   `db:"score" json:"score"`
	Reason       *string    `db:"reason" json:"reason"`
	Caption      *string    `db:"caption" json:"caption"`
	HasFace      bool       `db:"has_face" json:"has_face"`
	FacePosition *string    `db:"face_position" json:"face_position"`
	Topic        *string    `db:"topic" json:"topic"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
}

type TikTokAccountDB struct {
	ID              string         `db:"id" json:"id"`
	UserID          int64          `db:"user_id" json:"user_id"`
	Username        string         `db:"username" json:"username"`
	DisplayName     *string        `db:"display_name" json:"display_name"`
	AccessToken     *string        `db:"access_token" json:"access_token"`
	RefreshToken    *string        `db:"refresh_token" json:"refresh_token"`
	TokenExpiresAt  *time.Time     `db:"token_expires_at" json:"token_expires_at"`
	Topics          pq.StringArray `db:"topics" json:"topics"`
	PostingTimes    pq.StringArray `db:"posting_times" json:"posting_times"`
	Timezone        string         `db:"timezone" json:"timezone"`
	MaxPostsPerDay  int            `db:"max_posts_per_day" json:"max_posts_per_day"`
	Enabled         bool           `db:"enabled" json:"enabled"`
	CreatedAt       time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time      `db:"updated_at" json:"updated_at"`
}

type ScheduledPostDB struct {
	ID              string     `db:"id" json:"id"`
	ClipID          string     `db:"clip_id" json:"clip_id"`
	TikTokAccountID string     `db:"tiktok_account_id" json:"tiktok_account_id"`
	UserID          int64      `db:"user_id" json:"user_id"`
	ScheduledTime   time.Time  `db:"scheduled_time" json:"scheduled_time"`
	Caption         string     `db:"caption" json:"caption"`
	Priority        int        `db:"priority" json:"priority"`
	Status          string     `db:"status" json:"status"`
	RetryCount      int        `db:"retry_count" json:"retry_count"`
	PostedAt        *time.Time `db:"posted_at" json:"posted_at"`
	TikTokVideoID   *string    `db:"tiktok_video_id" json:"tiktok_video_id"`
	ErrorMessage    *string    `db:"error_message" json:"error_message"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
	// Additional fields from JOIN queries
	FilePath        *string    `db:"file_path" json:"file_path,omitempty"`
	SubtitlePath    *string    `db:"subtitle_path" json:"subtitle_path,omitempty"`
}

type ProcessingQueueDB struct {
	ID           string     `db:"id" json:"id"`
	VideoID      string     `db:"video_id" json:"video_id"`
	UserID       int64      `db:"user_id" json:"user_id"`
	Status       string     `db:"status" json:"status"`
	Priority     int        `db:"priority" json:"priority"`
	RetryCount   int        `db:"retry_count" json:"retry_count"`
	ErrorMessage *string    `db:"error_message" json:"error_message"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
}

type FileCleanupInfo struct {
	FilePath string `db:"file_path" json:"file_path"`
	FileType string `db:"file_type" json:"file_type"`
	VideoID  string `db:"video_id" json:"video_id"`
}