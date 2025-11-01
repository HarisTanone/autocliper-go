package ai

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type RateLimiter struct {
	rpm       int
	rpd       int
	requests  []time.Time
	mu        sync.Mutex
	dailyVideoCount int
	lastVideoDate   string
}

func NewRateLimiter(rpm, rpd int) *RateLimiter {
	return &RateLimiter{
		rpm: rpm,
		rpd: rpd,
		dailyVideoCount: 0,
		lastVideoDate: "",
	}
}

func (rl *RateLimiter) Wait(ctx context.Context) error {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	today := now.Format("2006-01-02")
	
	// Reset daily counter if new day
	if rl.lastVideoDate != today {
		rl.dailyVideoCount = 0
		rl.lastVideoDate = today
	}
	
	// Check daily video limit (1 per day)
	if rl.dailyVideoCount >= 1 {
		return fmt.Errorf("daily video limit reached: only 1 video per day")
	}
	
	// Clean old requests (older than 1 day)
	cutoff := now.Add(-24 * time.Hour)
	var recent []time.Time
	for _, req := range rl.requests {
		if req.After(cutoff) {
			recent = append(recent, req)
		}
	}
	rl.requests = recent
	
	// Check minute limit
	minuteAgo := now.Add(-time.Minute)
	recentMinute := 0
	for _, req := range rl.requests {
		if req.After(minuteAgo) {
			recentMinute++
		}
	}
	
	if recentMinute >= rl.rpm {
		// Wait until we can make next request
		waitTime := 12 * time.Second // 60s / 5 requests
		select {
		case <-time.After(waitTime):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	
	// Record this request
	rl.requests = append(rl.requests, now)
	return nil
}

func (rl *RateLimiter) IncrementVideoCount() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.dailyVideoCount++
}