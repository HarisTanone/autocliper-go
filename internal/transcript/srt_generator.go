package transcript

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type SRTGenerator struct{}

func NewSRTGenerator() *SRTGenerator {
	return &SRTGenerator{}
}

func (sg *SRTGenerator) GenerateSRT(transcript *VideoTranscript, startTime, endTime float64, outputPath string) error {
	fmt.Printf("SRT Generator: Processing %d captions for time range %.2f-%.2f\n", len(transcript.Captions), startTime, endTime)
	var srtContent strings.Builder
	counter := 1

	matched := 0
	for i, caption := range transcript.Captions {
		captionEnd := caption.StartTime + caption.Duration
		
		// Debug first few captions
		if i < 3 {
			fmt.Printf("SRT Debug: Caption %d: %.2f-%.2f: %s\n", i, caption.StartTime, captionEnd, caption.Text[:min(50, len(caption.Text))])
		}
		
		// Check if caption overlaps with segment time range
		if caption.StartTime <= endTime && captionEnd >= startTime {
			matched++
			// Adjust times relative to segment start (no buffer needed)
			adjustedStart := caption.StartTime - startTime
			adjustedEnd := captionEnd - startTime
			
			// Ensure times are within reasonable bounds
			if adjustedStart < 0 {
				adjustedStart = 0
			}
			if adjustedEnd > (endTime - startTime) {
				adjustedEnd = endTime - startTime
			}
			
			// Skip if duration becomes invalid
			if adjustedEnd <= adjustedStart {
				continue
			}
			
			// Format SRT entry
			srtContent.WriteString(fmt.Sprintf("%d\n", counter))
			srtContent.WriteString(fmt.Sprintf("%s --> %s\n", 
				sg.formatSRTTime(adjustedStart), 
				sg.formatSRTTime(adjustedEnd)))
			srtContent.WriteString(fmt.Sprintf("%s\n\n", caption.Text))
			
			counter++
		}
	}

	// Create directory if not exists
	dir := filepath.Dir(outputPath)
	os.MkdirAll(dir, 0755)

	// Write SRT file
	srtText := srtContent.String()
	fmt.Printf("SRT Generator: Generated %d characters, %d entries, %d matched captions\n", len(srtText), counter-1, matched)
	return os.WriteFile(outputPath, []byte(srtText), 0644)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (sg *SRTGenerator) formatSRTTime(seconds float64) string {
	hours := int(seconds / 3600)
	minutes := int((seconds - float64(hours*3600)) / 60)
	secs := int(seconds - float64(hours*3600) - float64(minutes*60))
	millis := int((seconds - float64(int(seconds))) * 1000)
	
	return fmt.Sprintf("%02d:%02d:%02d,%03d", hours, minutes, secs, millis)
}