package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"autocliper/internal/subtitle"
	"autocliper/internal/transcript"
)

func main() {
	var (
		videoURL = flag.String("url", "", "YouTube video URL")
		vttFile  = flag.String("vtt", "", "VTT file path (alternative to URL)")
		output   = flag.String("output", "", "Output ASS file path")
	)
	flag.Parse()

	if *videoURL == "" && *vttFile == "" {
		fmt.Println("Usage:")
		fmt.Println("  Generate from YouTube URL:")
		fmt.Println("    go run cmd/modern-subtitle/main.go -url 'https://youtube.com/watch?v=VIDEO_ID' -output subtitle.ass")
		fmt.Println("  Generate from VTT file:")
		fmt.Println("    go run cmd/modern-subtitle/main.go -vtt input.vtt -output subtitle.ass")
		os.Exit(1)
	}

	// Initialize subtitle generator
	subtitleGen := subtitle.NewModernSubtitleGenerator()

	var vttContent string
	var err error

	if *vttFile != "" {
		// Read VTT file directly
		content, err := os.ReadFile(*vttFile)
		if err != nil {
			log.Fatalf("Failed to read VTT file: %v", err)
		}
		vttContent = string(content)
		fmt.Printf("Loaded VTT file: %s\n", *vttFile)
	} else {
		// Extract captions from YouTube
		fmt.Printf("Extracting captions from: %s\n", *videoURL)
		
		extractor := transcript.NewYtDlpExtractor()
		videoTranscript, err := extractor.ExtractCaptions(*videoURL)
		if err != nil {
			log.Fatalf("Failed to extract captions: %v", err)
		}

		fmt.Printf("Extracted %d captions in %s language\n", len(videoTranscript.Captions), videoTranscript.Language)

		// Convert to VTT format for the entire video
		vttContent = extractor.GetVTTForTimeRange(videoTranscript, 0, 999999) // Full video
	}

	// Generate modern ASS subtitle
	fmt.Println("Generating modern TikTok-style subtitles...")
	assContent, err := subtitleGen.GenerateFromVTT(vttContent)
	if err != nil {
		log.Fatalf("Failed to generate ASS subtitle: %v", err)
	}

	// Determine output file
	outputFile := *output
	if outputFile == "" {
		if *vttFile != "" {
			outputFile = strings.Replace(*vttFile, ".vtt", "_modern.ass", 1)
		} else {
			outputFile = "modern_subtitle.ass"
		}
	}

	// Ensure output directory exists
	outputDir := filepath.Dir(outputFile)
	if outputDir != "." {
		os.MkdirAll(outputDir, 0755)
	}

	// Save ASS file
	err = os.WriteFile(outputFile, []byte(assContent), 0644)
	if err != nil {
		log.Fatalf("Failed to save ASS file: %v", err)
	}

	fmt.Printf("✅ Modern subtitle generated successfully: %s\n", outputFile)
	fmt.Println("\n🎬 Features:")
	fmt.Println("  • Clean white text (no color effects)")
	fmt.Println("  • 5-8 words per subtitle chunk")
	fmt.Println("  • Modern TikTok/Reels style")
	fmt.Println("  • Transparent black background")
	fmt.Println("  • Bottom-center positioning")
	
	// Show preview of first few lines
	lines := strings.Split(assContent, "\n")
	fmt.Println("\n📝 Preview (first few dialogue lines):")
	dialogueCount := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "Dialogue:") {
			fmt.Printf("  %s\n", line)
			dialogueCount++
			if dialogueCount >= 3 {
				break
			}
		}
	}
}