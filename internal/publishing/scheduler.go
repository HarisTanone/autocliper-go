package publishing

import (
	"log/slog"
	"time"
	"autocliper/internal/storage"
	"autocliper/internal/utils"
	"autocliper/internal/processing"
)

type Scheduler struct {
	queue    *Queue
	logger   *slog.Logger
	accounts []storage.Account
}

func NewScheduler(queue *Queue, logger *slog.Logger, accounts []storage.Account) *Scheduler {
	return &Scheduler{
		queue:    queue,
		logger:   logger,
		accounts: accounts,
	}
}

func (s *Scheduler) ScheduleClips(videoID string, clips []processing.ClipResult, segments []storage.Segment, captions []string) {
	for i, clip := range clips {
		if clip.Error != nil {
			continue
		}
		
		segment := segments[i]
		caption := captions[i]
		
		// Find suitable accounts for this topic
		suitableAccounts := s.findSuitableAccounts(segment.Topic)
		
		for _, account := range suitableAccounts {
			optimalTime := s.calculateOptimalTime(account)
			
			item := storage.QueueItem{
				ID:          utils.GenerateID(),
				VideoID:     videoID,
				SegmentID:   segment.ID,
				ClipPath:    clip.Path,
				Caption:     caption,
				AccountID:   account.ID,
				ScheduledAt: optimalTime,
				Priority:    int(segment.Score),
				Status:      "pending",
				RetryCount:  0,
				CreatedAt:   time.Now(),
			}
			
			s.queue.Add(&item)
			
			s.logger.Info("clip scheduled",
				slog.String("video_id", videoID),
				slog.Int("segment_id", segment.ID),
				slog.String("account", account.Username),
				slog.Time("scheduled_at", optimalTime))
		}
	}
}

func (s *Scheduler) findSuitableAccounts(topic string) []storage.Account {
	var suitable []storage.Account
	
	for _, account := range s.accounts {
		if !account.Enabled {
			continue
		}
		
		for _, accountTopic := range account.Topics {
			if accountTopic == topic {
				suitable = append(suitable, account)
				break
			}
		}
	}
	
	return suitable
}

func (s *Scheduler) calculateOptimalTime(account storage.Account) time.Time {
	now := time.Now()
	
	// Find next posting time
	for _, timeStr := range account.PostingTimes {
		postTime, _ := time.Parse("15:04", timeStr)
		
		// Set to today's date
		scheduledTime := time.Date(now.Year(), now.Month(), now.Day(),
			postTime.Hour(), postTime.Minute(), 0, 0, now.Location())
		
		// If time has passed today, schedule for tomorrow
		if scheduledTime.Before(now) {
			scheduledTime = scheduledTime.Add(24 * time.Hour)
		}
		
		return scheduledTime
	}
	
	// Default to 1 hour from now
	return now.Add(time.Hour)
}