package subtitle

import (
	"fmt"
	"strings"
)

// FlexibleSubtitleGenerator generates ASS subtitles with customizable styles
type FlexibleSubtitleGenerator struct {
	style CaptionStyle
}

// NewFlexibleSubtitleGenerator creates a new generator with specified style
func NewFlexibleSubtitleGenerator(style CaptionStyle) *FlexibleSubtitleGenerator {
	return &FlexibleSubtitleGenerator{
		style: style,
	}
}

// GenerateFromVTT creates ASS subtitle with the configured style
func (fsg *FlexibleSubtitleGenerator) GenerateFromVTT(vttContent string) (string, error) {
	// Use the existing modern subtitle generator as base
	baseGen := NewModernSubtitleGenerator()
	
	// Parse VTT to word timings
	wordTimings, err := baseGen.ParseVTTToWordTimings(vttContent)
	if err != nil {
		return "", fmt.Errorf("failed to parse VTT: %w", err)
	}
	
	if len(wordTimings) == 0 {
		return "", fmt.Errorf("no word timings found in VTT content")
	}
	
	// Create chunks
	chunks := baseGen.createChunks(wordTimings)
	
	// Generate ASS with custom style
	return fsg.createCustomASS(chunks), nil
}

// createCustomASS generates ASS content with the configured style
func (fsg *FlexibleSubtitleGenerator) createCustomASS(chunks []SubtitleChunk) string {
	var ass strings.Builder
	
	// ASS Header
	ass.WriteString("[Script Info]\n")
	ass.WriteString("Title: Custom Style Subtitles\n")
	ass.WriteString("ScriptType: v4.00+\n")
	ass.WriteString("WrapStyle: 0\n")
	ass.WriteString("ScaledBorderAndShadow: yes\n")
	ass.WriteString("YCbCr Matrix: TV.709\n\n")
	
	// Convert hex colors to ASS format
	primaryColour := fsg.hexToASSColor(fsg.style.PrimaryColour)
	outlineColour := fsg.hexToASSColor(fsg.style.OutlineColour)
	
	// Styles with custom parameters
	ass.WriteString("[V4+ Styles]\n")
	ass.WriteString("Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	ass.WriteString(fmt.Sprintf("Style: Default,%s,%d,%s,%s,%s,&H90000000,1,0,0,0,100,100,0,0,4,%d,%d,%d,10,10,%d,1\n\n",
		fsg.style.FontName,
		fsg.style.FontSize,
		primaryColour,
		primaryColour,
		outlineColour,
		fsg.style.Outline,
		fsg.style.Shadow,
		fsg.style.Alignment,
		fsg.style.MarginV))
	
	// Events
	ass.WriteString("[Events]\n")
	ass.WriteString("Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")
	
	for _, chunk := range chunks {
		dialogue := fsg.createStyledDialogue(chunk)
		ass.WriteString(dialogue + "\n")
	}
	
	return ass.String()
}

// createStyledDialogue creates dialogue with custom styling effects
func (fsg *FlexibleSubtitleGenerator) createStyledDialogue(chunk SubtitleChunk) string {
	startTime := fsg.formatASSTime(chunk.StartTime)
	endTime := fsg.formatASSTime(chunk.EndTime)
	
	// Apply text effects based on style
	text := chunk.Text
	
	// Add emphasis to important words
	words := strings.Fields(text)
	var styledWords []string
	
	for _, word := range words {
		if fsg.isImportantWord(word) {
			// Bold important words
			styledWords = append(styledWords, fmt.Sprintf("{\\b1}%s{\\b0}", word))
		} else {
			styledWords = append(styledWords, word)
		}
	}
	
	text = strings.Join(styledWords, " ")
	
	// Add fade effects
	text = fmt.Sprintf("{\\fad(200,200)}%s", text)
	
	return fmt.Sprintf("Dialogue: 0,%s,%s,Default,,0,0,0,,%s",
		startTime, endTime, text)
}

// hexToASSColor converts hex color to ASS color format
func (fsg *FlexibleSubtitleGenerator) hexToASSColor(hexColor string) string {
	// Remove # if present
	if strings.HasPrefix(hexColor, "#") {
		hexColor = hexColor[1:]
	}
	
	// Ensure 6 characters
	if len(hexColor) != 6 {
		hexColor = "ffffff" // Default to white
	}
	
	// ASS uses BGR format, so reverse RGB
	if len(hexColor) == 6 {
		r := hexColor[0:2]
		g := hexColor[2:4]
		b := hexColor[4:6]
		return fmt.Sprintf("&H%s%s%s", b, g, r)
	}
	
	return "&Hffffff" // Default white
}

// formatASSTime converts seconds to ASS time format
func (fsg *FlexibleSubtitleGenerator) formatASSTime(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	centiseconds := int((seconds - float64(int(seconds))) * 100)
	
	return fmt.Sprintf("%d:%02d:%02d.%02d", hours, minutes, secs, centiseconds)
}

// isImportantWord checks if a word should be emphasized
func (fsg *FlexibleSubtitleGenerator) isImportantWord(word string) bool {
	importantWords := []string{
		"penting", "viral", "amazing", "luar biasa", "wow", "gila", "hebat",
		"terbaik", "terbaru", "rahasia", "tips", "cara", "mudah", "cepat",
		"gratis", "bonus", "untung", "profit", "sukses", "berhasil",
		"jangan", "harus", "wajib", "segera", "sekarang", "hari ini",
	}
	
	wordLower := strings.ToLower(word)
	for _, important := range importantWords {
		if strings.Contains(wordLower, important) {
			return true
		}
	}
	return false
}