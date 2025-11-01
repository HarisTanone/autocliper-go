package main

import (
	"context"
	"log/slog"
	"os"
	"autocliper/pkg/ffmpeg"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	processor := ffmpeg.NewProcessor(logger)
	
	// Test smart cropping
	logger.Info("Testing smart crop system...")
	
	inputPath := "data/temp/test_video.mp4"
	outputPath := "data/temp/smart_clip.mp4"
	
	err := processor.SmartCrop(context.Background(), inputPath, outputPath)
	if err != nil {
		logger.Error("Smart crop failed", slog.String("error", err.Error()))
		return
	}
	
	logger.Info("Smart crop success!", slog.String("output", outputPath))
	
	// Test smart segment processing
	logger.Info("Testing smart segment processing...")
	
	smartClipPath, err := processor.ProcessSegmentSmart(context.Background(),
		inputPath, "data/temp", 99, "00:00:30", "00:01:00")
	if err != nil {
		logger.Error("Smart segment failed", slog.String("error", err.Error()))
		return
	}
	
	logger.Info("Smart segment success!", slog.String("output", smartClipPath))
}