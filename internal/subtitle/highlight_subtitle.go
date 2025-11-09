package subtitle

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type HighlightSubtitleGenerator struct {
	FontName      string
	FontSize      int
	MarginV       int
	ChunkMaxWords int
}

func NewHighlightSubtitleGenerator(marginV int) *HighlightSubtitleGenerator {
	return &HighlightSubtitleGenerator{
		FontName:      "Arial Black",
		FontSize:      16,
		MarginV:       marginV,
		ChunkMaxWords: 6,
	}
}

func (hsg *HighlightSubtitleGenerator) GenerateFromVTT(vttContent string) (string, error) {
	wordTimings, err := hsg.ParseVTTToWordTimings(vttContent)
	if err != nil {
		return "", fmt.Errorf("failed to parse VTT: %w", err)
	}

	if len(wordTimings) == 0 {
		return "", fmt.Errorf("no word timings found in VTT content")
	}

	assContent := hsg.CreateHighlightASS(wordTimings)
	return assContent, nil
}

func (hsg *HighlightSubtitleGenerator) ParseVTTToWordTimings(vttContent string) ([]WordTiming, error) {
	var wordTimings []WordTiming

	blocks := strings.Split(vttContent, "\n\n")

	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 2 {
			continue
		}

		if strings.Contains(lines[0], "WEBVTT") || strings.Contains(lines[0], "NOTE") {
			continue
		}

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

		startTime, endTime, err := hsg.parseVTTTiming(timingLine)
		if err != nil {
			continue
		}

		text := strings.Join(textLines, " ")
		text = hsg.cleanText(text)

		words := strings.Fields(text)
		if len(words) == 0 {
			continue
		}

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

func (hsg *HighlightSubtitleGenerator) CreateHighlightASS(wordTimings []WordTiming) string {
	chunks := hsg.createChunks(wordTimings)

	var ass strings.Builder

	ass.WriteString("[Script Info]\n")
	ass.WriteString("Title: Highlight TikTok Style Subtitles\n")
	ass.WriteString("ScriptType: v4.00+\n")
	ass.WriteString("WrapStyle: 0\n")
	ass.WriteString("ScaledBorderAndShadow: yes\n")
	ass.WriteString("YCbCr Matrix: TV.709\n\n")

	ass.WriteString("[V4+ Styles]\n")
	ass.WriteString("Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	// White text with black outline, no background
	ass.WriteString(fmt.Sprintf("Style: Default,%s,%d,&Hffffff,&Hffffff,&H000000,&H00000000,1,0,0,0,100,100,0,0,1,2,0,2,10,10,%d,1\n",
		hsg.FontName, hsg.FontSize, hsg.MarginV))
	// Yellow highlight with black outline, no background
	ass.WriteString(fmt.Sprintf("Style: Highlight,%s,%d,&H00ffff,&H00ffff,&H000000,&H00000000,1,0,0,0,105,105,0,0,1,2,0,2,10,10,%d,1\n\n",
		hsg.FontName, hsg.FontSize, hsg.MarginV))

	ass.WriteString("[Events]\n")
	ass.WriteString("Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")

	for _, chunk := range chunks {
		dialogues := hsg.createHighlightDialogues(chunk)
		for _, dialogue := range dialogues {
			ass.WriteString(dialogue + "\n")
		}
	}

	return ass.String()
}

func (hsg *HighlightSubtitleGenerator) createChunks(wordTimings []WordTiming) []SubtitleChunk {
	var chunks []SubtitleChunk

	for i := 0; i < len(wordTimings); i += hsg.ChunkMaxWords {
		end := i + hsg.ChunkMaxWords
		if end > len(wordTimings) {
			end = len(wordTimings)
		}

		chunkWords := wordTimings[i:end]
		if len(chunkWords) == 0 {
			continue
		}

		chunk := SubtitleChunk{
			Words:     chunkWords,
			StartTime: chunkWords[0].StartTime,
			EndTime:   chunkWords[len(chunkWords)-1].EndTime,
		}

		var words []string
		for _, w := range chunkWords {
			words = append(words, w.Word)
		}
		chunk.Text = strings.Join(words, " ")

		chunks = append(chunks, chunk)
	}

	return chunks
}

func (hsg *HighlightSubtitleGenerator) createHighlightDialogues(chunk SubtitleChunk) []string {
	var dialogues []string

	// Create one dialogue per word with precise timing
	for i, word := range chunk.Words {
		wordStart := hsg.formatASSTime(word.StartTime)
		wordEnd := hsg.formatASSTime(word.EndTime)

		// Build text with current word highlighted, others white
		var textParts []string
		for j, w := range chunk.Words {
			if j == i {
				// Current word: yellow highlight
				textParts = append(textParts, fmt.Sprintf("{\\c&H00ffff&}%s{\\c&Hffffff&}", w.Word))
			} else {
				// Other words: white
				textParts = append(textParts, w.Word)
			}
		}

		text := strings.Join(textParts, " ")

		dialogue := fmt.Sprintf("Dialogue: 0,%s,%s,Default,,0,0,0,,%s",
			wordStart, wordEnd, text)
		dialogues = append(dialogues, dialogue)
	}

	return dialogues
}

func (hsg *HighlightSubtitleGenerator) parseVTTTiming(timingLine string) (float64, float64, error) {
	re := regexp.MustCompile(`(\d{2}:\d{2}:\d{2}\.\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2}\.\d{3})`)
	matches := re.FindStringSubmatch(timingLine)

	if len(matches) != 3 {
		return 0, 0, fmt.Errorf("invalid timing format: %s", timingLine)
	}

	startTime, err := hsg.parseTimeToSeconds(matches[1])
	if err != nil {
		return 0, 0, err
	}

	endTime, err := hsg.parseTimeToSeconds(matches[2])
	if err != nil {
		return 0, 0, err
	}

	return startTime, endTime, nil
}

func (hsg *HighlightSubtitleGenerator) parseTimeToSeconds(timeStr string) (float64, error) {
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

	totalSeconds := float64(hours*3600+minutes*60+seconds) + float64(milliseconds)/1000.0
	return totalSeconds, nil
}

func (hsg *HighlightSubtitleGenerator) formatASSTime(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	centiseconds := int((seconds - math.Floor(seconds)) * 100)

	return fmt.Sprintf("%d:%02d:%02d.%02d", hours, minutes, secs, centiseconds)
}

func (hsg *HighlightSubtitleGenerator) cleanText(text string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	text = re.ReplaceAllString(text, "")

	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)

	return text
}
