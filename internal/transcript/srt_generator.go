package transcript

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DEPRECATED: SRTGenerator is no longer used
// Modern subtitle generation uses ASS format in subtitle/modern_subtitle.go
// This file is kept for backward compatibility only

type SRTGenerator struct{}

// Deprecated: Use subtitle.HighlightSubtitleGenerator instead
func NewSRTGenerator() *SRTGenerator {
	return &SRTGenerator{}
}

// Deprecated: Use subtitle.HighlightSubtitleGenerator.GenerateFromVTT instead
func (sg *SRTGenerator) GenerateSRT(transcript *VideoTranscript, startTime, endTime float64, outputPath string) error {
	// Add buffer to capture complete conversations
	bufferTime := 3.0 // 3 seconds buffer
	extendedStart := startTime - bufferTime
	extendedEnd := endTime + bufferTime
	
	fmt.Printf("SRT Generator: Processing %d captions for time range %.2f-%.2f (extended: %.2f-%.2f)\n", 
		len(transcript.Captions), startTime, endTime, extendedStart, extendedEnd)
	var srtContent strings.Builder
	counter := 1

	matched := 0
	for i, caption := range transcript.Captions {
		captionEnd := caption.StartTime + caption.Duration
		
		// Debug first few captions
		if i < 3 {
			fmt.Printf("SRT Debug: Caption %d: %.2f-%.2f: %s\n", i, caption.StartTime, captionEnd, caption.Text[:min(50, len(caption.Text))])
		}
		
		// Check if caption overlaps with extended time range
		if caption.StartTime <= extendedEnd && captionEnd >= extendedStart {
			matched++
			// Adjust times relative to segment start
			adjustedStart := caption.StartTime - startTime
			adjustedEnd := captionEnd - startTime
			
			// Allow negative start times for captions that begin before segment
			if adjustedStart < -bufferTime {
				adjustedStart = -bufferTime
			}
			// Allow end times beyond segment for captions that continue after
			if adjustedEnd > (endTime - startTime + bufferTime) {
				adjustedEnd = endTime - startTime + bufferTime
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