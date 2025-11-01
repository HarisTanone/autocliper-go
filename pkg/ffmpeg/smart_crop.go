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

type CropStrategy struct {
	Name       string
	Filter     string
	Confidence float64
	Reason     string
}

func (p *Processor) SmartCrop(ctx context.Context, inputPath, outputPath string) error {
	p.logger.Info("starting smart crop analysis", slog.String("input", inputPath))
	
	// Step 1: Auto-detect best crop strategy
	strategy := p.detectBestCropStrategy(ctx, inputPath)
	
	// Step 2: Apply selected strategy
	return p.applyCropStrategy(ctx, inputPath, outputPath, strategy)
}

func (p *Processor) detectBestCropStrategy(ctx context.Context, inputPath string) *CropStrategy {
	strategies := []*CropStrategy{}
	
	// Method 1: Edge Detection
	if edgeStrategy := p.analyzeEdges(ctx, inputPath); edgeStrategy != nil {
		strategies = append(strategies, edgeStrategy)
	}
	
	// Method 2: Motion Detection  
	if motionStrategy := p.analyzeMotion(ctx, inputPath); motionStrategy != nil {
		strategies = append(strategies, motionStrategy)
	}
	
	// Method 3: Content Detection
	if contentStrategy := p.analyzeContent(ctx, inputPath); contentStrategy != nil {
		strategies = append(strategies, contentStrategy)
	}
	
	// Select best strategy
	best := p.selectBestStrategy(strategies)
	
	p.logger.Info("crop strategy selected",
		slog.String("strategy", best.Name),
		slog.Float64("confidence", best.Confidence),
		slog.String("reason", best.Reason))
	
	return best
}

func (p *Processor) analyzeEdges(ctx context.Context, inputPath string) *CropStrategy {
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-t", "5", // Analyze first 5 seconds
		"-vf", "cropdetect=24:16:0",
		"-f", "null", "-")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil
	}
	
	// Parse cropdetect output
	re := regexp.MustCompile(`crop=(\d+):(\d+):(\d+):(\d+)`)
	matches := re.FindAllStringSubmatch(string(output), -1)
	
	if len(matches) > 0 {
		// Use last detection (most stable)
		lastMatch := matches[len(matches)-1]
		w, _ := strconv.Atoi(lastMatch[1])
		h, _ := strconv.Atoi(lastMatch[2])
		x, _ := strconv.Atoi(lastMatch[3])
		
		// Convert to 9:16 crop
		cropW := h * 9 / 16
		cropX := x + (w-cropW)/2
		
		return &CropStrategy{
			Name:       "edge_detection",
			Filter:     fmt.Sprintf("crop=%d:%d:%d:0,scale=1080:1920", cropW, h, cropX),
			Confidence: 0.9,
			Reason:     "Edge detection found optimal crop area",
		}
	}
	
	return nil
}

func (p *Processor) analyzeMotion(ctx context.Context, inputPath string) *CropStrategy {
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-t", "5",
		"-vf", "select=gt(scene\\,0.1),showinfo",
		"-f", "null", "-")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil
	}
	
	// Count motion events
	motionCount := strings.Count(string(output), "Parsed_showinfo")
	
	if motionCount > 10 {
		// High motion detected, use center-weighted crop
		return &CropStrategy{
			Name:       "motion_based",
			Filter:     "crop=ih*9/16:ih:iw/2-ih*9/32:0,scale=1080:1920",
			Confidence: 0.8,
			Reason:     fmt.Sprintf("High motion detected (%d events)", motionCount),
		}
	}
	
	return nil
}

func (p *Processor) analyzeContent(ctx context.Context, inputPath string) *CropStrategy {
	// Simple heuristic: analyze video dimensions and content
	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_streams",
		inputPath)
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil
	}
	
	// Parse video info
	if strings.Contains(string(output), `"width"`) {
		// Check if video is already close to vertical
		if strings.Contains(string(output), `"width": 720`) || 
		   strings.Contains(string(output), `"width": 1080`) {
			return &CropStrategy{
				Name:       "rule_of_thirds",
				Filter:     "crop=ih*9/16:ih:iw/3:0,scale=1080:1920",
				Confidence: 0.7,
				Reason:     "Content analysis suggests rule of thirds",
			}
		}
	}
	
	return nil
}

func (p *Processor) selectBestStrategy(strategies []*CropStrategy) *CropStrategy {
	if len(strategies) == 0 {
		// Fallback to center crop
		return &CropStrategy{
			Name:       "center_fallback",
			Filter:     "crop=ih*9/16:ih,scale=1080:1920",
			Confidence: 0.5,
			Reason:     "No analysis succeeded, using center crop",
		}
	}
	
	// Select strategy with highest confidence
	best := strategies[0]
	for _, strategy := range strategies {
		if strategy.Confidence > best.Confidence {
			best = strategy
		}
	}
	
	return best
}

func (p *Processor) applyCropStrategy(ctx context.Context, inputPath, outputPath string, strategy *CropStrategy) error {
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", inputPath,
		"-vf", strategy.Filter,
		"-c:a", "copy",
		outputPath,
		"-y")
	
	p.logger.Info("applying smart crop",
		slog.String("strategy", strategy.Name),
		slog.String("filter", strategy.Filter))
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		p.logger.Error("smart crop failed",
			slog.String("error", err.Error()),
			slog.String("output", string(output)))
		return err
	}
	
	return nil
}

// Update ProcessSegment to use smart crop
func (p *Processor) ProcessSegmentSmart(ctx context.Context, inputPath, tempDir string, segmentID int, startTime, endTime string) (string, error) {
	// Cut segment
	cutPath := fmt.Sprintf("%s/cut_%d.mp4", tempDir, segmentID)
	if err := p.CutSegment(ctx, inputPath, cutPath, startTime, endTime); err != nil {
		return "", err
	}
	
	// Smart crop
	finalPath := fmt.Sprintf("%s/clip_%d.mp4", tempDir, segmentID)
	if err := p.SmartCrop(ctx, cutPath, finalPath); err != nil {
		return "", err
	}
	
	p.logger.Info("smart segment processed",
		slog.Int("segment_id", segmentID),
		slog.String("output", finalPath))
	
	return finalPath, nil
}