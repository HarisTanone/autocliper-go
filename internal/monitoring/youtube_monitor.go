package monitoring

import (
	"context"
	"log/slog"
	"time"
	"autocliper/internal/storage"
	"google.golang.org/api/youtube/v3"
	"google.golang.org/api/option"
)

type YouTubeMonitor struct {
	service  *youtube.Service
	store    *storage.FileStore
	logger   *slog.Logger
	channels []storage.Channel
}

func NewYouTubeMonitor(apiKey string, store *storage.FileStore, logger *slog.Logger, channels []storage.Channel) (*YouTubeMonitor, error) {
	service, err := youtube.NewService(context.Background(), option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}
	
	return &YouTubeMonitor{
		service:  service,
		store:    store,
		logger:   logger,
		channels: channels,
	}, nil
}

func (ym *YouTubeMonitor) CheckNewVideos(ctx context.Context) error {
	for _, channel := range ym.channels {
		if !channel.Enabled {
			continue
		}
		
		videos, err := ym.getLatestVideos(ctx, channel.YoutubeID)
		if err != nil {
			ym.logger.Error("failed to get videos", 
				slog.String("channel", channel.ID),
				slog.String("error", err.Error()))
			continue
		}
		
		for _, video := range videos {
			if ym.isNewVideo(video.ID) && ym.shouldProcessVideo(video, channel) {
				ym.saveVideo(video, channel.ID)
				ym.logger.Info("optimal video found",
					slog.String("video_id", video.ID),
					slog.String("title", video.Title),
					slog.Int("duration", video.Duration))
			}
		}
	}
	return nil
}

func (ym *YouTubeMonitor) getLatestVideos(ctx context.Context, channelID string) ([]storage.Video, error) {
	call := ym.service.Search.List([]string{"snippet"}).
		ChannelId(channelID).
		Order("date").
		MaxResults(10).
		Type("video")
	
	response, err := call.Do()
	if err != nil {
		return nil, err
	}
	
	// Get video IDs for details call
	var videoIDs []string
	for _, item := range response.Items {
		videoIDs = append(videoIDs, item.Id.VideoId)
	}
	
	if len(videoIDs) == 0 {
		return []storage.Video{}, nil
	}
	
	// Get video details including duration
	detailsCall := ym.service.Videos.List([]string{"snippet", "contentDetails"}).
		Id(videoIDs...)
	
	detailsResponse, err := detailsCall.Do()
	if err != nil {
		return nil, err
	}
	
	var videos []storage.Video
	for _, item := range detailsResponse.Items {
		publishedAt, _ := time.Parse(time.RFC3339, item.Snippet.PublishedAt)
		duration := ym.parseDuration(item.ContentDetails.Duration)
		
		videos = append(videos, storage.Video{
			ID:          item.Id,
			Title:       item.Snippet.Title,
			URL:         "https://youtube.com/watch?v=" + item.Id,
			Duration:    duration,
			PublishedAt: publishedAt,
			Status:      "pending",
		})
	}
	
	return videos, nil
}

func (ym *YouTubeMonitor) isNewVideo(videoID string) bool {
	var videos struct {
		Videos []storage.Video `json:"videos"`
	}
	ym.store.ReadJSON("data/videos.json", &videos)
	
	for _, v := range videos.Videos {
		if v.ID == videoID {
			return false
		}
	}
	return true
}

func (ym *YouTubeMonitor) isValidDuration(duration int, channel storage.Channel) bool {
	return duration >= channel.MinDuration && duration <= channel.MaxDuration
}

func (ym *YouTubeMonitor) parseDuration(duration string) int {
	// Parse ISO 8601 duration (PT1H15M33S or PT15M33S) to seconds
	if duration == "" || len(duration) < 3 {
		return 0
	}
	
	if duration[:2] != "PT" {
		return 0
	}
	
	duration = duration[2:] // Remove PT
	var hours, minutes, seconds int
	
	// Parse hours
	if hIdx := findIndex(duration, 'H'); hIdx != -1 {
		if hIdx > 0 {
			hours = parseInt(duration[:hIdx])
		}
		duration = duration[hIdx+1:]
	}
	
	// Parse minutes
	if mIdx := findIndex(duration, 'M'); mIdx != -1 {
		if mIdx > 0 {
			minutes = parseInt(duration[:mIdx])
		}
		duration = duration[mIdx+1:]
	}
	
	// Parse seconds
	if sIdx := findIndex(duration, 'S'); sIdx != -1 {
		if sIdx > 0 {
			seconds = parseInt(duration[:sIdx])
		}
	}
	
	return hours*3600 + minutes*60 + seconds
}

func findIndex(s string, c rune) int {
	for i, r := range s {
		if r == c {
			return i
		}
	}
	return -1
}

func parseInt(s string) int {
	var result int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			result = result*10 + int(c-'0')
		}
	}
	return result
}

func (ym *YouTubeMonitor) shouldProcessVideo(video storage.Video, channel storage.Channel) bool {
	// Check duration
	if video.Duration < channel.MinDuration || video.Duration > channel.MaxDuration {
		return false
	}
	
	// Check if recent (within 7 days)
	if time.Since(video.PublishedAt) > 7*24*time.Hour {
		return false
	}
	
	return true
}

func (ym *YouTubeMonitor) saveVideo(video storage.Video, channelID string) {
	video.ChannelID = channelID
	
	// Read existing videos
	var data struct {
		Videos []storage.Video `json:"videos"`
	}
	ym.store.ReadJSON("data/videos.json", &data)
	
	// Append new video
	data.Videos = append(data.Videos, video)
	
	// Write back
	ym.store.WriteJSON("data/videos.json", data)
}