package ai

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"autocliper/internal/storage"
)

type IndonesianResponse struct {
	KlipPotensial []IndonesianClip `json:"klip_potensial"`
}

type IndonesianClip struct {
	NomorKlip int    `json:"nomor_klip"`
	Judul     string `json:"judul"`
	Isi       string `json:"isi"`
	Mulai     string `json:"mulai"`
	Selesai   string `json:"selesai"`
}

func (gc *GeminiClient) parseIndonesianResponse(response, videoID, videoURL string) (*storage.Analysis, error) {
	var indonesianResp IndonesianResponse
	if err := json.Unmarshal([]byte(response), &indonesianResp); err != nil {
		return nil, fmt.Errorf("failed to parse Indonesian response: %w", err)
	}

	analysis := &storage.Analysis{
		VideoID:    videoID,
		Title:      "Video Analysis",
		AnalyzedAt: time.Now(),
		Segments:   make([]storage.Segment, 0),
	}

	for _, clip := range indonesianResp.KlipPotensial {
		duration := gc.calculateDuration(clip.Mulai, clip.Selesai)
		
		// Add 3 second buffer to avoid black screen
		adjustedStart := gc.addBufferToTime(clip.Mulai, 3)
		
		segment := storage.Segment{
			ID:               clip.NomorKlip,
			StartTime:        adjustedStart,
			EndTime:          clip.Selesai,
			Duration:         duration,
			Score:            8.5, // Default score
			Reason:           clip.Judul + " - " + clip.Isi,
			SuggestedCaption: gc.generateCaptionFromTitle(clip.Judul),
			HasFace:          true,
			FacePosition:     "center",
			Topic:            "viral",
		}

		analysis.Segments = append(analysis.Segments, segment)
	}

	return analysis, nil
}

func (gc *GeminiClient) calculateDuration(start, end string) int {
	startSec := gc.timeToSeconds(start)
	endSec := gc.timeToSeconds(end)
	duration := endSec - startSec
	// Ensure minimum 60 seconds, maximum 300 seconds (5 minutes)
	if duration < 60 {
		duration = 60
	} else if duration > 300 {
		duration = 300
	}
	return duration
}

func (gc *GeminiClient) timeToSeconds(timeStr string) int {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 3 {
		return 0
	}
	
	hours, _ := strconv.Atoi(parts[0])
	minutes, _ := strconv.Atoi(parts[1])
	seconds, _ := strconv.Atoi(parts[2])
	
	return hours*3600 + minutes*60 + seconds
}

func (gc *GeminiClient) generateCaptionFromTitle(title string) string {
	return fmt.Sprintf("%s 🔥 #Viral #TikTok #Trending", title)
}

func (gc *GeminiClient) canProcessToday() bool {
	today := time.Now().Format("2006-01-02")
	lastProcessed := gc.lastProcessed.Format("2006-01-02")
	return today != lastProcessed
}

func (gc *GeminiClient) markProcessedToday() {
	gc.lastProcessed = time.Now()
}