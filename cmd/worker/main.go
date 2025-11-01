package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	"autocliper/config"
	"autocliper/internal/utils"
	"autocliper/internal/storage"
	"autocliper/internal/monitoring"
	"autocliper/internal/download"
	"autocliper/internal/ai"
	"autocliper/internal/processing"
	"autocliper/internal/publishing"
	"autocliper/pkg/ffmpeg"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	
	logger := utils.SetupLogger(cfg.LogLevel)
	store := storage.NewFileStore(logger)
	
	// Initialize services
	_ = download.NewDownloader(logger, cfg.TempDir)
	_ = ai.NewGeminiClient(cfg.GeminiAPIKey, "gemini-1.5-pro", "gemini-1.5-flash", logger)
	processor := ffmpeg.NewProcessor(logger)
	workerPool := processing.NewWorkerPool(cfg.MaxWorkers, logger, processor)
	queue := publishing.NewQueue(store, logger)
	tiktokClient := publishing.NewTikTokClient(cfg.TikTokClientKey, cfg.TikTokClientSecret, logger)
	
	channels, _ := config.LoadChannels()
	accounts, _ := config.LoadAccounts()
	
	monitor, _ := monitoring.NewYouTubeMonitor(cfg.YoutubeAPIKey, store, logger, channels)
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// Start worker pool
	workerPool.Start(ctx)
	defer workerPool.Stop()
	
	// Start monitoring ticker
	ticker := time.NewTicker(time.Duration(cfg.CheckIntervalMinutes) * time.Minute)
	defer ticker.Stop()
	
	// Start publishing ticker
	publishTicker := time.NewTicker(1 * time.Minute)
	defer publishTicker.Stop()
	
	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	
	logger.Info("worker started")
	
	// Process pending videos on startup
	go processPendingVideos(ctx, store, logger)
	
	for {
		select {
		case <-ticker.C:
			monitor.CheckNewVideos(ctx)
			// Process any new pending videos
			go processPendingVideos(ctx, store, logger)
			
		case <-publishTicker.C:
			if item := queue.GetNext(); item != nil {
				go func(item *storage.QueueItem) {
					// Find account
					var account storage.Account
					for _, acc := range accounts {
						if acc.ID == item.AccountID {
							account = acc
							break
						}
					}
					
					err := tiktokClient.PublishVideo(ctx, account, item.ClipPath, item.Caption)
					if err != nil {
						queue.Fail(item.ID, item.RetryCount+1)
						logger.Error("publish failed", 
							slog.String("item_id", item.ID),
							slog.String("error", err.Error()))
					} else {
						queue.Complete(item.ID)
						// Cleanup file
						os.Remove(item.ClipPath)
					}
				}(item)
			}
			
		case result := <-workerPool.Results():
			logger.Info("processing completed",
				slog.String("video_id", result.VideoID),
				slog.Int("clips", len(result.Clips)))
			
		case <-sigChan:
			logger.Info("shutdown signal received")
			return
			
		case <-ctx.Done():
			return
		}
	}
}

func processPendingVideos(ctx context.Context, store *storage.FileStore, logger *slog.Logger) {
	var data struct {
		Videos []storage.Video `json:"videos"`
	}
	
	if err := store.ReadJSON("data/videos.json", &data); err != nil {
		logger.Error("failed to read videos", slog.String("error", err.Error()))
		return
	}
	
	for i, video := range data.Videos {
		if video.Status == "pending" && !video.Processed {
			logger.Info("processing pending video",
				slog.String("video_id", video.ID),
				slog.String("title", video.Title))
			
			// Update status to processing
			data.Videos[i].Status = "processing"
			store.WriteJSON("data/videos.json", data)
			
			// Actual AI processing with retry
			geminiClient := ai.NewGeminiClient(
				os.Getenv("GEMINI_API_KEY"),
				os.Getenv("GEMINI_MODEL_ANALYSIS"),
				os.Getenv("GEMINI_MODEL_CAPTION"),
				logger)
			
			analyzer := ai.NewAnalyzer(geminiClient, store, logger)
			analysis, err := analyzer.AnalyzeVideo(ctx, video)
			if err != nil {
				logger.Warn("analysis failed, waiting before retry", 
					slog.String("video_id", video.ID),
					slog.String("error", err.Error()))
				
				// Wait 2 minutes before retry (Gemini overload)
				time.Sleep(2 * time.Minute)
				
				// Reset status to pending for retry
				data.Videos[i].Status = "pending"
				store.WriteJSON("data/videos.json", data)
				return
			}
			
			logger.Info("video processing completed",
				slog.String("video_id", video.ID),
				slog.Int("segments", len(analysis.Segments)))
			
			// Update to completed
			data.Videos[i].Status = "completed"
			data.Videos[i].Processed = true
			store.WriteJSON("data/videos.json", data)
			
			break // Process one video at a time
		}
	}
}