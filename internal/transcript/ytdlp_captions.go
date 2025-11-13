package transcript

import (
	"fmt"
	"strings"
)

type Caption struct {
	Text      string  `json:"text"`
	StartTime float64 `json:"start_time"`
	Duration  float64 `json:"duration"`
}

type VideoTranscript struct {
	VideoID  string    `json:"video_id"`
	Language string    `json:"language"`
	Captions []Caption `json:"captions"`
}

// DEPRECATED: Legacy YouTube caption extractor
// This entire struct is deprecated. Use WhisperClient.ProcessVideoSegment instead.
// Kept only for backward compatibility - will be removed in future versions.

type YtDlpExtractor struct{}

// Deprecated: Use WhisperClient instead
func NewYtDlpExtractor() *YtDlpExtractor {
	return &YtDlpExtractor{}
}

// Deprecated: Use WhisperClient.ProcessVideoSegment instead
func (ye *YtDlpExtractor) ExtractCaptions(videoURL string) (*VideoTranscript, error) {
	videoID := extractVideoIDFromURL(videoURL)
	if videoID == "" {
		return nil, fmt.Errorf("invalid YouTube URL")
	}

	return &VideoTranscript{
		VideoID:  videoID,
		Language: "auto",
		Captions: []Caption{},
	}, nil
}

func extractVideoIDFromURL(url string) string {
	if strings.Contains(url, "youtube.com/watch?v=") {
		parts := strings.Split(url, "v=")
		if len(parts) > 1 {
			id := strings.Split(parts[1], "&")[0]
			return id
		}
	} else if strings.Contains(url, "youtu.be/") {
		parts := strings.Split(url, "youtu.be/")
		if len(parts) > 1 {
			id := strings.Split(parts[1], "?")[0]
			return id
		}
	}
	return ""
}