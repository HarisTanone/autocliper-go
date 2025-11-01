package monitoring

import (
	"log/slog"
	"autocliper/internal/storage"
)

type VideoFilter struct {
	logger *slog.Logger
}

func NewVideoFilter(logger *slog.Logger) *VideoFilter {
	return &VideoFilter{logger: logger}
}

func (vf *VideoFilter) ShouldProcessVideo(video storage.Video, channel storage.Channel) bool {
	// Check duration
	if video.Duration < channel.MinDuration || video.Duration > channel.MaxDuration {
		vf.logger.Debug("video duration out of range",
			slog.String("video_id", video.ID),
			slog.Int("duration", video.Duration),
			slog.Int("min", channel.MinDuration),
			slog.Int("max", channel.MaxDuration))
		return false
	}
	
	// Prefer videos in optimal range (5-15 minutes)
	if video.Duration >= 300 && video.Duration <= 900 {
		vf.logger.Info("optimal duration video found",
			slog.String("video_id", video.ID),
			slog.Int("duration", video.Duration))
		return true
	}
	
	return true
}

func (vf *VideoFilter) CanProcessWithGemini(video storage.Video) bool {
	// Check if we're within daily limits (simplified check)
	// In production, this would check actual API usage
	return true
}