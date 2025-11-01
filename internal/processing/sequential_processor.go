package processing

import (
	"context"
	"log/slog"
	"time"
	"autocliper/internal/storage"
	"autocliper/internal/ai"
	"autocliper/internal/download"
	"autocliper/pkg/ffmpeg"
)

type SequentialProcessor struct {
	downloader    *download.Downloader
	analyzer      *ai.Analyzer
	captionGen    *ai.CaptionGenerator
	processor     *ffmpeg.Processor
	logger        *slog.Logger
	dailyLimit    int
	processedToday int
	lastReset     time.Time
}

func NewSequentialProcessor(
	downloader *download.Downloader,
	analyzer *ai.Analyzer,
	captionGen *ai.CaptionGenerator,
	processor *ffmpeg.Processor,
	logger *slog.Logger,
	dailyLimit int,
) *SequentialProcessor {
	return &SequentialProcessor{
		downloader:  downloader,
		analyzer:    analyzer,
		captionGen:  captionGen,
		processor:   processor,
		logger:      logger,
		dailyLimit:  dailyLimit,
		lastReset:   time.Now(),
	}
}

func (sp *SequentialProcessor) ProcessVideo(ctx context.Context, video storage.Video) error {
	// Check daily limit
	if sp.shouldResetCounter() {
		sp.processedToday = 0
		sp.lastReset = time.Now()
	}
	
	if sp.processedToday >= sp.dailyLimit {
		sp.logger.Warn("daily limit reached", 
			slog.Int("processed", sp.processedToday),
			slog.Int("limit", sp.dailyLimit))
		return nil
	}
	
	sp.logger.Info("processing video sequentially",
		slog.String("video_id", video.ID),
		slog.String("title", video.Title))
	
	// Download video
	videoPath, err := sp.downloader.Download(ctx, video.URL, video.ID)
	if err != nil {
		return err
	}
	
	// Analyze with AI (rate limited)
	analysis, err := sp.analyzer.AnalyzeVideo(ctx, video)
	if err != nil {
		return err
	}
	
	// Process each segment sequentially
	for _, segment := range analysis.Segments {
		// Generate caption (rate limited)
		caption, err := sp.captionGen.GenerateCaption(ctx, segment, video.ChannelID)
		if err != nil {
			sp.logger.Error("caption generation failed",
				slog.String("video_id", video.ID),
				slog.Int("segment_id", segment.ID),
				slog.String("error", err.Error()))
			continue
		}
		
		// Process video segment
		clipPath, err := sp.processor.ProcessSegment(
			ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
		if err != nil {
			sp.logger.Error("segment processing failed",
				slog.String("video_id", video.ID),
				slog.Int("segment_id", segment.ID),
				slog.String("error", err.Error()))
			continue
		}
		
		sp.logger.Info("segment processed",
			slog.String("video_id", video.ID),
			slog.Int("segment_id", segment.ID),
			slog.String("clip_path", clipPath),
			slog.String("caption", caption))
	}
	
	sp.processedToday++
	sp.logger.Info("video processing completed",
		slog.String("video_id", video.ID),
		slog.Int("processed_today", sp.processedToday),
		slog.Int("remaining", sp.dailyLimit-sp.processedToday))
	
	return nil
}

func (sp *SequentialProcessor) shouldResetCounter() bool {
	return time.Since(sp.lastReset) >= 24*time.Hour
}