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
		"-vf", "crop=ih*9/16:ih,scale=1080:1920",
		"-c:a", "copy",
		"-preset", "ultrafast",
		"-crf", "28",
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
			"crop=ih*9/16:ih,scale=1080:1920,subtitles=%s:force_style='FontName=Poppins SemiBold,FontSize=11,PrimaryColour=&H00FFFFFF,Outline=0.5,Shadow=0.4,Alignment=2,MarginV=12,Spacing=1.2,BackColour=&H00000000,BorderStyle=1'",
			srtPath,
		),
		"-c:a", "copy",
		"-preset", "ultrafast",
		"-crf", "28",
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
