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
	
	// Test mouth detection cropping
	logger.Info("Testing mouth detection smart crop...")
	
	inputPath := "data/temp/test_video.mp4"
	outputPath := "data/temp/mouth_crop.mp4"
	
	err := processor.SmartCropWithMouth(context.Background(), inputPath, outputPath)
	if err != nil {
		logger.Error("Mouth detection crop failed", slog.String("error", err.Error()))
		return
	}
	
	logger.Info("Mouth detection crop success!", slog.String("output", outputPath))
	
	// Compare with regular smart crop
	logger.Info("Comparing with regular smart crop...")
	
	regularOutput := "data/temp/regular_crop.mp4"
	err = processor.SmartCrop(context.Background(), inputPath, regularOutput)
	if err != nil {
		logger.Error("Regular crop failed", slog.String("error", err.Error()))
		return
	}
	
	logger.Info("Comparison complete!")
	logger.Info("Results:")
	logger.Info("- Mouth detection crop: data/temp/mouth_crop.mp4")
	logger.Info("- Regular smart crop: data/temp/regular_crop.mp4")
	logger.Info("Compare both videos to see the difference!")
}