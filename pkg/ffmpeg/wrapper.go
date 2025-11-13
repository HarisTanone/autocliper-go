package ffmpeg

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"
)

type Processor struct {
	logger *slog.Logger
	config *ProcessorConfig
}

type ProcessorConfig struct {
	Preset       string
	CRF          int
	OutputWidth  int
	OutputHeight int
	FontName     string
	FontSize     int
	MarginV      int
	Outline      int
}

func NewProcessor(logger *slog.Logger) *Processor {
	return &Processor{
		logger: logger,
		config: &ProcessorConfig{
			Preset:       "ultrafast",
			CRF:          28,
			OutputWidth:  1080,
			OutputHeight: 1920,
			FontName:     "Poppins SemiBold",
			FontSize:     12,
			MarginV:      65,
			Outline:      1,
		},
	}
}

func NewProcessorWithConfig(logger *slog.Logger, config *ProcessorConfig) *Processor {
	return &Processor{
		logger: logger,
		config: config,
	}
}

func (p *Processor) CutSegment(ctx context.Context, inputPath, outputPath, startTime, endTime string) error {
	// Get video duration first
	durationCmd := exec.CommandContext(ctx, "ffprobe", 
		"-v", "error", 
		"-show_entries", "format=duration", 
		"-of", "csv=p=0", 
		inputPath)
	
	durationOutput, err := durationCmd.CombinedOutput()
	if err != nil {
		p.logger.Warn("failed to get video duration, proceeding anyway", 
			slog.String("error", err.Error()))
	} else {
		var videoDuration float64
		if _, err := fmt.Sscanf(string(durationOutput), "%f", &videoDuration); err == nil {
			// Parse end time to seconds
			var endHours, endMinutes, endSeconds float64
			if n, _ := fmt.Sscanf(endTime, "%f:%f:%f", &endHours, &endMinutes, &endSeconds); n == 3 {
				endTimeSeconds := endHours*3600 + endMinutes*60 + endSeconds
				if endTimeSeconds > videoDuration {
					// Adjust end time to video duration
					hours := int(videoDuration) / 3600
					minutes := (int(videoDuration) % 3600) / 60
					seconds := int(videoDuration) % 60
					endTime = fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
					p.logger.Info("adjusted end time to video duration",
						slog.String("original_end", endTime),
						slog.String("adjusted_end", endTime),
						slog.Float64("video_duration", videoDuration))
				}
			}
		}
	}
	
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-ss", startTime,
		"-to", endTime,
		"-c", "copy",
		"-avoid_negative_ts", "make_zero",
		outputPath,
		"-y",
	)

	p.logger.Info("cutting segment",
		slog.String("input", inputPath),
		slog.String("output", outputPath),
		slog.String("start", startTime),
		slog.String("end", endTime))

	output, err := cmd.CombinedOutput()
	if err != nil {
		p.logger.Error("cut failed",
			slog.String("error", err.Error()),
			slog.String("output", string(output)))
		return err
	}

	return nil
}

func (p *Processor) CropToVertical(ctx context.Context, inputPath, outputPath string) error {
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-vf", fmt.Sprintf("crop=ih*9/16:ih,scale=%d:%d", p.config.OutputWidth, p.config.OutputHeight),
		"-c:a", "copy",
		"-preset", p.config.Preset,
		"-crf", fmt.Sprintf("%d", p.config.CRF),
		outputPath,
		"-y",
	)

	p.logger.Info("cropping to vertical",
		slog.String("input", inputPath),
		slog.String("output", outputPath))

	output, err := cmd.CombinedOutput()
	if err != nil {
		p.logger.Error("crop failed",
			slog.String("error", err.Error()),
			slog.String("output", string(output)))
		return err
	}

	return nil
}

func (p *Processor) ProcessSegment(ctx context.Context, inputPath, tempDir string, segmentID int, startTime, endTime string) (string, error) {
	// Cut segment
	cutPath := filepath.Join(tempDir, fmt.Sprintf("cut_%d.mp4", segmentID))
	if err := p.CutSegment(ctx, inputPath, cutPath, startTime, endTime); err != nil {
		return "", err
	}

	// Crop to vertical
	finalPath := filepath.Join(tempDir, fmt.Sprintf("clip_%d.mp4", segmentID))
	if err := p.CropToVertical(ctx, cutPath, finalPath); err != nil {
		p.logger.Error("failed to crop segment", 
			slog.Int("segment_id", segmentID),
			slog.String("cut_path", cutPath),
			slog.String("final_path", finalPath),
			slog.String("error", err.Error()))
		return "", err
	}

	p.logger.Info("segment processed",
		slog.Int("segment_id", segmentID),
		slog.String("output", finalPath))

	return finalPath, nil
}

func (p *Processor) ProcessSegmentWithSubtitles(ctx context.Context, inputPath, tempDir, srtPath string, segmentID int, startTime, endTime string) (string, error) {
	// Cut segment
	cutPath := filepath.Join(tempDir, fmt.Sprintf("cut_%d.mp4", segmentID))
	if err := p.CutSegment(ctx, inputPath, cutPath, startTime, endTime); err != nil {
		return "", err
	}

	// Crop to vertical with subtitles
	finalPath := filepath.Join(tempDir, fmt.Sprintf("clip_%d.mp4", segmentID))
	if err := p.CropToVerticalWithSubtitles(ctx, cutPath, finalPath, srtPath); err != nil {
		p.logger.Error("failed to crop segment with subtitles", 
			slog.Int("segment_id", segmentID),
			slog.String("cut_path", cutPath),
			slog.String("final_path", finalPath),
			slog.String("srt_path", srtPath),
			slog.String("error", err.Error()))
		return "", err
	}

	p.logger.Info("segment processed with subtitles",
		slog.Int("segment_id", segmentID),
		slog.String("output", finalPath),
		slog.String("subtitles", srtPath))

	return finalPath, nil
}

func (p *Processor) CropToVerticalWithSubtitles(ctx context.Context, inputPath, outputPath, srtPath string) error {
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-vf", fmt.Sprintf(
			"crop=ih*9/16:ih,scale=%d:%d,subtitles=%s:force_style='FontName=%s,FontSize=%d,PrimaryColour=&Hffffff,OutlineColour=&H000000,Outline=%d,Shadow=1,Alignment=2,MarginV=%d,Spacing=1'",
			p.config.OutputWidth, p.config.OutputHeight, srtPath, p.config.FontName, p.config.FontSize, p.config.Outline, p.config.MarginV,
		),
		"-c:a", "copy",
		"-preset", p.config.Preset,
		"-crf", fmt.Sprintf("%d", p.config.CRF),
		outputPath,
		"-y",
	)

	p.logger.Info("cropping to vertical with subtitles",
		slog.String("input", inputPath),
		slog.String("output", outputPath),
		slog.String("subtitles", srtPath))

	output, err := cmd.CombinedOutput()
	if err != nil {
		p.logger.Error("crop with subtitles failed",
			slog.String("error", err.Error()),
			slog.String("output", string(output)))
		return err
	}

	return nil
}
