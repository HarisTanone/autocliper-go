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
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var (
	processingMutex sync.Mutex
	isProcessing    bool
	processTrigger  = make(chan bool, 1)
)

func main() {
	fmt.Println("Starting worker...")
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	fmt.Println("Config loaded")
	logger := utils.SetupLogger(cfg.LogLevel)
	
	// Use Supabase REST API
	store, err := storage.NewSupabaseREST(logger)
	if err != nil {
		logger.Error("Failed to initialize Supabase REST", slog.String("error", err.Error()))
		panic(err)
	}
	logger.Info("Using Supabase REST API for database operations")
	fmt.Println("Logger and store initialized")

	// Initialize services
	fmt.Println("Initializing services...")
	downloader := download.NewDownloader(logger, cfg.TempDir)
	geminiClient := ai.NewGeminiClient(cfg.GeminiAPIKey, "gemini-2.5-flash", "gemini-2.5-flash", logger)
	// Use simple file cache for AI operations
	fileCache := ai.NewFileCache()
	analyzer := ai.NewAnalyzer(geminiClient, fileCache, logger)
	captionGen := ai.NewCaptionGenerator(geminiClient, fileCache, logger)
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
		downloader, analyzer, captionGen, ytdlpExtractor, processor, store, logger, cfg.DailyVideoLimit)
	// Use database queue instead of file queue
	queue := publishing.NewQueueDB(store, logger)
	// Initialize cleanup service (create wrapper)
	var cleanupService *storage.FileCleanupService
	// TODO: Create cleanup service for REST API
	tiktokClient := publishing.NewTikTokClient(cfg.TikTokClientKey, cfg.TikTokClientSecret, logger, cleanupService)

	fmt.Println("Loading channels and accounts...")
	channels, _ := config.LoadChannels()
	// Load accounts from database
	accounts, err := store.GetLegacyAccounts(123456789) // Default user
	if err != nil {
		logger.Warn("Failed to load accounts from database, using empty list", slog.String("error", err.Error()))
		accounts = []storage.Account{}
	}

	fmt.Println("Creating YouTube monitor...")
	// Create Supabase store for monitor
	supabaseStore, err := storage.NewSupabaseStore(logger)
	if err != nil {
		logger.Error("Failed to create Supabase store for monitor", slog.String("error", err.Error()))
		// Skip monitor if database not available
		fmt.Println("Monitor creation skipped due to database error")
	}
	
	var monitor *monitoring.YouTubeMonitorDB
	if supabaseStore != nil {
		monitor, err = monitoring.NewYouTubeMonitorDB(cfg.YoutubeAPIKey, supabaseStore, logger, channels)
		if err != nil {
			logger.Error("Failed to create monitor", slog.String("error", err.Error()))
			monitor = nil
		} else {
			fmt.Println("Monitor created")
		}
	}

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
	
	// Setup HTTP server for trigger endpoint
	go startTriggerServer(logger)
	fmt.Println("Tickers started")

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	fmt.Println("Worker starting main loop...")
	logger.Info("worker started")

	// Trigger initial processing
	fmt.Println("Triggering initial video processing...")
	triggerProcessing()
	fmt.Println("Initial processing triggered")

	for {
		select {
		case <-ticker.C:
			if monitor != nil {
				monitor.CheckNewVideos(ctx)
				// Trigger processing after checking for new videos
				triggerProcessing()
			}

		case <-processTrigger:
			// Process videos when triggered (non-blocking)
			go processPendingVideosWithLock(ctx, store, logger, sequentialProcessor)

		case <-publishTicker.C:
			if item := queue.GetNext(); item != nil {
				go func(item *storage.QueueItem) {
					// Find account from database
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
						// File cleanup handled by TikTok client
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

func triggerProcessing() {
	select {
	case processTrigger <- true:
		fmt.Println("Processing triggered")
	default:
		fmt.Println("Processing already queued")
	}
}

func startTriggerServer(logger *slog.Logger) {
	mux := http.NewServeMux()
	mux.HandleFunc("/trigger", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		triggerProcessing()
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"triggered"}`)
	})
	
	server := &http.Server{
		Addr:    ":8081",
		Handler: mux,
	}
	
	logger.Info("Worker trigger server starting on :8081")
	if err := server.ListenAndServe(); err != nil {
		logger.Error("Trigger server error", slog.String("error", err.Error()))
	}
}

func processPendingVideosWithLock(ctx context.Context, store *storage.SupabaseREST, logger *slog.Logger, processor *processing.SequentialProcessor) {
	processingMutex.Lock()
	defer processingMutex.Unlock()
	
	if isProcessing {
		fmt.Println("Already processing, skipping...")
		return
	}
	
	isProcessing = true
	defer func() { isProcessing = false }()
	
	processPendingVideosSequential(ctx, store, logger, processor)
}

func processPendingVideosSequential(ctx context.Context, store *storage.SupabaseREST, logger *slog.Logger, processor *processing.SequentialProcessor) {
	fmt.Println("processPendingVideosSequential: Starting...")
	
	fmt.Println("processPendingVideosSequential: Getting pending videos from database...")
	queueItem, err := store.GetNextQueueItem()
	if err != nil {
		logger.Error("failed to get queue item", slog.String("error", err.Error()))
		return
	}
	if queueItem == nil {
		fmt.Println("processPendingVideosSequential: No pending videos")
		return
	}
	fmt.Printf("processPendingVideosSequential: Found video %s\n", queueItem.VideoID)

	// Get video details
	video, err := store.GetVideo(queueItem.VideoID)
	if err != nil || video == nil {
		logger.Error("failed to get video", slog.String("video_id", queueItem.VideoID))
		return
	}
	
	fmt.Printf("processPendingVideosSequential: Processing video %s\n", video.ID)
	logger.Info("processing pending video",
		slog.String("video_id", video.ID),
		slog.String("title", video.Title))

	// Update status to processing
	store.UpdateQueueItemStatus(queueItem.ID, "processing", nil)
	store.UpdateVideoStatus(video.ID, "processing", false, 0)

	// Convert DB model to legacy model for processor
	legacyVideo := storage.Video{
		ID:          video.ID,
		Title:       video.Title,
		URL:         video.URL,
		Duration:    video.Duration,
		PublishedAt: *video.PublishedAt,
		Processed:   video.Processed,
		Status:      video.Status,
	}

	// Process with sequential processor
	err = processor.ProcessVideo(ctx, legacyVideo)
	if err != nil {
		logger.Warn("processing failed",
			slog.String("video_id", video.ID),
			slog.String("error", err.Error()))

		errorMsg := err.Error()
		store.UpdateQueueItemStatus(queueItem.ID, "failed", &errorMsg)
		store.UpdateVideoStatus(video.ID, "failed", false, 0)
		return
	}

	logger.Info("video processing completed",
		slog.String("video_id", video.ID))

	// Update to completed
	store.UpdateQueueItemStatus(queueItem.ID, "completed", nil)
	store.UpdateVideoStatus(video.ID, "completed", true, 4)
}