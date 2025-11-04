package subtitle

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type WordTiming struct {
	Word      string
	StartTime float64
	EndTime   float64
}

type SubtitleChunk struct {
	Words     []WordTiming
	StartTime float64
	EndTime   float64
	Text      string
}

type ModernSubtitleGenerator struct {
	FontName     string
	FontSize     int
	MarginV      int
	ChunkMaxWords int
}

func NewModernSubtitleGenerator() *ModernSubtitleGenerator {
	return &ModernSubtitleGenerator{
		FontName:     "Arial Black",
		FontSize:     14,
		MarginV:      25,
		ChunkMaxWords: 8,
	}
}

// ParseVTTToWordTimings converts VTT transcript to word-level timings
func (msg *ModernSubtitleGenerator) ParseVTTToWordTimings(vttContent string) ([]WordTiming, error) {
	var wordTimings []WordTiming
	
	// Split VTT into blocks
	blocks := strings.Split(vttContent, "\n\n")
	
	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 2 {
			continue
		}
		
		// Skip WEBVTT header and NOTE lines
		if strings.Contains(lines[0], "WEBVTT") || strings.Contains(lines[0], "NOTE") {
			continue
		}
		
		// Find timing line
		var timingLine string
		var textLines []string
		
		for i, line := range lines {
			if strings.Contains(line, "-->") {
				timingLine = line
				if i+1 < len(lines) {
					textLines = lines[i+1:]
				}
				break
			}
		}
		
		if timingLine == "" || len(textLines) == 0 {
			continue
		}
		
		// Parse timing
		startTime, endTime, err := msg.parseVTTTiming(timingLine)
		if err != nil {
			continue
		}
		
		// Extract text and create word timings
		text := strings.Join(textLines, " ")
		text = msg.cleanText(text)
		
		words := strings.Fields(text)
		if len(words) == 0 {
			continue
		}
		
		// Distribute timing evenly across words
		duration := endTime - startTime
		wordDuration := duration / float64(len(words))
		
		for i, word := range words {
			wordStart := startTime + (float64(i) * wordDuration)
			wordEnd := wordStart + wordDuration
			
			wordTimings = append(wordTimings, WordTiming{
				Word:      word,
				StartTime: wordStart,
				EndTime:   wordEnd,
			})
		}
	}
	
	return wordTimings, nil
}

// CreateModernASS generates ASS subtitle with modern TikTok-style effects
func (msg *ModernSubtitleGenerator) CreateModernASS(wordTimings []WordTiming) string {
	chunks := msg.createChunks(wordTimings)
	
	var ass strings.Builder
	
	// ASS Header
	ass.WriteString("[Script Info]\n")
	ass.WriteString("Title: Modern TikTok Style Subtitles\n")
	ass.WriteString("ScriptType: v4.00+\n")
	ass.WriteString("WrapStyle: 0\n")
	ass.WriteString("ScaledBorderAndShadow: yes\n")
	ass.WriteString("YCbCr Matrix: TV.709\n\n")
	
	// Styles
	ass.WriteString("[V4+ Styles]\n")
	ass.WriteString("Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	ass.WriteString(fmt.Sprintf("Style: Default,%s,%d,&Hffffff,&Hffffff,&H00000000,&H90000000,1,0,0,0,100,100,0,0,4,2,1,2,10,10,%d,1\n\n", 
		msg.FontName, msg.FontSize, msg.MarginV))
	
	// Events
	ass.WriteString("[Events]\n")
	ass.WriteString("Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")
	
	for _, chunk := range chunks {
		dialogue := msg.createDialogueWithHighlight(chunk)
		ass.WriteString(dialogue + "\n")
	}
	
	return ass.String()
}

// createChunks groups words into subtitle chunks (5-8 words each)
func (msg *ModernSubtitleGenerator) createChunks(wordTimings []WordTiming) []SubtitleChunk {
	var chunks []SubtitleChunk
	
	for i := 0; i < len(wordTimings); i += msg.ChunkMaxWords {
		end := i + msg.ChunkMaxWords
		if end > len(wordTimings) {
			end = len(wordTimings)
		}
		
		chunkWords := wordTimings[i:end]
		if len(chunkWords) == 0 {
			continue
		}
		
		// Ensure minimum 5 words per chunk (except last chunk)
		if len(chunkWords) < 5 && end < len(wordTimings) {
			continue
		}
		
		chunk := SubtitleChunk{
			Words:     chunkWords,
			StartTime: chunkWords[0].StartTime,
			EndTime:   chunkWords[len(chunkWords)-1].EndTime,
		}
		
		// Build text
		var words []string
		for _, w := range chunkWords {
			words = append(words, w.Word)
		}
		chunk.Text = strings.Join(words, " ")
		
		chunks = append(chunks, chunk)
	}
	
	return chunks
}

// createDialogueWithHighlight creates ASS dialogue with word-by-word highlighting
func (msg *ModernSubtitleGenerator) createDialogueWithHighlight(chunk SubtitleChunk) string {
	startTime := msg.formatASSTime(chunk.StartTime)
	endTime := msg.formatASSTime(chunk.EndTime)
	
	// Create text with highlight effects
	var textParts []string
	
	for i, word := range chunk.Words {
		// Add emphasis to important words
		wordText := word.Word
		if msg.isImportantWord(wordText) {
			wordText = fmt.Sprintf("{\\b1}%s{\\b0}", wordText)
		}
		
		// Add slight pause effect between words
		if i > 0 {
			wordText = " " + wordText
		}
		
		textParts = append(textParts, wordText)
	}
	
	text := strings.Join(textParts, "")
	
	// Add fade in/out effects
	text = fmt.Sprintf("{\\fad(200,200)}%s", text)
	
	return fmt.Sprintf("Dialogue: 0,%s,%s,Default,,0,0,0,,%s",
		startTime, endTime, text)
}

// parseVTTTiming parses VTT timing format (00:00:03.000 --> 00:00:05.000)
func (msg *ModernSubtitleGenerator) parseVTTTiming(timingLine string) (float64, float64, error) {
	re := regexp.MustCompile(`(\d{2}:\d{2}:\d{2}\.\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2}\.\d{3})`)
	matches := re.FindStringSubmatch(timingLine)
	
	if len(matches) != 3 {
		return 0, 0, fmt.Errorf("invalid timing format: %s", timingLine)
	}
	
	startTime, err := msg.parseTimeToSeconds(matches[1])
	if err != nil {
		return 0, 0, err
	}
	
	endTime, err := msg.parseTimeToSeconds(matches[2])
	if err != nil {
		return 0, 0, err
	}
	
	return startTime, endTime, nil
}

// parseTimeToSeconds converts HH:MM:SS.mmm to seconds
func (msg *ModernSubtitleGenerator) parseTimeToSeconds(timeStr string) (float64, error) {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid time format: %s", timeStr)
	}
	
	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, err
	}
	
	minutes, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, err
	}
	
	secondsParts := strings.Split(parts[2], ".")
	if len(secondsParts) != 2 {
		return 0, fmt.Errorf("invalid seconds format: %s", parts[2])
	}
	
	seconds, err := strconv.Atoi(secondsParts[0])
	if err != nil {
		return 0, err
	}
	
	milliseconds, err := strconv.Atoi(secondsParts[1])
	if err != nil {
		return 0, err
	}
	
	totalSeconds := float64(hours*3600 + minutes*60 + seconds) + float64(milliseconds)/1000.0
	return totalSeconds, nil
}

// formatASSTime converts seconds to ASS time format (H:MM:SS.cc)
func (msg *ModernSubtitleGenerator) formatASSTime(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	centiseconds := int((seconds - math.Floor(seconds)) * 100)
	
	return fmt.Sprintf("%d:%02d:%02d.%02d", hours, minutes, secs, centiseconds)
}

// cleanText removes VTT formatting and cleans up text
func (msg *ModernSubtitleGenerator) cleanText(text string) string {
	// Remove VTT tags like <c.colorname>text</c>
	re := regexp.MustCompile(`<[^>]*>`)
	text = re.ReplaceAllString(text, "")
	
	// Remove extra whitespace
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)
	
	return text
}

// isImportantWord checks if a word should be emphasized
func (msg *ModernSubtitleGenerator) isImportantWord(word string) bool {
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

// GenerateFromVTT is the main function to generate modern ASS from VTT
func (msg *ModernSubtitleGenerator) GenerateFromVTT(vttContent string) (string, error) {
	wordTimings, err := msg.ParseVTTToWordTimings(vttContent)
	if err != nil {
		return "", fmt.Errorf("failed to parse VTT: %w", err)
	}
	
	if len(wordTimings) == 0 {
		return "", fmt.Errorf("no word timings found in VTT content")
	}
	
	assContent := msg.CreateModernASS(wordTimings)
	return assContent, nil
}