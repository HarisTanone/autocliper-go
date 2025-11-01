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
}

func NewProcessor(logger *slog.Logger) *Processor {
	return &Processor{logger: logger}
}

func (p *Processor) CutSegment(ctx context.Context, inputPath, outputPath, startTime, endTime string) error {
	// Add 2 seconds buffer to avoid black screen at start
	adjustedStart := p.addSecondsToTime(startTime, 2)
	
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-ss", adjustedStart,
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
		"-vf", "crop=ih*9/16:ih,scale=1080:1920",
		"-c:a", "copy",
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
		return "", err
	}
	
	p.logger.Info("segment processed",
		slog.Int("segment_id", segmentID),
		slog.String("output", finalPath))
	
	return finalPath, nil
}