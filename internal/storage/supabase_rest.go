package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type SupabaseREST struct {
	baseURL    string
	serviceKey string
	logger     *slog.Logger
	client     *http.Client
}

func NewSupabaseREST(logger *slog.Logger) (*SupabaseREST, error) {
	baseURL := os.Getenv("SUPABASE_URL")
	serviceKey := os.Getenv("SUPABASE_SERVICE_KEY")
	
	if baseURL == "" || serviceKey == "" {
		return nil, fmt.Errorf("missing SUPABASE_URL or SUPABASE_SERVICE_KEY")
	}
	
	return &SupabaseREST{
		baseURL:    baseURL,
		serviceKey: serviceKey,
		logger:     logger,
		client:     &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (s *SupabaseREST) request(method, endpoint string, body interface{}) ([]byte, error) {
	url := s.baseURL + "/rest/v1/" + endpoint
	
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonData)
	}
	
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "Bearer "+s.serviceKey)
	req.Header.Set("apikey", s.serviceKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")
	
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
	}
	
	return respBody, nil
}

// Video operations
func (s *SupabaseREST) CreateVideo(video *VideoDB) error {
	_, err := s.request("POST", "videos", video)
	return err
}

func (s *SupabaseREST) GetVideo(videoID string) (*VideoDB, error) {
	resp, err := s.request("GET", fmt.Sprintf("videos?id=eq.%s", videoID), nil)
	if err != nil {
		return nil, err
	}
	
	var videos []VideoDB
	if err := json.Unmarshal(resp, &videos); err != nil {
		return nil, err
	}
	
	if len(videos) == 0 {
		return nil, nil
	}
	
	return &videos[0], nil
}

func (s *SupabaseREST) UpdateVideoStatus(videoID string, status string, processed bool, clipsCreated int) error {
	update := map[string]interface{}{
		"status":        status,
		"processed":     processed,
		"clips_created": clipsCreated,
		"updated_at":    time.Now(),
	}
	
	_, err := s.request("PATCH", fmt.Sprintf("videos?id=eq.%s", videoID), update)
	return err
}

// Processing queue operations
func (s *SupabaseREST) AddToProcessingQueue(videoID string, userID int64, priority int) error {
	item := map[string]interface{}{
		"video_id": videoID,
		"user_id":  userID,
		"priority": priority,
		"status":   "pending",
	}
	
	_, err := s.request("POST", "processing_queue", item)
	return err
}

func (s *SupabaseREST) GetNextQueueItem() (*ProcessingQueueDB, error) {
	resp, err := s.request("GET", "processing_queue?status=eq.pending&order=priority.desc,created_at.asc&limit=1", nil)
	if err != nil {
		return nil, err
	}
	
	var items []ProcessingQueueDB
	if err := json.Unmarshal(resp, &items); err != nil {
		return nil, err
	}
	
	if len(items) == 0 {
		return nil, nil
	}
	
	return &items[0], nil
}

func (s *SupabaseREST) UpdateQueueItemStatus(itemID string, status string, errorMsg *string) error {
	update := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}
	
	if errorMsg != nil {
		update["error_message"] = *errorMsg
	}
	
	_, err := s.request("PATCH", fmt.Sprintf("processing_queue?id=eq.%s", itemID), update)
	return err
}

func (s *SupabaseREST) GetAllQueueItems() ([]ProcessingQueueDB, error) {
	resp, err := s.request("GET", "processing_queue?order=created_at.desc", nil)
	if err != nil {
		return nil, err
	}
	
	var items []ProcessingQueueDB
	if err := json.Unmarshal(resp, &items); err != nil {
		return nil, err
	}
	
	return items, nil
}

// Clip operations
func (s *SupabaseREST) CreateClip(clip *ClipDB) error {
	resp, err := s.request("POST", "clips", clip)
	if err != nil {
		return err
	}
	
	var clips []ClipDB
	if err := json.Unmarshal(resp, &clips); err != nil {
		return err
	}
	
	if len(clips) > 0 {
		clip.ID = clips[0].ID
	}
	
	return nil
}

// Scheduled posts operations
func (s *SupabaseREST) CreateScheduledPost(post *ScheduledPostDB) error {
	resp, err := s.request("POST", "scheduled_posts", post)
	if err != nil {
		return err
	}
	
	var posts []ScheduledPostDB
	if err := json.Unmarshal(resp, &posts); err != nil {
		return err
	}
	
	if len(posts) > 0 {
		post.ID = posts[0].ID
	}
	
	return nil
}

func (s *SupabaseREST) GetPendingPosts() ([]ScheduledPostDB, error) {
	resp, err := s.request("GET", "scheduled_posts?status=eq.pending&scheduled_time=lte."+time.Now().Format(time.RFC3339), nil)
	if err != nil {
		return nil, err
	}
	
	var posts []ScheduledPostDB
	if err := json.Unmarshal(resp, &posts); err != nil {
		return nil, err
	}
	
	return posts, nil
}

func (s *SupabaseREST) UpdatePostStatus(postID string, status string, tiktokVideoID *string, errorMsg *string) error {
	update := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}
	
	if status == "posted" {
		update["posted_at"] = time.Now()
	}
	
	if tiktokVideoID != nil {
		update["tiktok_video_id"] = *tiktokVideoID
	}
	
	if errorMsg != nil {
		update["error_message"] = *errorMsg
	}
	
	_, err := s.request("PATCH", fmt.Sprintf("scheduled_posts?id=eq.%s", postID), update)
	return err
}

// File cleanup operations
func (s *SupabaseREST) GetFilesToCleanup() ([]FileCleanupInfo, error) {
	// Get files from posted clips
	resp, err := s.request("GET", "clips?select=file_path,subtitle_path,video_id&scheduled_posts!inner(status)&scheduled_posts.status=eq.posted", nil)
	if err != nil {
		return nil, err
	}
	
	var clips []struct {
		FilePath     *string `json:"file_path"`
		SubtitlePath *string `json:"subtitle_path"`
		VideoID      string  `json:"video_id"`
	}
	
	if err := json.Unmarshal(resp, &clips); err != nil {
		return nil, err
	}
	
	var files []FileCleanupInfo
	for _, clip := range clips {
		if clip.FilePath != nil && *clip.FilePath != "" {
			files = append(files, FileCleanupInfo{
				FilePath: *clip.FilePath,
				FileType: "clip",
				VideoID:  clip.VideoID,
			})
		}
		if clip.SubtitlePath != nil && *clip.SubtitlePath != "" {
			files = append(files, FileCleanupInfo{
				FilePath: *clip.SubtitlePath,
				FileType: "subtitle",
				VideoID:  clip.VideoID,
			})
		}
	}
	
	return files, nil
}

func (s *SupabaseREST) MarkFilesAsDeleted(videoID string) error {
	// Clear file paths
	update := map[string]interface{}{
		"file_path":     nil,
		"subtitle_path": nil,
	}
	
	_, err := s.request("PATCH", fmt.Sprintf("clips?video_id=eq.%s", videoID), update)
	return err
}