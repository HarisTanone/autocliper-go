package scheduling

import (
	"autocliper/internal/storage"
	"fmt"
	"log/slog"
	"time"
)

type Scheduler struct {
	logger *slog.Logger
	store  *storage.FileStore
}

type ScheduleOption struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Interval    time.Duration `json:"interval"`
	Description string        `json:"description"`
}

type ScheduledPost struct {
	ID            string    `json:"id"`
	VideoID       string    `json:"video_id"`
	ClipID        int       `json:"clip_id"`
	AccountID     string    `json:"account_id"`
	TelegramUserID int64    `json:"telegram_user_id"`
	ScheduledTime time.Time `json:"scheduled_time"`
	Status        string    `json:"status"` // pending, posted, failed
	ClipPath      string    `json:"clip_path"`
	Caption       string    `json:"caption"`
}

var ScheduleOptions = []ScheduleOption{
	{"18m", "18 minute intervals", 18 * time.Minute, "Auto posting (90 minutes total)"},
}

func NewScheduler(logger *slog.Logger, store *storage.FileStore) *Scheduler {
	return &Scheduler{
		logger: logger,
		store:  store,
	}
}

func (s *Scheduler) CreateSchedule(videoID string, accountID string, telegramUserID int64, scheduleType string, clipCount int) ([]ScheduledPost, error) {
	// Fixed 18 minute interval
	interval := 18 * time.Minute
	
	var posts []ScheduledPost
	startTime := time.Now().Add(18 * time.Minute) // Start in 18 minutes
	
	for i := 0; i < clipCount; i++ {
		post := ScheduledPost{
			ID:             generateID(),
			VideoID:        videoID,
			ClipID:         i + 1,
			AccountID:      accountID,
			TelegramUserID: telegramUserID,
			ScheduledTime:  startTime.Add(time.Duration(i) * interval),
			Status:         "pending",
			ClipPath:       fmt.Sprintf("data/temp/clip_%d.mp4", i+1),
			Caption:        fmt.Sprintf("Auto-generated caption for clip %d", i+1),
		}
		posts = append(posts, post)
	}
	
	// Save to file
	err := s.saveSchedule(posts)
	if err != nil {
		return nil, err
	}
	
	s.logger.Info("Schedule created",
		slog.String("video_id", videoID),
		slog.Int("clip_count", clipCount),
		slog.String("interval", interval.String()))
	
	return posts, nil
}

func (s *Scheduler) GetPendingPosts() ([]ScheduledPost, error) {
	var data struct {
		Posts []ScheduledPost `json:"posts"`
	}
	
	err := s.store.ReadJSON("data/scheduled_posts.json", &data)
	if err != nil {
		return []ScheduledPost{}, nil // Return empty if file doesn't exist
	}
	
	var pending []ScheduledPost
	now := time.Now()
	
	for _, post := range data.Posts {
		if post.Status == "pending" && post.ScheduledTime.Before(now) {
			pending = append(pending, post)
		}
	}
	
	return pending, nil
}

func (s *Scheduler) MarkAsPosted(postID string) error {
	var data struct {
		Posts []ScheduledPost `json:"posts"`
	}
	
	err := s.store.ReadJSON("data/scheduled_posts.json", &data)
	if err != nil {
		return err
	}
	
	for i, post := range data.Posts {
		if post.ID == postID {
			data.Posts[i].Status = "posted"
			break
		}
	}
	
	return s.store.WriteJSON("data/scheduled_posts.json", data)
}

func (s *Scheduler) saveSchedule(posts []ScheduledPost) error {
	// Load existing posts
	var data struct {
		Posts []ScheduledPost `json:"posts"`
	}
	
	s.store.ReadJSON("data/scheduled_posts.json", &data)
	
	// Add new posts
	data.Posts = append(data.Posts, posts...)
	
	return s.store.WriteJSON("data/scheduled_posts.json", data)
}

func generateID() string {
	return fmt.Sprintf("post_%d", time.Now().UnixNano())
}