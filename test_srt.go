package main

import (
	"encoding/json"
	"fmt"
	"os"
	"autocliper/internal/transcript"
)

func main() {
	// Load transcript
	transcriptFile := "./data/transcripts/transcript__4ZZs3y8x60.json"
	data, err := os.ReadFile(transcriptFile)
	if err != nil {
		fmt.Printf("Error reading transcript: %v\n", err)
		return
	}

	var videoTranscript transcript.VideoTranscript
	err = json.Unmarshal(data, &videoTranscript)
	if err != nil {
		fmt.Printf("Error parsing transcript: %v\n", err)
		return
	}

	fmt.Printf("Loaded transcript with %d captions\n", len(videoTranscript.Captions))
	
	// Show first few captions
	for i, caption := range videoTranscript.Captions {
		if i >= 5 {
			break
		}
		fmt.Printf("Caption %d: %.2fs - %.2fs: %s\n", i+1, caption.StartTime, caption.StartTime+caption.Duration, caption.Text)
	}

	// Test SRT generation for first 60 seconds
	srtGen := transcript.NewSRTGenerator()
	err = srtGen.GenerateSRT(&videoTranscript, 0, 60, "./test_subtitle.srt")
	if err != nil {
		fmt.Printf("SRT generation failed: %v\n", err)
		return
	}

	// Check result
	srtData, err := os.ReadFile("./test_subtitle.srt")
	if err != nil {
		fmt.Printf("Error reading SRT: %v\n", err)
		return
	}

	fmt.Printf("Generated SRT (%d bytes):\n%s\n", len(srtData), string(srtData))
}