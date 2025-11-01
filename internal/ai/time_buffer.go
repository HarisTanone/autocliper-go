package ai

import (
	"fmt"
	"strconv"
	"strings"
)

func (gc *GeminiClient) addBufferToTime(timeStr string, bufferSeconds int) string {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 3 {
		return timeStr
	}
	
	hours, _ := strconv.Atoi(parts[0])
	minutes, _ := strconv.Atoi(parts[1])
	seconds, _ := strconv.Atoi(parts[2])
	
	totalSeconds := hours*3600 + minutes*60 + seconds + bufferSeconds
	
	// Ensure we don't go negative
	if totalSeconds < 0 {
		totalSeconds = 0
	}
	
	newHours := totalSeconds / 3600
	newMinutes := (totalSeconds % 3600) / 60
	newSecs := totalSeconds % 60
	
	return fmt.Sprintf("%02d:%02d:%02d", newHours, newMinutes, newSecs)
}