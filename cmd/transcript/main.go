package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"autocliper/internal/transcript"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	var url string
	flag.StringVar(&url, "url", "", "YouTube URL to extract captions from")
	flag.Parse()

	if url == "" {
		fmt.Println("Usage: go run cmd/transcript/main.go -url YOUTUBE_URL")
		fmt.Println("Example: go run cmd/transcript/main.go -url https://youtube.com/watch?v=dQw4w9WgXcQ")
		os.Exit(1)
	}

	// Extract video ID from URL
	videoID := extractVideoID(url)
	if videoID == "" {
		fmt.Println("Invalid YouTube URL")
		os.Exit(1)
	}

	// Create yt-dlp caption extractor
	extractor := transcript.NewYtDlpExtractor()

	// Extract captions
	fmt.Printf("Extracting captions for URL: %s\n", url)
	fmt.Printf("Video ID: %s\n", videoID)
	transcript, err := extractor.ExtractCaptions(url)
	if err != nil {
		log.Fatalf("Failed to extract captions: %v", err)
	}

	// Display results
	fmt.Printf("\nVideo ID: %s\n", transcript.VideoID)
	fmt.Printf("Language: %s\n", transcript.Language)
	fmt.Printf("Total captions: %d\n\n", len(transcript.Captions))

	// Show first 10 captions
	for i, caption := range transcript.Captions {
		if i >= 10 {
			fmt.Printf("... and %d more captions\n", len(transcript.Captions)-10)
			break
		}
		fmt.Printf("[%.2fs - %.2fs] %s\n", 
			caption.StartTime, 
			caption.StartTime+caption.Duration, 
			caption.Text)
	}

	// Test time range extraction
	if len(transcript.Captions) > 0 {
		fmt.Printf("\nTesting time range extraction (0-30 seconds):\n")
		rangeText := extractor.GetCaptionForTimeRange(transcript, 0, 30)
		fmt.Printf("Text: %s\n", rangeText)
	}

	fmt.Printf("\nTranscript saved to: ./data/transcripts/transcript_%s.json\n", videoID)
}

func extractVideoID(url string) string {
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