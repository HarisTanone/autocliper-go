package processing

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"autocliper/internal/storage"
	"autocliper/internal/ai"
	"autocliper/internal/download"
	"autocliper/internal/transcript"
	"autocliper/internal/subtitle"
	"autocliper/pkg/ffmpeg"
	"os"
)

type SequentialProcessor struct {
	downloader       *download.Downloader
	analyzer         *ai.Analyzer
	captionGen       *ai.CaptionGenerator
	captionExtractor *transcript.YtDlpExtractor
	subtitleGen      *subtitle.ModernSubtitleGenerator
	processor        *ffmpeg.Processor
	store            *storage.SupabaseREST
	logger           *slog.Logger
	dailyLimit       int
	processedToday   int
	lastReset        time.Time
}

func NewSequentialProcessor(
	downloader *download.Downloader,
	analyzer *ai.Analyzer,
	captionGen *ai.CaptionGenerator,
	captionExtractor *transcript.YtDlpExtractor,
	processor *ffmpeg.Processor,
	store *storage.SupabaseREST,
	logger *slog.Logger,
	dailyLimit int,
) *SequentialProcessor {
	return &SequentialProcessor{
		downloader:       downloader,
		analyzer:         analyzer,
		captionGen:       captionGen,
		captionExtractor: captionExtractor,
		subtitleGen:      subtitle.NewModernSubtitleGenerator(),
		processor:        processor,
		store:            store,
		logger:           logger,
		dailyLimit:       dailyLimit,
		lastReset:        time.Now(),
	}
}

func (sp *SequentialProcessor) ProcessVideo(ctx context.Context, video storage.Video) error {
	fmt.Printf("ProcessVideo: Starting for video %s\n", video.ID)
	
	// Add timeout to prevent hanging
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	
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
	
	fmt.Printf("ProcessVideo: Starting sequential processing for %s\n", video.ID)
	sp.logger.Info("processing video sequentially",
		slog.String("video_id", video.ID),
		slog.String("title", video.Title))
	
	// Download video with timeout
	fmt.Printf("ProcessVideo: Starting download for %s\n", video.ID)
	downloadStart := time.Now()
	videoPath, err := sp.downloader.Download(ctx, video.URL, video.ID)
	if err != nil {
		fmt.Printf("ProcessVideo: Download failed after %v: %v\n", time.Since(downloadStart), err)
		return err
	}
	fmt.Printf("ProcessVideo: Download completed in %v: %s\n", time.Since(downloadStart), videoPath)
	
	// Extract YouTube captions/subtitles with timeout
	fmt.Printf("ProcessVideo: Starting caption extraction for %s\n", video.ID)
	extractStart := time.Now()
	var videoTranscript *transcript.VideoTranscript
	if sp.captionExtractor != nil {
		videoTranscript, err = sp.captionExtractor.ExtractCaptions(video.URL)
		if err != nil {
			fmt.Printf("ProcessVideo: Caption extraction failed after %v: %v\n", time.Since(extractStart), err)
			sp.logger.Warn("caption extraction failed",
				slog.String("video_id", video.ID),
				slog.String("error", err.Error()))
		} else {
			fmt.Printf("ProcessVideo: Caption extraction completed in %v, found %d captions\n", 
				time.Since(extractStart), len(videoTranscript.Captions))
		}
	}
	
	// Analyze with AI (rate limited) with timeout
	fmt.Printf("ProcessVideo: Starting AI analysis for %s\n", video.ID)
	analysisStart := time.Now()
	analysis, err := sp.analyzer.AnalyzeVideo(ctx, video)
	if err != nil {
		fmt.Printf("ProcessVideo: AI analysis failed after %v: %v\n", time.Since(analysisStart), err)
		return err
	}
	fmt.Printf("ProcessVideo: AI analysis completed in %v, found %d segments\n", 
		time.Since(analysisStart), len(analysis.Segments))
	
	// Process each segment sequentially
	fmt.Printf("ProcessVideo: Starting to process %d segments\n", len(analysis.Segments))
	for i, segment := range analysis.Segments {
		fmt.Printf("ProcessVideo: Processing segment %d/%d (ID: %d)\n", i+1, len(analysis.Segments), segment.ID)
		segmentStart := time.Now()
		
		// Get original transcript for this segment
		var originalText string
		if videoTranscript != nil {
			startTime := parseTimeToSeconds(segment.StartTime)
			endTime := parseTimeToSeconds(segment.EndTime)
			originalText = sp.captionExtractor.GetCaptionForTimeRange(videoTranscript, startTime, endTime)
		}
		
		// Generate caption (rate limited) with original transcript context
		fmt.Printf("ProcessVideo: Generating caption for segment %d\n", segment.ID)
		captionStart := time.Now()
		caption, err := sp.captionGen.GenerateCaptionWithTranscript(ctx, segment, video.ChannelID, originalText)
		if err != nil {
			fmt.Printf("ProcessVideo: Caption generation failed for segment %d after %v: %v\n", 
				segment.ID, time.Since(captionStart), err)
			sp.logger.Error("caption generation failed",
				slog.String("video_id", video.ID),
				slog.Int("segment_id", segment.ID),
				slog.String("error", err.Error()))
			continue
		}
		fmt.Printf("ProcessVideo: Caption generated for segment %d in %v\n", segment.ID, time.Since(captionStart))
		
		// Process video segment with modern subtitles if available
		var clipPath string
		processStart := time.Now()
		if videoTranscript != nil {
			// Generate modern ASS subtitle for this segment
			startSeconds := parseTimeToSeconds(segment.StartTime)
			endSeconds := parseTimeToSeconds(segment.EndTime)
			
			// Get VTT content for this time range
			vttContent := sp.captionExtractor.GetVTTForTimeRange(videoTranscript, startSeconds, endSeconds)
			
			if vttContent != "" {
				// Generate modern ASS subtitle
				assPath := fmt.Sprintf("data/temp/modern_subtitle_%d.ass", segment.ID)
				fmt.Printf("ProcessVideo: Generating modern ASS subtitle for segment %d\n", segment.ID)
				
				assContent, err := sp.subtitleGen.GenerateFromVTT(vttContent)
				if err != nil {
					fmt.Printf("ProcessVideo: Modern subtitle generation failed: %v\n", err)
					// Fallback to SRT
					clipPath, err = sp.generateWithSRT(ctx, videoPath, videoTranscript, segment)
				} else {
					// Save ASS file
					err = os.WriteFile(assPath, []byte(assContent), 0644)
					if err != nil {
						fmt.Printf("ProcessVideo: Failed to save ASS file: %v\n", err)
						clipPath, err = sp.generateWithSRT(ctx, videoPath, videoTranscript, segment)
					} else {
						fmt.Printf("ProcessVideo: Modern ASS subtitle generated: %s\n", assPath)
						// Process with modern subtitles
						clipPath, err = sp.processor.ProcessSegmentWithSubtitles(
							ctx, videoPath, "data/temp", assPath, segment.ID, segment.StartTime, segment.EndTime)
					}
				}
			} else {
				// Fallback to SRT if no VTT content
				clipPath, err = sp.generateWithSRT(ctx, videoPath, videoTranscript, segment)
			}
		} else {
			// No transcript available, process without subtitles
			fmt.Printf("ProcessVideo: Processing video segment %d without subtitles\n", segment.ID)
			clipPath, err = sp.processor.ProcessSegment(
				ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
			fmt.Printf("ProcessVideo: Video processing completed for segment %d\n", segment.ID)
		}
		
		if err != nil {
			fmt.Printf("ProcessVideo: Segment processing failed after %v: %v\n", time.Since(processStart), err)
			sp.logger.Error("segment processing failed",
				slog.String("video_id", video.ID),
				slog.Int("segment_id", segment.ID),
				slog.String("error", err.Error()))
			continue
		}
		
		fmt.Printf("ProcessVideo: Video processing completed for segment %d in %v\n", segment.ID, time.Since(processStart))
		
		// Save clip to database
		if sp.store != nil {
			clip := &storage.ClipDB{
				VideoID:      video.ID,
				SegmentID:    segment.ID,
				FilePath:     clipPath,
				StartTime:    segment.StartTime,
				EndTime:      segment.EndTime,
				Duration:     segment.Duration,
				Score:        &segment.Score,
				Reason:       &segment.Reason,
				Caption:      &caption,
				HasFace:      segment.HasFace,
				FacePosition: &segment.FacePosition,
				Topic:        &segment.Topic,
			}
			
			if err := sp.store.CreateClip(clip); err != nil {
				sp.logger.Error("failed to save clip to database", slog.String("error", err.Error()))
			} else {
				// Create scheduled post
				scheduledPost := &storage.ScheduledPostDB{
					ClipID:          clip.ID,
					TikTokAccountID: "tiktok_user_kopiitam_sachet", // Default account
					UserID:          123456789,
					ScheduledTime:   time.Now().Add(time.Duration(segment.ID) * 2 * time.Hour), // Stagger posts
					Caption:         caption,
					Priority:        int(segment.Score),
					Status:          "pending",
				}
				
				if err := sp.store.CreateScheduledPost(scheduledPost); err != nil {
					sp.logger.Error("failed to create scheduled post", slog.String("error", err.Error()))
				} else {
					fmt.Printf("ProcessVideo: Clip and scheduled post saved to database for segment %d\n", segment.ID)
				}
			}
		}
		
		fmt.Printf("ProcessVideo: Segment %d completed successfully in %v\n", segment.ID, time.Since(segmentStart))
		sp.logger.Info("segment processed",
			slog.String("video_id", video.ID),
			slog.Int("segment_id", segment.ID),
			slog.String("clip_path", clipPath),
			slog.String("caption", caption),
			slog.String("original_text", originalText))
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

func (sp *SequentialProcessor) generateWithSRT(ctx context.Context, videoPath string, videoTranscript *transcript.VideoTranscript, segment storage.Segment) (string, error) {
	// Generate SRT file for this segment
	srtGenerator := transcript.NewSRTGenerator()
	startSeconds := parseTimeToSeconds(segment.StartTime)
	endSeconds := parseTimeToSeconds(segment.EndTime)
	srtPath := fmt.Sprintf("data/temp/subtitle_%d.srt", segment.ID)
	
	fmt.Printf("ProcessVideo: Generating SRT for segment %d (%.2f-%.2f seconds)\n", segment.ID, startSeconds, endSeconds)
	err := srtGenerator.GenerateSRT(videoTranscript, startSeconds, endSeconds, srtPath)
	if err != nil {
		fmt.Printf("ProcessVideo: SRT generation failed: %v\n", err)
		// Fallback to no subtitles
		return sp.processor.ProcessSegment(
			ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
	}
	
	// Check if SRT file has content
	if fileInfo, err := os.Stat(srtPath); err == nil && fileInfo.Size() > 0 {
		fmt.Printf("ProcessVideo: SRT generated successfully: %s\n", srtPath)
		// Process with SRT subtitles
		return sp.processor.ProcessSegmentWithSubtitles(
			ctx, videoPath, "data/temp", srtPath, segment.ID, segment.StartTime, segment.EndTime)
	} else {
		fmt.Printf("ProcessVideo: SRT file empty, processing without subtitles for segment %d\n", segment.ID)
		// Process without subtitles if SRT is empty
		return sp.processor.ProcessSegment(
			ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
	}
}

func parseTimeToSeconds(timeStr string) float64 {
	// Parse time format like "00:02:15" to seconds
	var hours, minutes, seconds float64
	n, _ := fmt.Sscanf(timeStr, "%f:%f:%f", &hours, &minutes, &seconds)
	if n != 3 {
		return 0
	}
	return hours*3600 + minutes*60 + seconds
}