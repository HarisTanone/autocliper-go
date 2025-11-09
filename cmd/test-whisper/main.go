package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"autocliper/internal/transcript"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run cmd/test-whisper/main.go <video_path>")
		os.Exit(1)
	}

	videoPath := os.Args[1]
	
	// Create Whisper client
	whisperClient := transcript.NewWhisperClient()
	
	// Test processing a 10-second segment
	fmt.Printf("Testing Whisper transcription on: %s\n", videoPath)
	fmt.Println("Processing 10-second segment (0-10 seconds)...")
	
	ctx := context.Background()
	transcript, err := whisperClient.ProcessVideoSegment(ctx, videoPath, "test", 0, 10)
	if err != nil {
		log.Fatalf("Whisper processing failed: %v", err)
	}
	
	fmt.Printf("✅ Transcription successful!\n")
	fmt.Printf("Language: %s\n", transcript.Language)
	fmt.Printf("Found %d captions:\n", len(transcript.Captions))
	
	for i, caption := range transcript.Captions {
		fmt.Printf("  %d. [%.2f-%.2f] %s\n", i+1, caption.StartTime, caption.StartTime+caption.Duration, caption.Text)
	}
	
	// Test VTT generation
	fmt.Println("\nGenerating VTT format:")
	vttContent := whisperClient.GetVTTForTimeRange(transcript, 0, 10)
	fmt.Println(vttContent)
}