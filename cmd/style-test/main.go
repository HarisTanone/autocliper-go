package main

import (
	"encoding/json"
	"fmt"
	"os"
	"autocliper/internal/subtitle"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: style-test <command>")
		fmt.Println("Commands:")
		fmt.Println("  list                    - List all style presets")
		fmt.Println("  test <style_id>         - Test a style with sample VTT")
		fmt.Println("  create <title> <desc>   - Create new style preset")
		return
	}

	command := os.Args[1]
	styleManager := subtitle.NewStyleManager()
	
	// Load existing presets
	if err := styleManager.LoadPresetsFromFile(); err != nil {
		fmt.Printf("Warning: Could not load presets: %v\n", err)
	}

	switch command {
	case "list":
		listStyles(styleManager)
	case "test":
		if len(os.Args) < 3 {
			fmt.Println("Usage: style-test test <style_id>")
			return
		}
		testStyle(styleManager, os.Args[2])
	case "create":
		if len(os.Args) < 4 {
			fmt.Println("Usage: style-test create <title> <desc>")
			return
		}
		createStyle(styleManager, os.Args[2], os.Args[3])
	default:
		fmt.Printf("Unknown command: %s\n", command)
	}
}

func listStyles(sm *subtitle.StyleManager) {
	presets := sm.GetAllPresets()
	fmt.Printf("Available Style Presets (%d):\n\n", len(presets))
	
	for _, preset := range presets {
		fmt.Printf("ID: %d\n", preset.ID)
		fmt.Printf("Title: %s\n", preset.Title)
		fmt.Printf("Description: %s\n", preset.Desc)
		fmt.Printf("Style: %+v\n", preset.Style)
		fmt.Println("---")
	}
}

func testStyle(sm *subtitle.StyleManager, styleIDStr string) {
	var styleID int
	if _, err := fmt.Sscanf(styleIDStr, "%d", &styleID); err != nil {
		fmt.Printf("Invalid style ID: %s\n", styleIDStr)
		return
	}
	
	preset, err := sm.GetPresetByID(styleID)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("Testing style: %s\n", preset.Title)
	
	// Sample VTT content
	sampleVTT := `WEBVTT

00:00:01.000 --> 00:00:03.000
Hello everyone, welcome to this amazing video!

00:00:03.000 --> 00:00:06.000
Today we're going to learn something incredible.

00:00:06.000 --> 00:00:09.000
Don't forget to like and subscribe for more content!`

	// Generate ASS with the selected style
	generator := subtitle.NewFlexibleSubtitleGenerator(preset.Style)
	assContent, err := generator.GenerateFromVTT(sampleVTT)
	if err != nil {
		fmt.Printf("Error generating ASS: %v\n", err)
		return
	}
	
	// Save to file
	filename := fmt.Sprintf("test_style_%d.ass", styleID)
	if err := os.WriteFile(filename, []byte(assContent), 0644); err != nil {
		fmt.Printf("Error saving file: %v\n", err)
		return
	}
	
	fmt.Printf("✅ ASS file generated: %s\n", filename)
	fmt.Printf("Style used: %+v\n", preset.Style)
}

func createStyle(sm *subtitle.StyleManager, title, desc string) {
	// Create a sample custom style
	customStyle := subtitle.CaptionStyle{
		FontName:      "Arial Bold",
		FontSize:      16,
		PrimaryColour: "#ff6600", // Orange
		OutlineColour: "#000000", // Black
		Outline:       2,
		Shadow:        1,
		Alignment:     2,
		MarginV:       50,
	}
	
	newPreset, err := sm.SaveStyleAsPreset(title, desc, customStyle)
	if err != nil {
		fmt.Printf("Error creating style: %v\n", err)
		return
	}
	
	fmt.Printf("✅ New style preset created:\n")
	data, _ := json.MarshalIndent(newPreset, "", "  ")
	fmt.Println(string(data))
}