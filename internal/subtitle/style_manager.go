package subtitle

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// StyleManager handles caption style presets and customization
type StyleManager struct {
	presets []StylePreset
}

// NewStyleManager creates a new style manager with default presets
func NewStyleManager() *StyleManager {
	return &StyleManager{
		presets: getDefaultPresets(),
	}
}

// GetAllPresets returns all available style presets
func (sm *StyleManager) GetAllPresets() []StylePreset {
	return sm.presets
}

// GetPresetByID returns a specific preset by ID
func (sm *StyleManager) GetPresetByID(id int) (*StylePreset, error) {
	for _, preset := range sm.presets {
		if preset.ID == id {
			return &preset, nil
		}
	}
	return nil, fmt.Errorf("preset with ID %d not found", id)
}

// GetStyleForProcessing returns the style to use based on user input
func (sm *StyleManager) GetStyleForProcessing(req ProcessingRequest) CaptionStyle {
	// Priority: Custom style > Preset ID > Default
	if req.Style != nil {
		return *req.Style
	}
	
	if req.StyleID != nil {
		if preset, err := sm.GetPresetByID(*req.StyleID); err == nil {
			return preset.Style
		}
	}
	
	// Default to first preset (Modern Bold)
	return sm.presets[0].Style
}

// SaveStyleAsPreset saves a custom style as a new preset
func (sm *StyleManager) SaveStyleAsPreset(title, desc string, style CaptionStyle) (*StylePreset, error) {
	// Generate new ID
	maxID := 0
	for _, preset := range sm.presets {
		if preset.ID > maxID {
			maxID = preset.ID
		}
	}
	
	newPreset := StylePreset{
		ID:    maxID + 1,
		Title: title,
		Desc:  desc,
		Style: style,
	}
	
	sm.presets = append(sm.presets, newPreset)
	
	// Save to file
	if err := sm.savePresetsToFile(); err != nil {
		return nil, err
	}
	
	return &newPreset, nil
}

// LoadPresetsFromFile loads presets from JSON file
func (sm *StyleManager) LoadPresetsFromFile() error {
	filePath := "config/style_presets.json"
	
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// File doesn't exist, use defaults and create file
		return sm.savePresetsToFile()
	}
	
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	
	return json.Unmarshal(data, &sm.presets)
}

// savePresetsToFile saves current presets to JSON file
func (sm *StyleManager) savePresetsToFile() error {
	filePath := "config/style_presets.json"
	
	// Ensure config directory exists
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}
	
	data, err := json.MarshalIndent(sm.presets, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(filePath, data, 0644)
}

// getDefaultPresets returns the default style presets
func getDefaultPresets() []StylePreset {
	return []StylePreset{
		{
			ID:    1,
			Title: "Modern Bold",
			Desc:  "Bold white text with black outline, perfect for motivational content",
			Style: CaptionStyle{
				FontName:      "Poppins Bold",
				FontSize:      14,
				PrimaryColour: "#ffffff",
				OutlineColour: "#000000",
				Outline:       2,
				Shadow:        1,
				Alignment:     2,
				MarginV:       50,
			},
		},
		{
			ID:    2,
			Title: "Neon Glow",
			Desc:  "Bright cyan text with glowing effect for tech/gaming content",
			Style: CaptionStyle{
				FontName:      "Arial Black",
				FontSize:      13,
				PrimaryColour: "#00ffff",
				OutlineColour: "#0080ff",
				Outline:       3,
				Shadow:        2,
				Alignment:     2,
				MarginV:       60,
			},
		},
		{
			ID:    3,
			Title: "Classic Yellow",
			Desc:  "Traditional yellow subtitles with black outline",
			Style: CaptionStyle{
				FontName:      "Arial Bold",
				FontSize:      15,
				PrimaryColour: "#ffff00",
				OutlineColour: "#000000",
				Outline:       2,
				Shadow:        1,
				Alignment:     2,
				MarginV:       45,
			},
		},
		{
			ID:    4,
			Title: "Elegant White",
			Desc:  "Clean white text with subtle shadow for professional content",
			Style: CaptionStyle{
				FontName:      "Helvetica",
				FontSize:      14,
				PrimaryColour: "#ffffff",
				OutlineColour: "#333333",
				Outline:       1,
				Shadow:        2,
				Alignment:     2,
				MarginV:       55,
			},
		},
		{
			ID:    5,
			Title: "Gaming Red",
			Desc:  "Bold red text with strong outline for gaming content",
			Style: CaptionStyle{
				FontName:      "Impact",
				FontSize:      16,
				PrimaryColour: "#ff0000",
				OutlineColour: "#000000",
				Outline:       3,
				Shadow:        1,
				Alignment:     2,
				MarginV:       40,
			},
		},
	}
}