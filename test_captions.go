package main

import (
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

	// Test URL (replace with actual YouTube URL)
	url := "https://youtube.com/watch?v=dQw4w9WgXcQ" // Rick Roll for testing
	if len(os.Args) > 1 {
		url = os.Args[1]
	}

	// Extract video ID from URL
	videoID := extractVideoID(url)
	if videoID == "" {
		fmt.Printf("Invalid YouTube URL: %s\n", url)
		os.Exit(1)
	}

	fmt.Printf("Testing caption extraction for URL: %s\n", url)
	fmt.Printf("Video ID: %s\n", videoID)

	// Create yt-dlp caption extractor
	extractor := transcript.NewYtDlpExtractor()

	// Extract captions
	transcript, err := extractor.ExtractCaptions(url)
	if err != nil {
		log.Fatalf("Failed to extract captions: %v", err)
	}

	fmt.Printf("✅ Successfully extracted captions!\n")
	fmt.Printf("Language: %s\n", transcript.Language)
	fmt.Printf("Total captions: %d\n", len(transcript.Captions))

	// Test time range extraction
	if len(transcript.Captions) > 0 {
		fmt.Printf("\n📝 Sample captions (first 5):\n")
		for i, caption := range transcript.Captions {
			if i >= 5 {
				break
			}
			fmt.Printf("[%.1fs] %s\n", caption.StartTime, caption.Text)
		}

		// Test time range
		fmt.Printf("\n🎯 Testing time range extraction (0-30s):\n")
		rangeText := extractor.GetCaptionForTimeRange(transcript, 0, 30)
		fmt.Printf("Text: %s\n", rangeText)
	}

	fmt.Printf("\n💾 Transcript saved to: ./data/transcripts/transcript_%s.json\n", videoID)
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