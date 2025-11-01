package storage

import "time"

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