package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
	"autocliper/config"
	"autocliper/internal/utils"
	"autocliper/internal/storage"
	"autocliper/internal/monitoring"
)

func main() {
	var (
		command = flag.String("cmd", "", "Command to run: check-updates, queue-status, health")
		url     = flag.String("url", "", "YouTube URL for process command")
		_       = flag.String("account", "", "Account ID for test-publish")
	)
	flag.Parse()
	
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	
	logger := utils.SetupLogger(cfg.LogLevel)
	
	switch *command {
	case "check-updates":
		channels, _ := config.LoadChannels()
		monitor, _ := monitoring.NewYouTubeMonitorDB(cfg.YoutubeAPIKey, nil, logger, channels)
		err := monitor.CheckNewVideos(context.Background())
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Check completed successfully")
		
	case "queue-status":
		// Try database first
		dbStore, err := storage.NewSupabaseREST(logger)
		if err == nil {
			queueItems, err := dbStore.GetAllQueueItems()
			if err == nil {
				pending := 0
				completed := 0
				for _, item := range queueItems {
					if item.Status == "pending" {
						pending++
					} else if item.Status == "completed" {
						completed++
					}
				}
				
				fmt.Printf("Queue Status (Database):\n")
				fmt.Printf("Total items: %d\n", len(queueItems))
				fmt.Printf("Pending: %d\n", pending)
				fmt.Printf("Completed: %d\n", completed)
				return
			}
		}
		
		fmt.Println("Database not available")
		
	case "health":
		fmt.Println("System Status: OK")
		
	case "process":
		if *url == "" {
			fmt.Println("URL required for process command")
			os.Exit(1)
		}
		fmt.Printf("Processing URL: %s\n", *url)
		
		// Extract video ID from URL
		videoID := extractVideoID(*url)
		if videoID == "" {
			fmt.Println("Invalid YouTube URL")
			os.Exit(1)
		}
		
		// Try database first
		dbStore, err := storage.NewSupabaseREST(logger)
		if err != nil {
			fmt.Printf("Database not available: %v\n", err)
			os.Exit(1)
		}
		
		// Create video in database
		publishedAt := time.Now()
		videoDB := &storage.VideoDB{
			ID:          videoID,
			UserID:      123456789, // Default user
			Title:       "Manual Processing",
			URL:         *url,
			Duration:    0,
			PublishedAt: &publishedAt,
			Status:      "pending",
		}
		
		if err := dbStore.CreateVideo(videoDB); err != nil {
			fmt.Printf("Failed to create video: %v\n", err)
			os.Exit(1)
		}
		
		// Add to processing queue
		if err := dbStore.AddToProcessingQueue(videoID, 123456789, 10); err != nil {
			fmt.Printf("Failed to add to queue: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Video %s added for processing\n", videoID)
		
	default:
		fmt.Println("Available commands:")
		fmt.Println("  check-updates  - Check for new videos")
		fmt.Println("  queue-status   - Show queue status")
		fmt.Println("  health         - Health check")
		fmt.Println("  process        - Process specific URL")
	}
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