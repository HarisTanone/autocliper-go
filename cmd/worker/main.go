package main

import (
	"autocliper/config"
	"autocliper/internal/ai"
	"autocliper/internal/download"
	"autocliper/internal/monitoring"
	"autocliper/internal/processing"
	"autocliper/internal/publishing"
	"autocliper/internal/storage"
	"autocliper/internal/transcript"
	"autocliper/internal/utils"
	"autocliper/pkg/ffmpeg"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	fmt.Println("Starting worker...")
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	fmt.Println("Config loaded")
	logger := utils.SetupLogger(cfg.LogLevel)
	store := storage.NewFileStore(logger)
	fmt.Println("Logger and store initialized")

	// Initialize services
	fmt.Println("Initializing services...")
	downloader := download.NewDownloader(logger, cfg.TempDir)
	geminiClient := ai.NewGeminiClient(cfg.GeminiAPIKey, "gemini-2.5-flash", "gemini-2.5-flash", logger)
	analyzer := ai.NewAnalyzer(geminiClient, store, logger)
	captionGen := ai.NewCaptionGenerator(geminiClient, store, logger)
	fmt.Println("Services initialized")

	// Initialize yt-dlp caption extractor
	ytdlpExtractor := transcript.NewYtDlpExtractor()

	// Create processor with config
	processorConfig := &ffmpeg.ProcessorConfig{
		Preset:       cfg.FFmpegPreset,
		CRF:          cfg.FFmpegCRF,
		OutputWidth:  cfg.VideoOutputWidth,
		OutputHeight: cfg.VideoOutputHeight,
		FontName:     cfg.SubtitleFontName,
		FontSize:     cfg.SubtitleFontSize,
		MarginV:      cfg.SubtitleMarginV,
		Outline:      cfg.SubtitleOutline,
	}
	processor := ffmpeg.NewProcessorWithConfig(logger, processorConfig)
	sequentialProcessor := processing.NewSequentialProcessor(
		downloader, analyzer, captionGen, ytdlpExtractor, processor, logger, cfg.DailyVideoLimit)
	queue := publishing.NewQueue(store, logger)
	tiktokClient := publishing.NewTikTokClient(cfg.TikTokClientKey, cfg.TikTokClientSecret, logger)

	fmt.Println("Loading channels and accounts...")
	channels, _ := config.LoadChannels()
	accounts, _ := config.LoadAccounts()

	fmt.Println("Creating YouTube monitor...")
	monitor, _ := monitoring.NewYouTubeMonitor(cfg.YoutubeAPIKey, store, logger, channels)
	fmt.Println("Monitor created")

	fmt.Println("Setting up context...")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fmt.Println("Context ready")

	// Sequential processor is ready

	fmt.Println("Starting tickers...")
	// Start monitoring ticker
	ticker := time.NewTicker(time.Duration(cfg.CheckIntervalMinutes) * time.Minute)
	defer ticker.Stop()

	// Start publishing ticker
	publishTicker := time.NewTicker(1 * time.Minute)
	defer publishTicker.Stop()
	fmt.Println("Tickers started")

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	fmt.Println("Worker starting main loop...")
	logger.Info("worker started")

	// Process pending videos on startup
	fmt.Println("Starting pending video processing...")
	go processPendingVideosSequential(ctx, store, logger, sequentialProcessor)
	fmt.Println("Pending video processing goroutine started")

	for {
		select {
		case <-ticker.C:
			monitor.CheckNewVideos(ctx)
			// Process any new pending videos with sequential processor
			go processPendingVideosSequential(ctx, store, logger, sequentialProcessor)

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

		// Sequential processing doesn't use channels

		case <-sigChan:
			logger.Info("shutdown signal received")
			return

		case <-ctx.Done():
			return
		}
	}
}

func processPendingVideosSequential(ctx context.Context, store *storage.FileStore, logger *slog.Logger, processor *processing.SequentialProcessor) {
	fmt.Println("processPendingVideosSequential: Starting...")
	var data struct {
		Videos []storage.Video `json:"videos"`
	}

	fmt.Println("processPendingVideosSequential: Reading videos.json...")
	if err := store.ReadJSON("data/videos.json", &data); err != nil {
		logger.Error("failed to read videos", slog.String("error", err.Error()))
		fmt.Printf("processPendingVideosSequential: Error reading videos.json: %v\n", err)
		return
	}
	fmt.Printf("processPendingVideosSequential: Found %d videos\n", len(data.Videos))

	for i, video := range data.Videos {
		fmt.Printf("processPendingVideosSequential: Checking video %d: %s (status: %s, processed: %v)\n", i, video.ID, video.Status, video.Processed)
		if video.Status == "pending" {
			fmt.Printf("processPendingVideosSequential: Processing video %s\n", video.ID)
			logger.Info("processing pending video",
				slog.String("video_id", video.ID),
				slog.String("title", video.Title))

			// Update status to processing
			data.Videos[i].Status = "processing"
			store.WriteJSON("data/videos.json", data)

			// Process with sequential processor (includes caption extraction)
			err := processor.ProcessVideo(ctx, video)
			if err != nil {
				logger.Warn("processing failed, waiting before retry",
					slog.String("video_id", video.ID),
					slog.String("error", err.Error()))

				// Wait 2 minutes before retry
				time.Sleep(2 * time.Minute)

				// Reset status to pending for retry
				data.Videos[i].Status = "pending"
				store.WriteJSON("data/videos.json", data)
				return
			}

			logger.Info("video processing completed with captions",
				slog.String("video_id", video.ID))

			// Update to completed
			data.Videos[i].Status = "completed"
			data.Videos[i].Processed = true
			store.WriteJSON("data/videos.json", data)

			break // Process one video at a time
		}
	}
}
