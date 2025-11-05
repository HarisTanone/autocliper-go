package publishing

import (
	"log/slog"
	"autocliper/internal/storage"
)

type QueueDB struct {
	store  *storage.SupabaseREST
	logger *slog.Logger
}

func NewQueueDB(store *storage.SupabaseREST, logger *slog.Logger) *QueueDB {
	return &QueueDB{
		store:  store,
		logger: logger,
	}
}

func (q *QueueDB) Add(item *storage.QueueItem) error {
	// Convert legacy QueueItem to ScheduledPostDB
	post := &storage.ScheduledPostDB{
		ClipID:          item.ClipPath, // Use clip path as temp ID
		TikTokAccountID: item.AccountID,
		UserID:          123456789, // Default user
		ScheduledTime:   item.ScheduledAt,
		Caption:         item.Caption,
		Priority:        item.Priority,
		Status:          item.Status,
		RetryCount:      item.RetryCount,
	}
	
	return q.store.CreateScheduledPost(post)
}

func (q *QueueDB) GetNext() *storage.QueueItem {
	posts, err := q.store.GetPendingPosts()
	if err != nil || len(posts) == 0 {
		return nil
	}
	
	// Convert first pending post to legacy QueueItem
	post := posts[0]
	item := &storage.QueueItem{
		ID:          post.ID,
		VideoID:     post.ClipID, // Temp mapping
		ClipPath:    *post.FilePath,
		Caption:     post.Caption,
		AccountID:   post.TikTokAccountID,
		ScheduledAt: post.ScheduledTime,
		Priority:    post.Priority,
		Status:      post.Status,
		RetryCount:  post.RetryCount,
		CreatedAt:   post.CreatedAt,
	}
	
	// Mark as processing
	q.store.UpdatePostStatus(post.ID, "processing", nil, nil)
	
	return item
}

func (q *QueueDB) Complete(itemID string) {
	q.store.UpdatePostStatus(itemID, "posted", nil, nil)
}

func (q *QueueDB) Fail(itemID string, retryCount int) {
	if retryCount >= 3 {
		errorMsg := "Max retries exceeded"
		q.store.UpdatePostStatus(itemID, "failed", nil, &errorMsg)
	} else {
		q.store.UpdatePostStatus(itemID, "pending", nil, nil)
	}
}