package transcript

import (
	"context"

	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type WhisperSegment struct {
	ID    int     `json:"id"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

type WhisperResult struct {
	Segments []WhisperSegment `json:"segments"`
}

type WhisperClient struct {
	whisperPath string
	modelPath   string
}

func NewWhisperClient() *WhisperClient {
	return &WhisperClient{
		whisperPath: "whisper.cpp/build/bin/whisper-cli",
		modelPath:   "whisper.cpp/models/ggml-medium.bin",
	}
}

func (w *WhisperClient) ExtractCaptions(videoURL string) (*VideoTranscript, error) {
	videoID := extractVideoIDFromURL(videoURL)
	if videoID == "" {
		return nil, fmt.Errorf("invalid YouTube URL")
	}

	// This method is not used for segment processing
	// Whisper will be called per segment in ProcessVideoSegment
	return &VideoTranscript{
		VideoID:  videoID,
		Language: "auto",
		Captions: []Caption{},
	}, nil
}

func (w *WhisperClient) ProcessVideoSegment(ctx context.Context, videoPath, videoID string, startTime, endTime float64) (*VideoTranscript, error) {
	tempDir := "./data/temp"
	os.MkdirAll(tempDir, 0755)
	
	segmentAudio := filepath.Join(tempDir, fmt.Sprintf("segment_%s_%.0f_%.0f.wav", videoID, startTime, endTime))
	
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", videoPath,
		"-ss", fmt.Sprintf("%.2f", startTime),
		"-to", fmt.Sprintf("%.2f", endTime),
		"-vn", "-acodec", "pcm_s16le", "-ar", "16000", "-ac", "1",
		segmentAudio, "-y",
	)
	
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("audio extraction failed: %w, output: %s", err, string(output))
	}
	defer os.Remove(segmentAudio)
	
	// Use SRT output which is more reliable
	srtPath := strings.TrimSuffix(segmentAudio, ".wav") + ".srt"
	
	cmd = exec.CommandContext(ctx, w.whisperPath,
		"-m", w.modelPath,
		"-f", segmentAudio,
		"--output-srt",
		"--output-file", strings.TrimSuffix(srtPath, ".srt"),
		"--language", "auto",
	)
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("whisper failed: %w, output: %s", err, string(output))
	}
	defer os.Remove(srtPath)
	
	// Parse SRT file
	result, err := w.parseSRTFile(srtPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SRT: %w", err)
	}
	
	var captions []Caption
	for _, segment := range result {
		captions = append(captions, Caption{
			Text:      strings.TrimSpace(segment.Text),
			StartTime: segment.Start,
			Duration:  segment.End - segment.Start,
		})
	}
	
	return &VideoTranscript{
		VideoID:  videoID,
		Language: "auto",
		Captions: captions,
	}, nil
}

func (w *WhisperClient) GetCaptionForTimeRange(transcript *VideoTranscript, startTime, endTime float64) string {
	var texts []string
	
	for _, caption := range transcript.Captions {
		captionEnd := caption.StartTime + caption.Duration
		if caption.StartTime <= endTime && captionEnd >= startTime {
			texts = append(texts, caption.Text)
		}
	}
	
	return strings.Join(texts, " ")
}

func (w *WhisperClient) GetVTTForTimeRange(transcript *VideoTranscript, startTime, endTime float64) string {
	var vttBuilder strings.Builder
	vttBuilder.WriteString("WEBVTT\n\n")
	
	for i, caption := range transcript.Captions {
		captionEnd := caption.StartTime + caption.Duration
		
		if caption.StartTime <= endTime && captionEnd >= startTime {
			adjustedStart := caption.StartTime
			adjustedEnd := captionEnd
			
			if adjustedStart < 0 {
				adjustedStart = 0
			}
			
			startVTT := w.formatVTTTime(adjustedStart)
			endVTT := w.formatVTTTime(adjustedEnd)
			
			// Split text into words for better timing
			words := strings.Fields(caption.Text)
			if len(words) > 0 {
				wordDuration := caption.Duration / float64(len(words))
				
				for j, word := range words {
					wordStart := adjustedStart + (float64(j) * wordDuration)
					wordEnd := wordStart + wordDuration
					
					wordStartVTT := w.formatVTTTime(wordStart)
					wordEndVTT := w.formatVTTTime(wordEnd)
					
					vttBuilder.WriteString(fmt.Sprintf("%d\n", i*100+j+1))
					vttBuilder.WriteString(fmt.Sprintf("%s --> %s\n", wordStartVTT, wordEndVTT))
					vttBuilder.WriteString(fmt.Sprintf("%s\n\n", word))
				}
			} else {
				vttBuilder.WriteString(fmt.Sprintf("%d\n", i+1))
				vttBuilder.WriteString(fmt.Sprintf("%s --> %s\n", startVTT, endVTT))
				vttBuilder.WriteString(fmt.Sprintf("%s\n\n", caption.Text))
			}
		}
	}
	
	return vttBuilder.String()
}

func (w *WhisperClient) formatVTTTime(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	milliseconds := int((seconds - float64(int(seconds))) * 1000)
	
	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, minutes, secs, milliseconds)
}

func (w *WhisperClient) parseSRTFile(srtPath string) ([]WhisperSegment, error) {
	data, err := os.ReadFile(srtPath)
	if err != nil {
		return nil, err
	}
	
	var segments []WhisperSegment
	content := string(data)
	blocks := strings.Split(content, "\n\n")
	
	for i, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 3 {
			continue
		}
		
		// Parse timing line (format: 00:00:01,000 --> 00:00:03,000)
		timingLine := lines[1]
		if !strings.Contains(timingLine, " --> ") {
			continue
		}
		
		timeParts := strings.Split(timingLine, " --> ")
		if len(timeParts) != 2 {
			continue
		}
		
		startTime := w.parseSRTTime(strings.TrimSpace(timeParts[0]))
		endTime := w.parseSRTTime(strings.TrimSpace(timeParts[1]))
		
		// Get text (lines 2 onwards)
		text := strings.Join(lines[2:], " ")
		
		segments = append(segments, WhisperSegment{
			ID:    i + 1,
			Start: startTime,
			End:   endTime,
			Text:  text,
		})
	}
	
	return segments, nil
}

func (w *WhisperClient) parseSRTTime(timeStr string) float64 {
	// Parse SRT time format: 00:00:01,000
	timeStr = strings.Replace(timeStr, ",", ".", 1)
	parts := strings.Split(timeStr, ":")
	if len(parts) != 3 {
		return 0
	}
	
	var hours, minutes float64
	fmt.Sscanf(parts[0], "%f", &hours)
	fmt.Sscanf(parts[1], "%f", &minutes)
	
	seconds := 0.0
	fmt.Sscanf(parts[2], "%f", &seconds)
	
	return hours*3600 + minutes*60 + seconds
}