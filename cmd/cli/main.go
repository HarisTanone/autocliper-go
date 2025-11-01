package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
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
	store := storage.NewFileStore(logger)
	
	switch *command {
	case "check-updates":
		channels, _ := config.LoadChannels()
		monitor, _ := monitoring.NewYouTubeMonitor(cfg.YoutubeAPIKey, store, logger, channels)
		err := monitor.CheckNewVideos(context.Background())
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Check completed successfully")
		
	case "queue-status":
		var data struct {
			Queue []storage.QueueItem `json:"queue"`
		}
		store.ReadJSON("data/posting_queue.json", &data)
		
		pending := 0
		for _, item := range data.Queue {
			if item.Status == "pending" {
				pending++
			}
		}
		
		fmt.Printf("Queue Status:\n")
		fmt.Printf("Total items: %d\n", len(data.Queue))
		fmt.Printf("Pending: %d\n", pending)
		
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
		
		// Create video entry and process
		video := storage.Video{
			ID:     videoID,
			Title:  "Manual Processing",
			URL:    *url,
			Status: "pending",
		}
		
		// Add to videos.json
		var data struct {
			Videos []storage.Video `json:"videos"`
		}
		store.ReadJSON("data/videos.json", &data)
		data.Videos = append(data.Videos, video)
		store.WriteJSON("data/videos.json", data)
		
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