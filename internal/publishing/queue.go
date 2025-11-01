package publishing

import (
	"log/slog"
	"time"
	"autocliper/internal/storage"
)

type Queue struct {
	store  *storage.FileStore
	logger *slog.Logger
}

func NewQueue(store *storage.FileStore, logger *slog.Logger) *Queue {
	return &Queue{
		store:  store,
		logger: logger,
	}
}

func (q *Queue) Add(item *storage.QueueItem) error {
	var data struct {
		Queue []storage.QueueItem `json:"queue"`
	}
	
	q.store.ReadJSON("data/posting_queue.json", &data)
	data.Queue = append(data.Queue, *item)
	
	return q.store.WriteJSON("data/posting_queue.json", data)
}

func (q *Queue) GetNext() *storage.QueueItem {
	var data struct {
		Queue []storage.QueueItem `json:"queue"`
	}
	
	if err := q.store.ReadJSON("data/posting_queue.json", &data); err != nil {
		return nil
	}
	
	now := time.Now()
	for i, item := range data.Queue {
		if item.Status == "pending" && item.ScheduledAt.Before(now) {
			// Mark as processing
			data.Queue[i].Status = "processing"
			q.store.WriteJSON("data/posting_queue.json", data)
			return &data.Queue[i]
		}
	}
	
	return nil
}

func (q *Queue) Complete(itemID string) {
	q.updateStatus(itemID, "completed")
}

func (q *Queue) Fail(itemID string, retryCount int) {
	var data struct {
		Queue []storage.QueueItem `json:"queue"`
	}
	
	q.store.ReadJSON("data/posting_queue.json", &data)
	
	for i, item := range data.Queue {
		if item.ID == itemID {
			data.Queue[i].RetryCount = retryCount
			if retryCount >= 3 {
				data.Queue[i].Status = "failed"
			} else {
				data.Queue[i].Status = "pending"
				// Retry in 5 minutes
				data.Queue[i].ScheduledAt = time.Now().Add(5 * time.Minute)
			}
			break
		}
	}
	
	q.store.WriteJSON("data/posting_queue.json", data)
}

func (q *Queue) updateStatus(itemID, status string) {
	var data struct {
		Queue []storage.QueueItem `json:"queue"`
	}
	
	q.store.ReadJSON("data/posting_queue.json", &data)
	
	for i, item := range data.Queue {
		if item.ID == itemID {
			data.Queue[i].Status = status
			break
		}
	}
	
	q.store.WriteJSON("data/posting_queue.json", data)
}