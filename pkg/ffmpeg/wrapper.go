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
			MarginV:      15,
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
