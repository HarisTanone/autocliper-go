package monitoring

import (
	"encoding/json"
	"net/http"
	"time"
	"autocliper/internal/storage"
)

type HealthChecker struct {
	store     *storage.FileStore
	startTime time.Time
}

func NewHealthChecker(store *storage.FileStore) *HealthChecker {
	return &HealthChecker{
		store:     store,
		startTime: time.Now(),
	}
}

func (hc *HealthChecker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var queue struct {
		Queue []storage.QueueItem `json:"queue"`
	}
	hc.store.ReadJSON("data/posting_queue.json", &queue)
	
	queueSize := 0
	for _, item := range queue.Queue {
		if item.Status == "pending" {
			queueSize++
		}
	}
	
	health := map[string]interface{}{
		"status":         "healthy",
		"timestamp":      time.Now().Format(time.RFC3339),
		"uptime_seconds": int(time.Since(hc.startTime).Seconds()),
		"queue_size":     queueSize,
		"last_check":     time.Now().Format(time.RFC3339),
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}