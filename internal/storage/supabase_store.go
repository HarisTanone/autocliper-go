package storage

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type SupabaseStore struct {
	db     *sqlx.DB
	logger *slog.Logger
}

func NewSupabaseStore(logger *slog.Logger) (*SupabaseStore, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable not set")
	}

	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &SupabaseStore{
		db:     db,
		logger: logger,
	}, nil
}

func (s *SupabaseStore) Close() error {
	return s.db.Close()
}

// User operations
func (s *SupabaseStore) CreateUser(telegramID int64, username, firstName string) error {
	query := `
		INSERT INTO users (telegram_id, username, first_name) 
		VALUES ($1, $2, $3) 
		ON CONFLICT (telegram_id) DO UPDATE SET 
			username = EXCLUDED.username,
			first_name = EXCLUDED.first_name,
			updated_at = NOW()`
	
	_, err := s.db.Exec(query, telegramID, username, firstName)
	return err
}

func (s *SupabaseStore) GetUser(telegramID int64) (*User, error) {
	var user User
	query := `SELECT * FROM users WHERE telegram_id = $1`
	err := s.db.Get(&user, query, telegramID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

// Video operations
func (s *SupabaseStore) CreateVideo(video *VideoDB) error {
	query := `
		INSERT INTO videos (id, user_id, title, url, duration, published_at, original_file_path, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			url = EXCLUDED.url,
			duration = EXCLUDED.duration,
			published_at = EXCLUDED.published_at,
			original_file_path = EXCLUDED.original_file_path,
			status = EXCLUDED.status,
			updated_at = NOW()`
	
	_, err := s.db.Exec(query, video.ID, video.UserID, video.Title, video.URL, 
		video.Duration, video.PublishedAt, video.OriginalFilePath, video.Status)
	return err
}

func (s *SupabaseStore) UpdateVideoStatus(videoID string, status string, processed bool, clipsCreated int) error {
	query := `
		UPDATE videos 
		SET status = $2, processed = $3, clips_created = $4, updated_at = NOW()
		WHERE id = $1`
	
	_, err := s.db.Exec(query, videoID, status, processed, clipsCreated)
	return err
}

func (s *SupabaseStore) GetVideo(videoID string) (*VideoDB, error) {
	var video VideoDB
	query := `SELECT * FROM videos WHERE id = $1`
	err := s.db.Get(&video, query, videoID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &video, err
}

// Clip operations
func (s *SupabaseStore) CreateClip(clip *ClipDB) error {
	query := `
		INSERT INTO clips (video_id, segment_id, file_path, subtitle_path, start_time, end_time, 
			duration, score, reason, caption, has_face, face_position, topic)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id`
	
	err := s.db.QueryRow(query, clip.VideoID, clip.SegmentID, clip.FilePath, clip.SubtitlePath,
		clip.StartTime, clip.EndTime, clip.Duration, clip.Score, clip.Reason, clip.Caption,
		clip.HasFace, clip.FacePosition, clip.Topic).Scan(&clip.ID)
	return err
}

func (s *SupabaseStore) GetClipsByVideo(videoID string) ([]ClipDB, error) {
	var clips []ClipDB
	query := `SELECT * FROM clips WHERE video_id = $1 ORDER BY segment_id`
	err := s.db.Select(&clips, query, videoID)
	return clips, err
}

// Scheduled posts operations
func (s *SupabaseStore) CreateScheduledPost(post *ScheduledPostDB) error {
	query := `
		INSERT INTO scheduled_posts (clip_id, tiktok_account_id, user_id, scheduled_time, caption, priority)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`
	
	err := s.db.QueryRow(query, post.ClipID, post.TikTokAccountID, post.UserID,
		post.ScheduledTime, post.Caption, post.Priority).Scan(&post.ID)
	return err
}

func (s *SupabaseStore) GetPendingPosts() ([]ScheduledPostDB, error) {
	var posts []ScheduledPostDB
	query := `
		SELECT sp.*, c.file_path, c.subtitle_path 
		FROM scheduled_posts sp
		JOIN clips c ON sp.clip_id = c.id
		WHERE sp.status = 'pending' AND sp.scheduled_time <= NOW()
		ORDER BY sp.priority DESC, sp.scheduled_time ASC`
	
	err := s.db.Select(&posts, query)
	return posts, err
}

func (s *SupabaseStore) UpdatePostStatus(postID string, status string, tiktokVideoID *string, errorMsg *string) error {
	query := `
		UPDATE scheduled_posts 
		SET status = $2, posted_at = CASE WHEN $2 = 'posted' THEN NOW() ELSE posted_at END,
			tiktok_video_id = $3, error_message = $4, updated_at = NOW()
		WHERE id = $1`
	
	_, err := s.db.Exec(query, postID, status, tiktokVideoID, errorMsg)
	return err
}

// TikTok accounts operations
func (s *SupabaseStore) CreateTikTokAccount(account *TikTokAccountDB) error {
	query := `
		INSERT INTO tiktok_accounts (user_id, username, display_name, access_token, refresh_token, 
			token_expires_at, topics, posting_times, timezone, max_posts_per_day, enabled)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id`
	
	err := s.db.QueryRow(query, account.UserID, account.Username, account.DisplayName,
		account.AccessToken, account.RefreshToken, account.TokenExpiresAt, account.Topics,
		account.PostingTimes, account.Timezone, account.MaxPostsPerDay, account.Enabled).Scan(&account.ID)
	return err
}

func (s *SupabaseStore) GetTikTokAccountsByUser(userID int64) ([]TikTokAccountDB, error) {
	var accounts []TikTokAccountDB
	query := `SELECT * FROM tiktok_accounts WHERE user_id = $1 AND enabled = true`
	err := s.db.Select(&accounts, query, userID)
	return accounts, err
}

func (s *SupabaseStore) GetTikTokAccount(accountID string) (*TikTokAccountDB, error) {
	var account TikTokAccountDB
	query := `SELECT * FROM tiktok_accounts WHERE id = $1`
	err := s.db.Get(&account, query, accountID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &account, err
}

// Processing queue operations
func (s *SupabaseStore) AddToProcessingQueue(videoID string, userID int64, priority int) error {
	query := `
		INSERT INTO processing_queue (video_id, user_id, priority)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`
	
	_, err := s.db.Exec(query, videoID, userID, priority)
	return err
}

func (s *SupabaseStore) GetNextQueueItem() (*ProcessingQueueDB, error) {
	var item ProcessingQueueDB
	query := `
		SELECT * FROM processing_queue 
		WHERE status = 'pending' 
		ORDER BY priority DESC, created_at ASC 
		LIMIT 1`
	
	err := s.db.Get(&item, query)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &item, err
}

func (s *SupabaseStore) UpdateQueueItemStatus(itemID string, status string, errorMsg *string) error {
	query := `
		UPDATE processing_queue 
		SET status = $2, error_message = $3, updated_at = NOW()
		WHERE id = $1`
	
	_, err := s.db.Exec(query, itemID, status, errorMsg)
	return err
}

// File cleanup operations
func (s *SupabaseStore) GetFilesToCleanup() ([]FileCleanupInfo, error) {
	var files []FileCleanupInfo
	query := `
		SELECT DISTINCT 
			v.original_file_path as file_path,
			'original' as file_type,
			v.id as video_id
		FROM videos v
		JOIN scheduled_posts sp ON sp.user_id = v.user_id
		JOIN clips c ON c.video_id = v.id AND c.id = sp.clip_id
		WHERE sp.status = 'posted' AND v.original_file_path IS NOT NULL
		
		UNION ALL
		
		SELECT DISTINCT
			c.file_path,
			'clip' as file_type,
			c.video_id
		FROM clips c
		JOIN scheduled_posts sp ON sp.clip_id = c.id
		WHERE sp.status = 'posted' AND c.file_path IS NOT NULL
		
		UNION ALL
		
		SELECT DISTINCT
			c.subtitle_path as file_path,
			'subtitle' as file_type,
			c.video_id
		FROM clips c
		JOIN scheduled_posts sp ON sp.clip_id = c.id
		WHERE sp.status = 'posted' AND c.subtitle_path IS NOT NULL`
	
	err := s.db.Select(&files, query)
	return files, err
}

func (s *SupabaseStore) MarkFilesAsDeleted(videoID string) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Clear file paths from videos table
	_, err = tx.Exec(`UPDATE videos SET original_file_path = NULL WHERE id = $1`, videoID)
	if err != nil {
		return err
	}

	// Clear file paths from clips table
	_, err = tx.Exec(`UPDATE clips SET file_path = NULL, subtitle_path = NULL WHERE video_id = $1`, videoID)
	if err != nil {
		return err
	}

	return tx.Commit()
}