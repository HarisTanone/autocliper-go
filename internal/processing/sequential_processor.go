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
	whisperClient    *transcript.WhisperClient
	subtitleGen      *subtitle.HighlightSubtitleGenerator
	styleManager     *subtitle.StyleManager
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
	processor *ffmpeg.Processor,
	store *storage.SupabaseREST,
	logger *slog.Logger,
	dailyLimit int,
	subtitleMarginV int,
) *SequentialProcessor {
	styleManager := subtitle.NewStyleManager()
	styleManager.LoadPresetsFromFile()
	
	return &SequentialProcessor{
		downloader:       downloader,
		analyzer:         analyzer,
		captionGen:       captionGen,
		whisperClient:    transcript.NewWhisperClient(),
		subtitleGen:      subtitle.NewHighlightSubtitleGenerator(subtitleMarginV),
		styleManager:     styleManager,
		processor:        processor,
		store:            store,
		logger:           logger,
		dailyLimit:       dailyLimit,
		lastReset:        time.Now(),
	}
}

// ProcessVideoWithStyle processes a video with a specific caption style
func (sp *SequentialProcessor) ProcessVideoWithStyle(ctx context.Context, video storage.Video, style *subtitle.CaptionStyle) error {
	return sp.processVideoInternal(ctx, video, style)
}

func (sp *SequentialProcessor) ProcessVideo(ctx context.Context, video storage.Video) error {
	return sp.processVideoInternal(ctx, video, nil)
}

func (sp *SequentialProcessor) processVideoInternal(ctx context.Context, video storage.Video, customStyle *subtitle.CaptionStyle) error {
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
	
	// Initialize empty transcript - Whisper will process per segment
	fmt.Printf("ProcessVideo: Using Whisper for segment-based transcription\n")
	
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
		
		// Process segment with Whisper
		startTime := parseTimeToSeconds(segment.StartTime)
		endTime := parseTimeToSeconds(segment.EndTime)
		
		// Limit segment duration to 3 minutes max
		duration := endTime - startTime
		if duration > 180 {
			endTime = startTime + 180
			fmt.Printf("ProcessVideo: Segment %d duration limited to 3 minutes\n", segment.ID)
		} else if duration < 60 {
			// Extend short segments to at least 1 minute if possible
			endTime = startTime + 60
			fmt.Printf("ProcessVideo: Segment %d duration extended to 1 minute\n", segment.ID)
		}
		
		// Extract transcript using Whisper for this segment
		videoTranscript, err := sp.whisperClient.ProcessVideoSegment(ctx, videoPath, video.ID, startTime, endTime)
		if err != nil {
			fmt.Printf("ProcessVideo: Whisper transcription failed for segment %d: %v\n", segment.ID, err)
			sp.logger.Warn("whisper transcription failed",
				slog.String("video_id", video.ID),
				slog.Int("segment_id", segment.ID),
				slog.String("error", err.Error()))
			
			// Fallback: process without subtitles
			fallbackClipPath, err := sp.processor.ProcessSegment(
				ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
			if err != nil {
				fmt.Printf("ProcessVideo: Segment processing failed: %v\n", err)
				// Process without subtitles as fallback
				fallbackClipPath, _ = sp.processor.ProcessSegment(
					ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
			}
			
			// Generate caption without transcript
			caption, _ := sp.captionGen.GenerateCaptionWithTranscript(ctx, segment, video.ChannelID, "")
			
			// Save clip without subtitles
			if sp.store != nil {
				clip := &storage.ClipDB{
					VideoID:      video.ID,
					SegmentID:    segment.ID,
					FilePath:     fallbackClipPath,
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
				sp.store.CreateClip(clip)
			}
			continue // Skip to next segment since this one was processed in fallback
		}
		
		originalText := sp.whisperClient.GetCaptionForTimeRange(videoTranscript, 0, endTime-startTime)
		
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
			caption = fmt.Sprintf("Failed segment %d", segment.ID)
		}
		fmt.Printf("ProcessVideo: Caption generated for segment %d in %v\n", segment.ID, time.Since(captionStart))
		
		// Process video segment with Whisper highlight subtitles ONLY
		processStart := time.Now()
		
		// Get VTT content from Whisper (relative timing)
		vttContent := sp.whisperClient.GetVTTForTimeRange(videoTranscript, 0, endTime-startTime)
		
		var clipPath string
		var processErr error
		
		if vttContent != "" {
			// Generate subtitle with flexible style
			assPath := fmt.Sprintf("data/temp/styled_subtitle_%d.ass", segment.ID)
			fmt.Printf("ProcessVideo: Generating styled subtitle for segment %d\n", segment.ID)
			
			// Determine which style to use
			var subtitleGenerator interface{ GenerateFromVTT(string) (string, error) }
			
			if customStyle != nil {
				// Use custom style
				subtitleGenerator = subtitle.NewFlexibleSubtitleGenerator(*customStyle)
				fmt.Printf("ProcessVideo: Using custom style for segment %d\n", segment.ID)
			} else {
				// Use default style (Modern Bold)
				defaultStyle := sp.styleManager.GetAllPresets()[0].Style
				subtitleGenerator = subtitle.NewFlexibleSubtitleGenerator(defaultStyle)
				fmt.Printf("ProcessVideo: Using default style for segment %d\n", segment.ID)
			}
			
			assContent, err := subtitleGenerator.GenerateFromVTT(vttContent)
			if err != nil {
				fmt.Printf("ProcessVideo: Styled subtitle generation failed: %v\n", err)
				// Process without subtitles if generation fails
				clipPath, processErr = sp.processor.ProcessSegment(
					ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
			} else {
				// Save styled ASS file
				err = os.WriteFile(assPath, []byte(assContent), 0644)
				if err != nil {
					fmt.Printf("ProcessVideo: Failed to save styled ASS file: %v\n", err)
					clipPath, processErr = sp.processor.ProcessSegment(
						ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
				} else {
					fmt.Printf("ProcessVideo: Styled subtitle generated: %s\n", assPath)
					// Process with styled subtitles
					clipPath, processErr = sp.processor.ProcessSegmentWithSubtitles(
						ctx, videoPath, "data/temp", assPath, segment.ID, segment.StartTime, segment.EndTime)
					if processErr != nil {
						fmt.Printf("ProcessVideo: ProcessSegmentWithSubtitles failed for segment %d: %v\n", segment.ID, processErr)
						// Fallback to processing without subtitles
						clipPath, processErr = sp.processor.ProcessSegment(
							ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
					}
				}
			}
		} else {
			// No Whisper transcript, process without subtitles
			fmt.Printf("ProcessVideo: No Whisper transcript for segment %d, processing without subtitles\n", segment.ID)
			clipPath, processErr = sp.processor.ProcessSegment(
				ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
		}
		
		if processErr != nil {
			fmt.Printf("ProcessVideo: Segment processing failed after %v: %v\n", time.Since(processStart), processErr)
			sp.logger.Error("segment processing failed",
				slog.String("video_id", video.ID),
				slog.Int("segment_id", segment.ID),
				slog.String("error", processErr.Error()))
			// Process without subtitles as final fallback
			var fallbackErr error
			clipPath, fallbackErr = sp.processor.ProcessSegment(
				ctx, videoPath, "data/temp", segment.ID, segment.StartTime, segment.EndTime)
			if fallbackErr != nil {
				fmt.Printf("ProcessVideo: Fallback processing also failed for segment %d: %v\n", segment.ID, fallbackErr)
				sp.logger.Error("fallback processing failed",
					slog.String("video_id", video.ID),
					slog.Int("segment_id", segment.ID),
					slog.String("error", fallbackErr.Error()))
				continue // Skip this segment and continue with next
			}
		}
		
		if clipPath != "" {
			fmt.Printf("ProcessVideo: Video processing completed for segment %d in %v, output: %s\n", segment.ID, time.Since(processStart), clipPath)
		} else {
			fmt.Printf("ProcessVideo: Video processing completed for segment %d in %v, but no output file generated\n", segment.ID, time.Since(processStart))
		}
		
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



func parseTimeToSeconds(timeStr string) float64 {
	// Parse time format like "00:02:15" to seconds
	var hours, minutes, seconds float64
	n, _ := fmt.Sscanf(timeStr, "%f:%f:%f", &hours, &minutes, &seconds)
	if n != 3 {
		return 0
	}
	return hours*3600 + minutes*60 + seconds
}