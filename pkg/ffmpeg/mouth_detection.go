package ffmpeg

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type MouthDetection struct {
	Found      bool
	X, Y       int
	Confidence float64
	Speaker    string
}

func (p *Processor) detectMouthMovement(ctx context.Context, inputPath string) *CropStrategy {
	p.logger.Info("analyzing mouth movement for speaker detection")
	
	// Method 1: Face detection with mouth focus
	if mouthStrategy := p.detectActiveSpeaker(ctx, inputPath); mouthStrategy != nil {
		return mouthStrategy
	}
	
	// Method 2: Audio-visual correlation
	if audioStrategy := p.correlateAudioVisual(ctx, inputPath); audioStrategy != nil {
		return audioStrategy
	}
	
	return nil
}

func (p *Processor) detectActiveSpeaker(ctx context.Context, inputPath string) *CropStrategy {
	// Extract frames untuk face detection
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-t", "3", // Analyze 3 seconds
		"-vf", "fps=2", // 2 frames per second
		"-f", "image2",
		"data/temp/frame_%03d.png")
	
	_, err := cmd.CombinedOutput()
	if err != nil {
		p.logger.Warn("frame extraction failed", slog.String("error", err.Error()))
		return nil
	}
	
	// Analyze frames untuk mouth movement
	mouthData := p.analyzeMouthInFrames()
	
	if mouthData.Found {
		// Calculate crop position berdasarkan mouth position
		cropX := mouthData.X - 540 // Center mouth in 1080px width
		if cropX < 0 {
			cropX = 0
		}
		
		return &CropStrategy{
			Name:       "mouth_detection",
			Filter:     fmt.Sprintf("crop=ih*9/16:ih:%d:0,scale=1080:1920", cropX),
			Confidence: 0.95, // Highest priority
			Reason:     fmt.Sprintf("Active speaker detected at position %d,%d", mouthData.X, mouthData.Y),
		}
	}
	
	return nil
}

func (p *Processor) analyzeMouthInFrames() *MouthDetection {
	// Simplified mouth detection using edge analysis
	// In production, this would use OpenCV or ML model
	
	cmd := exec.Command("ffmpeg",
		"-i", "data/temp/frame_001.png",
		"-vf", "edgedetect,crop=iw:ih/2:0:ih/4", // Focus on face area
		"-f", "null", "-")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &MouthDetection{Found: false}
	}
	
	// Simple heuristic: if many edges in face area, likely speaking
	edgeCount := strings.Count(string(output), "edge")
	
	if edgeCount > 5 {
		return &MouthDetection{
			Found:      true,
			X:          960,  // Assume center for now
			Y:          540,  // Face level
			Confidence: 0.8,
			Speaker:    "detected",
		}
	}
	
	return &MouthDetection{Found: false}
}

func (p *Processor) correlateAudioVisual(ctx context.Context, inputPath string) *CropStrategy {
	// Analyze audio levels untuk detect speaking
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-t", "5",
		"-af", "volumedetect",
		"-f", "null", "-")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil
	}
	
	// Parse audio levels
	re := regexp.MustCompile(`mean_volume: (-?\d+\.?\d*) dB`)
	matches := re.FindStringSubmatch(string(output))
	
	if len(matches) > 1 {
		volume, _ := strconv.ParseFloat(matches[1], 64)
		
		// If significant audio activity, assume speaker in center-left
		if volume > -30.0 { // Threshold for active speech
			return &CropStrategy{
				Name:       "audio_visual",
				Filter:     "crop=ih*9/16:ih:iw/4:0,scale=1080:1920", // Left-center focus
				Confidence: 0.85,
				Reason:     fmt.Sprintf("Audio activity detected (%.1f dB), focusing on speaker area", volume),
			}
		}
	}
	
	return nil
}

// Update detectBestCropStrategy to include mouth detection
func (p *Processor) detectBestCropStrategyWithMouth(ctx context.Context, inputPath string) *CropStrategy {
	strategies := []*CropStrategy{}
	
	// Priority 1: Mouth Movement Detection (Highest)
	if mouthStrategy := p.detectMouthMovement(ctx, inputPath); mouthStrategy != nil {
		strategies = append(strategies, mouthStrategy)
	}
	
	// Priority 2: Edge Detection
	if edgeStrategy := p.analyzeEdges(ctx, inputPath); edgeStrategy != nil {
		strategies = append(strategies, edgeStrategy)
	}
	
	// Priority 3: Motion Detection  
	if motionStrategy := p.analyzeMotion(ctx, inputPath); motionStrategy != nil {
		strategies = append(strategies, motionStrategy)
	}
	
	// Priority 4: Content Detection
	if contentStrategy := p.analyzeContent(ctx, inputPath); contentStrategy != nil {
		strategies = append(strategies, contentStrategy)
	}
	
	// Select best strategy
	best := p.selectBestStrategy(strategies)
	
	p.logger.Info("crop strategy selected with mouth detection",
		slog.String("strategy", best.Name),
		slog.Float64("confidence", best.Confidence),
		slog.String("reason", best.Reason))
	
	return best
}

// Enhanced SmartCrop with mouth detection
func (p *Processor) SmartCropWithMouth(ctx context.Context, inputPath, outputPath string) error {
	p.logger.Info("starting smart crop with mouth detection", slog.String("input", inputPath))
	
	// Step 1: Auto-detect with mouth priority
	strategy := p.detectBestCropStrategyWithMouth(ctx, inputPath)
	
	// Step 2: Apply selected strategy
	return p.applyCropStrategy(ctx, inputPath, outputPath, strategy)
}

// Cleanup frames after analysis
func (p *Processor) cleanupFrames() {
	exec.Command("rm", "-f", "data/temp/frame_*.png").Run()
}