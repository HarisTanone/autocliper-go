# Auto Clipper Tools - YouTube to TikTok (Golang)

Tools otomatis untuk mengambil konten dari YouTube, memproses dengan AI, dan memposting ke TikTok secara terjadwal.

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
# Edit .env dengan API keys (Gemini free tier supported!)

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
- TikTok Developer API credentials (optional for testing)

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

### 2. API Keys (Free Tier Friendly)
```bash
# Gemini AI (FREE)
GEMINI_API_KEY=your_free_gemini_key
GEMINI_RATE_LIMIT_RPM=5          # Free tier: 5 requests/minute
GEMINI_RATE_LIMIT_RPD=25         # Free tier: 25 requests/day

# YouTube API (FREE)
YOUTUBE_API_KEY=your_youtube_key

# TikTok API (for publishing)
TIKTOK_CLIENT_KEY=your_tiktok_key
```

### 3. Optimal Video Duration
```bash
# Smart filtering for best results
MIN_VIDEO_DURATION_SECONDS=300   # 5 minutes
MAX_VIDEO_DURATION_SECONDS=900   # 15 minutes (optimal)
PREFERRED_DURATION_SECONDS=600   # 10 minutes (sweet spot)
```

### 4. Configure Channels
Edit `config/channels.json` - channels akan auto-filter video 5-15 menit untuk hasil optimal.

### 5. Configure TikTok Accounts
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
```

### API Endpoints
```bash
GET  /health                    # Health check
POST /api/check-updates         # Trigger video check
GET  /api/queue/status         # Queue status
```

## 🏗️ Architecture

- **Server**: HTTP API for manual triggers and monitoring
- **Worker**: Sequential processing optimized for free tier
- **Storage**: File-based JSON storage (no database required)
- **AI**: Gemini AI with smart rate limiting and caching
- **Processing**: Optimized for 5-15 minute videos (4-5 clips per video)
- **Free Tier**: 25 videos/day = 100-125 clips/day

## 📁 Project Structure

```
autocliper/
├── cmd/           # Entry points
├── config/        # Configuration files
├── internal/      # Internal packages
├── pkg/           # Shared packages
├── data/          # Runtime data files
└── logs/          # Log files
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

## 💡 Free Tier Tips

- **Best video length**: 8-12 minutes (optimal clips)
- **Processing time**: Videos processed sequentially with rate limiting
- **Cache usage**: Analysis cached for 7 days, captions permanent
- **Daily limit**: 25 videos max (Gemini free tier)
- **Upgrade when**: Need >25 videos/day or faster processing

## 🎯 Expected Results

### Per Video (10 minutes)
- **4-5 TikTok clips** (30-60 seconds each)
- **AI-generated captions** with hashtags
- **Optimal segments** detected automatically
- **Processing time**: ~2-3 minutes per video

### Daily Output (Free Tier)
- **25 videos processed**
- **100-125 clips generated**
- **Smart scheduling** for optimal posting times
- **Multi-account distribution**

## 📄 License

MIT License