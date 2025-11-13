package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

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

	fmt.Printf("Note: This tool now uses Whisper AI for transcription.\n")
	fmt.Printf("For full video processing with Whisper transcription, use:\n")
	fmt.Printf("  curl -X POST http://localhost:8080/api/process -H \"Content-Type: application/json\" -d '{\"url\": \"%s\"}'\n", url)
	fmt.Printf("\nOr start the worker and add video to queue:\n")
	fmt.Printf("  make worker\n")
	fmt.Printf("\nWhisper transcription happens per video segment during processing.\n")
	fmt.Printf("Video ID: %s\n", videoID)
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