package main

import (
	"autocliper/internal/ai"
	"autocliper/internal/download"
	"autocliper/internal/storage"
	"autocliper/pkg/ffmpeg"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment
	godotenv.Load()
	
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.Background()
	
	// Get video URL from command line or use default
	videoURL := "https://www.youtube.com/watch?v=_4ZZs3y8x60"
	if len(os.Args) > 1 {
		videoURL = os.Args[1]
	}
	
	// Extract video ID from URL
	videoID := extractVideoID(videoURL)
	if videoID == "" {
		logger.Error("Invalid YouTube URL")
		return
	}
	
	logger.Info("Starting full pipeline test", 
		slog.String("video_url", videoURL),
		slog.String("video_id", videoID))
	
	// Initialize components
	geminiClient := ai.NewGeminiClient(
		os.Getenv("GEMINI_API_KEY"),
		os.Getenv("GEMINI_MODEL_ANALYSIS"),
		os.Getenv("GEMINI_MODEL_CAPTION"),
		logger,
	)
	
	store := storage.NewFileStore(logger)
	analyzer := ai.NewAnalyzer(geminiClient, store, logger)
	downloader := download.NewDownloader(logger, "data/temp")
	processor := ffmpeg.NewProcessor(logger)
	
	// Step 1: Download video
	logger.Info("Step 1: Downloading video...")
	videoPath, err := downloader.Download(ctx, videoURL, videoID)
	if err != nil {
		logger.Error("Download failed", slog.String("error", err.Error()))
		return
	}
	logger.Info("Download completed", slog.String("path", videoPath))
	
	// Step 2: Create video object for analysis
	video := storage.Video{
		ID:          videoID,
		Title:       "Video Analysis",
		URL:         videoURL,
		Status:      "downloaded",
		PublishedAt: time.Now(),
	}
	
	// Step 3: Analyze video with Gemini AI (1 video per day limit)
	logger.Info("Step 2: Analyzing video with Gemini AI (Daily Limit: 1 video)...")
	analysis, err := analyzer.AnalyzeVideo(ctx, video)
	if err != nil {
		logger.Error("Analysis failed", slog.String("error", err.Error()))
		if strings.Contains(err.Error(), "daily limit") {
			logger.Info("💡 Daily limit reached. Try again tomorrow or use cached analysis.")
		}
		return
	}
	
	logger.Info("Analysis completed - Indonesian format",
		slog.Int("klip_potensial", len(analysis.Segments)))
	
	// Step 4: Process each segment (all clips from 1 video)
	logger.Info("Step 3: Processing all segments from daily video...")
	for i, segment := range analysis.Segments {
		if i >= 6 { // Max 6 clips per video
			break
		}
		
		logger.Info("Processing segment",
			slog.Int("segment_id", segment.ID),
			slog.String("start_time", segment.StartTime),
			slog.String("end_time", segment.EndTime),
			slog.Float64("score", segment.Score),
			slog.String("reason", segment.Reason))
		
		// Process segment (cut and crop)
		clipPath, err := processor.ProcessSegment(ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
		if err != nil {
			logger.Error("Segment processing failed",
				slog.Int("segment_id", segment.ID),
				slog.String("error", err.Error()))
			continue
		}
		
		// Generate caption
		caption, err := geminiClient.GenerateCaption(ctx, segment, "motivasi")
		if err != nil {
			logger.Warn("Caption generation failed",
				slog.Int("segment_id", segment.ID),
				slog.String("error", err.Error()))
			caption = "Amazing content! #viral #motivation"
		}
		
		logger.Info("Segment completed",
			slog.Int("segment_id", segment.ID),
			slog.String("clip_path", clipPath),
			slog.String("caption", caption))
	}
	
	// Step 5: Show results summary
	logger.Info("Pipeline completed successfully!")
	logger.Info("Results summary",
		slog.String("video_id", videoID),
		slog.Int("total_segments", len(analysis.Segments)),
		slog.String("clips_location", "data/temp/clip_*.mp4"))
	
	// List generated clips
	clips, _ := filepath.Glob("data/temp/clip_*.mp4")
	for _, clip := range clips {
		logger.Info("Generated clip", slog.String("path", clip))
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
