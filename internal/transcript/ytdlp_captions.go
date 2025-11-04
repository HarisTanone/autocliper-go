package transcript

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

type YtDlpExtractor struct{}

func NewYtDlpExtractor() *YtDlpExtractor {
	return &YtDlpExtractor{}
}

func (ye *YtDlpExtractor) ExtractCaptions(videoURL string) (*VideoTranscript, error) {
	videoID := extractVideoIDFromURL(videoURL)
	if videoID == "" {
		return nil, fmt.Errorf("invalid YouTube URL")
	}

	// Create temp directory
	os.MkdirAll("./data/temp", 0755)

	// Try to extract captions using yt-dlp (prioritize Indonesian)
	cmd := exec.Command("yt-dlp", 
		"--write-subs", 
		"--write-auto-subs", 
		"--sub-langs", "id", 
		"--sub-format", "vtt",
		"--skip-download",
		"--output", fmt.Sprintf("./data/temp/%s.%%(ext)s", videoID),
		videoURL)

	output, err := cmd.CombinedOutput()
	// Don't fail on partial success - check if we got any subtitles
	if err != nil {
		fmt.Printf("yt-dlp warning: %s\n", string(output))
	}

	// Look for Indonesian subtitle file first
	subtitleFile := fmt.Sprintf("./data/temp/%s.id.vtt", videoID)
	language := "id"
	
	if _, err := os.Stat(subtitleFile); err != nil {
		// Try English as fallback
		subtitleFile = fmt.Sprintf("./data/temp/%s.en.vtt", videoID)
		language = "en"
		
		if _, err := os.Stat(subtitleFile); err != nil {
			return nil, fmt.Errorf("no subtitles found for video %s", videoID)
		}
	}

	// Parse VTT file
	captions, err := ye.parseVTT(subtitleFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse subtitles: %w", err)
	}

	transcript := &VideoTranscript{
		VideoID:  videoID,
		Language: language,
		Captions: captions,
	}

	// Save transcript
	ye.saveTranscript(videoID, transcript)

	// Cleanup subtitle file
	os.Remove(subtitleFile)

	return transcript, nil
}

func (ye *YtDlpExtractor) parseVTT(filename string) ([]Caption, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var captions []Caption
	lines := strings.Split(string(content), "\n")

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if strings.Contains(line, "-->") {
			timeRange := strings.Split(line, " --> ")
			if len(timeRange) != 2 {
				continue
			}

			startTimeStr := strings.TrimSpace(timeRange[0])
			endTimeStr := strings.TrimSpace(timeRange[1])
			startTime := ye.parseVTTTime(startTimeStr)
			endTime := ye.parseVTTTime(endTimeStr)
			duration := endTime - startTime
			
			// Debug first few entries
			if len(captions) < 3 {
				fmt.Printf("VTT Debug: Entry %d: '%s' -> %.2f, '%s' -> %.2f (duration: %.2f)\n", len(captions), startTimeStr, startTime, endTimeStr, endTime, duration)
			}

			// Get text (next non-empty lines)
			var text strings.Builder
			for j := i + 1; j < len(lines) && strings.TrimSpace(lines[j]) != ""; j++ {
				textLine := strings.TrimSpace(lines[j])
				if textLine != "" {
					// Clean VTT formatting tags
					cleanText := ye.cleanVTTText(textLine)
					if cleanText != "" {
						if text.Len() > 0 {
							text.WriteString(" ")
						}
						text.WriteString(cleanText)
					}
				}
			}

			if text.Len() > 0 {
				captions = append(captions, Caption{
					Text:      text.String(),
					StartTime: startTime,
					Duration:  duration,
				})
			}
		}
	}

	return captions, nil
}

func (ye *YtDlpExtractor) parseVTTTime(timeStr string) float64 {
	// Clean VTT time format: remove align/position attributes
	// Example: "00:00:02.590 align:start position:0%" -> "00:00:02.590"
	timeOnly := strings.Fields(timeStr)[0]
	
	// Parse VTT time format: 00:00:20.000
	parts := strings.Split(timeOnly, ":")
	if len(parts) != 3 {
		return 0
	}

	var hours, minutes float64
	fmt.Sscanf(parts[0], "%f", &hours)
	fmt.Sscanf(parts[1], "%f", &minutes)

	seconds, _ := strconv.ParseFloat(parts[2], 64)

	return hours*3600 + minutes*60 + seconds
}

func (ye *YtDlpExtractor) saveTranscript(videoID string, transcript *VideoTranscript) error {
	transcriptDir := "./data/transcripts"
	os.MkdirAll(transcriptDir, 0755)

	filename := filepath.Join(transcriptDir, fmt.Sprintf("transcript_%s.json", videoID))
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return json.NewEncoder(file).Encode(transcript)
}

func (ye *YtDlpExtractor) GetCaptionForTimeRange(transcript *VideoTranscript, startTime, endTime float64) string {
	var texts []string

	for _, caption := range transcript.Captions {
		captionEnd := caption.StartTime + caption.Duration

		// Check if caption overlaps with time range
		if caption.StartTime <= endTime && captionEnd >= startTime {
			texts = append(texts, caption.Text)
		}
	}

	return strings.Join(texts, " ")
}

// GetVTTForTimeRange generates VTT format content for a specific time range
func (ye *YtDlpExtractor) GetVTTForTimeRange(transcript *VideoTranscript, startTime, endTime float64) string {
	var vttBuilder strings.Builder
	
	// VTT Header
	vttBuilder.WriteString("WEBVTT\n\n")
	
	// Filter captions for time range and adjust timing
	for i, caption := range transcript.Captions {
		captionEnd := caption.StartTime + caption.Duration
		
		// Check if caption overlaps with time range
		if caption.StartTime <= endTime && captionEnd >= startTime {
			// Adjust timing relative to segment start
			adjustedStart := caption.StartTime - startTime
			adjustedEnd := captionEnd - startTime
			
			// Ensure timing is within bounds
			if adjustedStart < 0 {
				adjustedStart = 0
			}
			if adjustedEnd > (endTime - startTime) {
				adjustedEnd = endTime - startTime
			}
			
			// Format VTT timing
			startVTT := ye.formatVTTTime(adjustedStart)
			endVTT := ye.formatVTTTime(adjustedEnd)
			
			// Add VTT entry
			vttBuilder.WriteString(fmt.Sprintf("%d\n", i+1))
			vttBuilder.WriteString(fmt.Sprintf("%s --> %s\n", startVTT, endVTT))
			vttBuilder.WriteString(fmt.Sprintf("%s\n\n", caption.Text))
		}
	}
	
	return vttBuilder.String()
}

// formatVTTTime converts seconds to VTT time format (HH:MM:SS.mmm)
func (ye *YtDlpExtractor) formatVTTTime(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	milliseconds := int((seconds - float64(int(seconds))) * 1000)
	
	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, minutes, secs, milliseconds)
}

func (ye *YtDlpExtractor) cleanVTTText(text string) string {
	// Remove VTT timing tags like <00:00:18.560><c> and </c>
	result := text
	
	// Remove timing tags
	for strings.Contains(result, "<") && strings.Contains(result, ">") {
		start := strings.Index(result, "<")
		end := strings.Index(result[start:], ">") + start + 1
		if end > start {
			result = result[:start] + result[end:]
		} else {
			break
		}
	}
	
	return strings.TrimSpace(result)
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