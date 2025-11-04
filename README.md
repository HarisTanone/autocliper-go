# Auto Clipper Tools - YouTube to TikTok (Golang)

Tools otomatis untuk mengambil konten dari YouTube, memproses dengan AI, dan memposting ke TikTok secara terjadwal dengan subtitle embedding.

**✨ Optimized untuk Gemini API Free Tier - 25 videos/hari dengan smart processing!**

## 🚀 Quick Start

```bash
# Clone dan setup
git clone <repository-url>
cd autocliper

# Install dependencies
go mod download

# Setup environment
cp .env.example .env
# Edit .env dengan API keys

# Initialize data files
bash scripts/setup.sh

# Build
make build

# Run server
make run

# Run worker (in separate terminal)
make worker
```

## 📋 Prerequisites

- Go 1.22+
- FFmpeg
- yt-dlp
- YouTube Data API key
- **Gemini AI API key (FREE TIER SUPPORTED!)**
- TikTok Developer API credentials (optional)

## 🛠️ Installation

### macOS
```bash
brew install ffmpeg
brew install yt-dlp
```

### Ubuntu/Debian
```bash
sudo apt install ffmpeg
pip install yt-dlp
```

## ⚙️ Configuration

### 1. Environment Setup
```bash
cp .env.example .env
```

### 2. Configure Channels
Edit `config/channels.json` - channels akan auto-filter video 5-15 menit untuk hasil optimal.

### 3. Configure TikTok Accounts
Edit `config/accounts.json` untuk multi-account posting.

## 📊 Usage

### Build & Run
```bash
make build    # Build all binaries
make run      # Run HTTP server
make worker   # Run background worker
```

### CLI Commands
```bash
./bin/cli -cmd check-updates     # Check for new videos
./bin/cli -cmd queue-status      # Show queue status
./bin/cli -cmd health           # Health check
./bin/cli -cmd process -url "https://youtube.com/watch?v=VIDEO_ID"  # Process specific video
```

### API Endpoints
```bash
GET  /health                    # Health check
POST /api/check-updates         # Trigger video check
GET  /api/queue/status         # Queue status
```

### Transcript Extraction
```bash
# Extract captions from YouTube video
make transcript URL="https://youtube.com/watch?v=VIDEO_ID"

# Or use binary directly
./bin/transcript -url "https://youtube.com/watch?v=VIDEO_ID"
```

## 🏗️ Architecture

- **Server**: HTTP API for manual triggers and monitoring
- **Worker**: Sequential processing optimized for free tier
- **Storage**: File-based JSON storage (no database required)
- **AI**: Gemini AI with smart rate limiting and caching
- **Processing**: Optimized for 5-15 minute videos (4-5 clips per video)
- **Subtitles**: Automatic caption extraction and embedding
- **Free Tier**: 25 videos/day = 100-125 clips/day

## ✨ Fitur Utama

- ✅ Monitoring otomatis channel YouTube untuk video baru
- ✅ Analisis video menggunakan Gemini AI
- ✅ **Ekstraksi subtitle otomatis dari YouTube**
- ✅ **Embedding subtitle ke video clips**
- ✅ Deteksi segment viral/menarik secara otomatis
- ✅ Auto-cropping ke format TikTok (9:16)
- ✅ Generate caption otomatis dengan AI
- ✅ Multi-account TikTok support
- ✅ File-based storage (no database needed)
- ✅ Sequential processing dengan rate limiting

## 📁 Project Structure

```
autocliper/
├── cmd/                    # Entry points
│   ├── server/            # HTTP server
│   ├── worker/            # Background worker
│   ├── cli/               # CLI commands
│   └── transcript/        # Caption extraction tool
├── config/                # Configuration files
├── internal/              # Internal packages
│   ├── ai/               # Gemini AI integration
│   ├── download/         # Video downloader
│   ├── monitoring/       # YouTube monitoring
│   ├── processing/       # Video processing
│   ├── publishing/       # TikTok publishing
│   ├── storage/          # File storage
│   ├── transcript/       # Caption extraction
│   └── utils/            # Utilities
├── pkg/                  # Shared packages
│   └── ffmpeg/          # FFmpeg wrapper
├── data/                 # Runtime data files
└── logs/                 # Log files
```

## 🔧 Development

```bash
# Run tests
make test

# Clean build files
make clean

# Docker build
make docker-build

# View logs
make logs
```

## 📈 Monitoring & Performance

### Daily Throughput (Free Tier)
- **25 videos/day** (Gemini limit)
- **100-125 clips/day** (4-5 clips per video)
- **Processing time**: ~30-45 minutes total
- **Optimal video length**: 8-12 minutes

### Monitoring
- Logs: `logs/app.log`
- Metrics: `data/metrics.json`
- Health: `http://localhost:8081/health`
- Rate limit tracking: Auto-managed

## 🚨 Troubleshooting

1. **FFmpeg not found**: Install FFmpeg and ensure it's in PATH
2. **yt-dlp errors**: Update yt-dlp to latest version
3. **Gemini rate limits**: System auto-handles 5 RPM limit with 12s delays
4. **Daily quota exceeded**: Wait for next day (resets at 00:00 UTC)
5. **Video too long**: System auto-skips videos >15 minutes
6. **File permissions**: Ensure write access to data/ and logs/ directories

## 🎯 Expected Results

### Per Video (10 minutes)
- **4-5 TikTok clips** (30-60 seconds each)
- **AI-generated captions** with hashtags
- **Embedded subtitles** in video
- **Optimal segments** detected automatically
- **Processing time**: ~2-3 minutes per video

### Daily Output (Free Tier)
- **25 videos processed**
- **100-125 clips generated**
- **Smart scheduling** for optimal posting times
- **Multi-account distribution**

## 🎬 Subtitle Features

### Automatic Caption Extraction
- Extracts Indonesian/English captions from YouTube
- Uses yt-dlp for reliable caption download
- Supports VTT format parsing
- Time-synchronized with video segments

### Modern TikTok-Style Subtitles
- **Teks putih bersih** tanpa efek warna yang mengganggu
- **5-8 kata per baris** untuk durasi natural
- **Background transparan hitam** dengan BorderStyle=3
- **Font modern Poppins SemiBold** ukuran 11
- **Posisi tengah bawah** dengan margin 15px
- **Format ASS** untuk kontrol penuh efek visual
- **Auto-timing presisi** sinkron dengan audio

### Enhanced Caption Generation
- Uses original transcript as context
- Generates more accurate TikTok captions
- Maintains video essence in Indonesian
- Smart hashtag generation

## 🔧 Testing

### Quick Test
```bash
# Test caption extraction
make transcript URL="https://youtube.com/watch?v=VIDEO_ID"

# Test modern subtitle generation
make modern-subtitle URL="https://youtube.com/watch?v=VIDEO_ID" OUTPUT="test.ass"

# Test full processing
./bin/cli -cmd process -url "https://youtube.com/watch?v=VIDEO_ID"

# Check results
ls -la data/temp/
cat data/posting_queue.json
```

### Expected Test Results
1. Transcript saved to `data/transcripts/`
2. Video clips with embedded subtitles in `data/temp/`
3. Enhanced captions in posting queue
4. Synchronized subtitle timing

## 📄 License

MIT License

---

**Auto Clipper dengan Subtitle Embedding - Siap untuk TikTok! 🎯**