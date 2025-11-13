# 🎨 Flexible Caption Style System

## Overview

The AutoClipper now supports flexible caption styling with preset management and custom style creation. Users can choose from predefined styles or create their own custom caption styles.

## Features

- ✅ **5 Built-in Style Presets** (Modern Bold, Neon Glow, Classic Yellow, Elegant White, Gaming Red)
- ✅ **Custom Style Creation** with full parameter control
- ✅ **Style Management API** for web interfaces
- ✅ **Real-time Style Application** during video processing
- ✅ **JSON Export/Import** for sharing styles

## API Endpoints

### Get All Style Presets
```bash
GET /api/styles
```

**Response:**
```json
[
  {
    "id": 1,
    "title": "Modern Bold",
    "desc": "Bold white text with black outline, perfect for motivational content",
    "style": {
      "FontName": "Poppins Bold",
      "FontSize": 14,
      "PrimaryColour": "#ffffff",
      "OutlineColour": "#000000",
      "Outline": 2,
      "Shadow": 1,
      "Alignment": 2,
      "MarginV": 50
    }
  }
]
```

### Get Specific Style Preset
```bash
GET /api/styles/{id}
```

### Process Video with Style Selection
```bash
POST /api/process
Content-Type: application/json

{
  "url": "https://youtube.com/watch?v=VIDEO_ID",
  "style_id": 2
}
```

### Process Video with Custom Style
```bash
POST /api/process
Content-Type: application/json

{
  "url": "https://youtube.com/watch?v=VIDEO_ID",
  "style": {
    "FontName": "Arial Black",
    "FontSize": 16,
    "PrimaryColour": "#ff0000",
    "OutlineColour": "#000000",
    "Outline": 3,
    "Shadow": 2,
    "Alignment": 2,
    "MarginV": 40
  }
}
```

### Save Custom Style as Preset
```bash
POST /api/styles/save
Content-Type: application/json

{
  "title": "My Custom Style",
  "desc": "Custom red gaming style",
  "style": {
    "FontName": "Impact",
    "FontSize": 18,
    "PrimaryColour": "#ff0000",
    "OutlineColour": "#000000",
    "Outline": 3,
    "Shadow": 1,
    "Alignment": 2,
    "MarginV": 35
  }
}
```

## Style Parameters

| Parameter | Description | Example Values |
|-----------|-------------|----------------|
| `FontName` | Font family name | "Arial Black", "Poppins Bold", "Impact" |
| `FontSize` | Font size in points | 12, 14, 16, 18 |
| `PrimaryColour` | Text color (hex) | "#ffffff", "#ff0000", "#00ffff" |
| `OutlineColour` | Outline color (hex) | "#000000", "#333333", "#0080ff" |
| `Outline` | Outline thickness | 1, 2, 3 |
| `Shadow` | Shadow depth | 0, 1, 2 |
| `Alignment` | Text alignment | 1 (left), 2 (center), 3 (right) |
| `MarginV` | Vertical margin from bottom | 30, 50, 70 |

## Built-in Style Presets

### 1. Modern Bold
- **Use Case:** Motivational content, general purpose
- **Colors:** White text, black outline
- **Font:** Poppins Bold, 14pt

### 2. Neon Glow
- **Use Case:** Tech/gaming content
- **Colors:** Cyan text, blue outline
- **Font:** Arial Black, 13pt

### 3. Classic Yellow
- **Use Case:** Traditional subtitles
- **Colors:** Yellow text, black outline
- **Font:** Arial Bold, 15pt

### 4. Elegant White
- **Use Case:** Professional content
- **Colors:** White text, gray outline
- **Font:** Helvetica, 14pt

### 5. Gaming Red
- **Use Case:** Gaming/action content
- **Colors:** Red text, black outline
- **Font:** Impact, 16pt

## CLI Usage

### List Available Styles
```bash
make style-test ARGS="list"
```

### Test a Style
```bash
make style-test ARGS="test 1"
```

### Create New Style
```bash
make style-test ARGS="create 'My Style' 'Custom description'"
```

## Usage Examples

### Basic Processing with Default Style
```bash
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=dQw4w9WgXcQ"}'
```

### Processing with Neon Glow Style
```bash
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=dQw4w9WgXcQ", "style_id": 2}'
```

### Processing with Custom Orange Style
```bash
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://youtube.com/watch?v=dQw4w9WgXcQ",
    "style": {
      "FontName": "Arial Bold",
      "FontSize": 15,
      "PrimaryColour": "#ff6600",
      "OutlineColour": "#000000",
      "Outline": 2,
      "Shadow": 1,
      "Alignment": 2,
      "MarginV": 45
    }
  }'
```

## File Structure

```
internal/subtitle/
├── style_models.go          # Data structures
├── style_manager.go         # Preset management
├── flexible_subtitle.go     # Style-aware subtitle generator
├── modern_subtitle.go       # Original generator (still used)
└── highlight_subtitle.go    # Highlight generator (still used)

config/
└── style_presets.json       # Saved style presets

cmd/
└── style-test/             # CLI testing tool
    └── main.go
```

## Integration with Processing Pipeline

The style system is fully integrated into the video processing pipeline:

1. **API Request** → Style selection (preset ID or custom style)
2. **Style Resolution** → StyleManager determines final style
3. **Video Processing** → FlexibleSubtitleGenerator applies style
4. **ASS Generation** → Custom styled subtitles created
5. **Video Output** → Final video with styled captions

## Color Format

Colors use standard hex format:
- `#ffffff` - White
- `#000000` - Black  
- `#ff0000` - Red
- `#00ff00` - Green
- `#0000ff` - Blue
- `#ffff00` - Yellow
- `#ff6600` - Orange
- `#00ffff` - Cyan

## Best Practices

### For Content Types

**Motivational Content:**
- Use Modern Bold or Elegant White
- High contrast colors
- Medium font size (14-16pt)

**Gaming Content:**
- Use Gaming Red or Neon Glow
- Bold fonts (Impact, Arial Black)
- Larger font size (16-18pt)

**Educational Content:**
- Use Classic Yellow or Elegant White
- Clean fonts (Arial, Helvetica)
- Standard font size (14-15pt)

**Tech Content:**
- Use Neon Glow or custom blue styles
- Modern fonts (Arial Black)
- Medium to large font size (14-16pt)

### Performance Tips

- Presets are cached for faster processing
- Custom styles are validated before processing
- Style files are automatically saved to config/
- Failed style applications fallback to default

## Troubleshooting

### Style Not Applied
- Check font name availability on system
- Verify color format (must be hex with #)
- Ensure all required parameters are provided

### Processing Fails
- System falls back to processing without subtitles
- Check logs for specific style generation errors
- Verify VTT content is valid

### Custom Styles Not Saved
- Check write permissions to config/ directory
- Verify JSON format is valid
- Ensure style parameters are within valid ranges

## Future Enhancements

- [ ] **Font validation** - Check font availability
- [ ] **Style preview** - Generate preview images
- [ ] **Animation effects** - Fade in/out, typewriter
- [ ] **Position presets** - Top, center, bottom positioning
- [ ] **Multi-language fonts** - Support for different character sets
- [ ] **Style templates** - Industry-specific presets