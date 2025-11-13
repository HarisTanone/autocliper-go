package subtitle

// CaptionStyle represents the styling parameters for subtitles
type CaptionStyle struct {
	FontName       string `json:"FontName"`
	FontSize       int    `json:"FontSize"`
	PrimaryColour  string `json:"PrimaryColour"`
	OutlineColour  string `json:"OutlineColour"`
	Outline        int    `json:"Outline"`
	Shadow         int    `json:"Shadow"`
	Alignment      int    `json:"Alignment"`
	MarginV        int    `json:"MarginV"`
}

// StylePreset represents a complete style preset with metadata
type StylePreset struct {
	ID    int          `json:"id"`
	Title string       `json:"title"`
	Desc  string       `json:"desc"`
	Style CaptionStyle `json:"style"`
}

// ProcessingRequest represents the user's processing request with style selection
type ProcessingRequest struct {
	URL     string        `json:"url"`
	StyleID *int          `json:"style_id,omitempty"`
	Style   *CaptionStyle `json:"style,omitempty"`
}

// ProcessingResult represents the output with style information
type ProcessingResult struct {
	VideoID     string        `json:"video_id"`
	ClipPaths   []string      `json:"clip_paths"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	UsedStyle   CaptionStyle  `json:"used_style"`
	Status      string        `json:"status"`
}