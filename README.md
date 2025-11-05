# 🎬 Auto Clipper Tools - YouTube to TikTok (Golang)

Tools otomatis untuk mengambil konten dari YouTube, memproses dengan AI, dan memposting ke TikTok secara terjadwal dengan subtitle embedding.

**✨ Production Ready - Database integrated, trigger-based processing, modern subtitles!**

## 📚 **DOCUMENTATION NAVIGATION**

### **🚀 Getting Started**
- **[SETUP_CHECKLIST.md](SETUP_CHECKLIST.md)** - Complete production setup guide
- **[PRODUCTION_READINESS.md](PRODUCTION_READINESS.md)** - Current system status & readiness
- **[DATABASE_MIGRATION_COMPLETE.md](DATABASE_MIGRATION_COMPLETE.md)** - Database setup & migration

### **🔧 Technical Documentation**
- **[SUPABASE_SETUP.md](SUPABASE_SETUP.md)** - Database configuration & schema
- **[SUPABASE_READY.md](SUPABASE_READY.md)** - Database integration status
- **[TIKTOK_INTEGRATION.md](TIKTOK_INTEGRATION.md)** - TikTok API setup & OAuth
- **[MODERN_SUBTITLE.md](MODERN_SUBTITLE.md)** - Subtitle generation & embedding

### **📋 Project Management**
- **[TODO.md](TODO.md)** - Current tasks & priorities
- **[DEVELOPMENT_ROADMAP.md](DEVELOPMENT_ROADMAP.md)** - Long-term development plan

---

## 🚀 Quick Start

**📋 CRITICAL: Follow [SETUP_CHECKLIST.md](SETUP_CHECKLIST.md) for complete production setup!**

```bash
# Clone dan setup
git clone <repository-url>
cd autocliper

# Install dependencies
go mod download

# Setup environment (CRITICAL: Update with real API keys)
cp .env.example .env
# Edit .env dengan YouTube API, Gemini AI, Telegram Bot tokens

# Build
make build

# Test database connection
make db-test

# Start HTTP server (Terminal 1)
make run

# Start worker (Terminal 2)
make worker

# Process YouTube video via API (Terminal 3)
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=VIDEO_ID"}'
```

## 📋 Prerequisites

- Go 1.22+
- FFmpeg
- yt-dlp
- YouTube Data API key
- **Gemini AI API key (FREE TIER SUPPORTED!)**
- **Supabase PostgreSQL database** ✅
- **Telegram Bot Token** ✅
- TikTok Developer API credentials (sandbox/production)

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
# Edit .env dengan Supabase credentials
```

### 2. Setup Supabase Database
```bash
# Setup database schema
make db-setup

# Test connection
make db-test
```

### 3. Configure Channels
Edit `config/channels.json` - channels akan auto-filter video 5-15 menit untuk hasil optimal.

### 4. Configure TikTok Accounts
Edit `config/accounts.json` untuk multi-account posting.

## 📊 Usage

### Build & Run
```bash
make build    # Build all binaries
make run      # Run HTTP server
make worker   # Run background worker
```

### API Usage (Recommended)
```bash
# 1. Start services
make run      # Terminal 1: HTTP server
make worker   # Terminal 2: Background worker

# 2. Process YouTube video
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=VIDEO_ID"}'

# 3. Monitor progress
curl http://localhost:8080/api/queue/status
curl http://localhost:8080/health

# 4. Check results
ls -la data/temp/clip_*.mp4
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
POST /api/process              # Add YouTube URL to queue
```

### Process YouTube Video via API
```bash
# Add YouTube video to processing queue
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=VIDEO_ID"}'

# Response:
# {"status":"success","video_id":"VIDEO_ID","message":"Video added to queue"}

# Check queue status
curl http://localhost:8080/api/queue/status
# Response: {"total":1,"pending":1,"processed":0}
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
- **Worker**: Trigger-based processing optimized for efficiency
- **Storage**: Supabase PostgreSQL database with auto-cleanup
- **AI**: Gemini AI with smart rate limiting and caching
- **Processing**: Optimized for 5-15 minute videos (4-8 clips per video)
- **Subtitles**: Modern ASS format with extended time range
- **Trigger System**: Instant processing when videos added

## ✨ Fitur Utama

### **🎥 Video Processing**
- ✅ **Trigger-based processing** - Instant processing saat video ditambahkan
- ✅ **Modern TikTok-style subtitles** dengan ASS format
- ✅ **Extended subtitle range** - Percakapan lengkap tidak terpotong
- ✅ **AI segment detection** dengan Gemini 2.5 Flash
- ✅ **Auto-cropping** ke format TikTok (9:16)

### **🤖 AI Integration**
- ✅ **Gemini AI analysis** untuk segment detection
- ✅ **Smart caption generation** dengan context
- ✅ **Rate limiting** untuk free tier (5 RPM)
- ✅ **Caching system** untuk performa optimal

### **💾 Database & Storage**
- ✅ **Supabase PostgreSQL** dengan 8 tables
- ✅ **Multi-user support** dengan Row Level Security
- ✅ **Automatic file cleanup** menghemat 90%+ storage
- ✅ **Clips & scheduled posts** tracking

### **📱 User Interface**
- ✅ **Telegram Bot** dengan account selection
- ✅ **HTTP API** untuk manual processing
- ✅ **Real-time progress** monitoring
- ✅ **Multi-account TikTok** support

## 📁 Project Structure

```
autocliper/
├── cmd/                    # Entry points
│   ├── server/            # HTTP API server (port 8080)
│   ├── worker/            # Background processor (trigger-based)
│   ├── scheduler/         # Auto-posting daemon
│   ├── telegram-bot/      # Telegram bot interface
│   └── cli/               # CLI commands
├── config/                # Configuration files
│   ├── channels.json      # YouTube channels
│   └── accounts.json      # TikTok accounts
├── internal/              # Internal packages
│   ├── ai/               # Gemini AI integration
│   ├── processing/       # Sequential video processor
│   ├── storage/          # Supabase database operations
│   ├── telegram/         # Telegram bot logic
│   ├── tiktok/           # TikTok API & OAuth
│   └── subtitle/         # Modern subtitle generation
├── migrations/            # Database schema
├── data/                 # Runtime files (auto-cleanup)
└── docs/                 # Documentation files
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

### General Issues
1. **FFmpeg not found**: Install FFmpeg and ensure it's in PATH
2. **yt-dlp errors**: Update yt-dlp to latest version
3. **Gemini rate limits**: System auto-handles 5 RPM limit with 12s delays
4. **Daily quota exceeded**: Wait for next day (resets at 00:00 UTC)
5. **Video too long**: System auto-skips videos >15 minutes
6. **File permissions**: Ensure write access to data/ and logs/ directories

### API Issues
7. **Server not starting**: Check `.env` file exists and has valid config
8. **Connection refused**: Ensure server is running with `make run`
9. **Invalid YouTube URL**: Use format `https://youtube.com/watch?v=VIDEO_ID`
10. **Video not processing**: Check worker is running with `make worker`
11. **Queue status shows 0**: Add video first with `/api/process` endpoint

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

## 🚀 API Reference

### Available Endpoints

| Method | Endpoint | Description | Request Body |
|--------|----------|-------------|-------------|
| GET | `/health` | Health check | - |
| GET | `/api/queue/status` | Get queue status | - |
| POST | `/api/check-updates` | Check for new videos | - |
| POST | `/api/process` | Add YouTube URL to queue | `{"url": "youtube_url"}` |

### API Examples

#### 1. Add YouTube Video to Queue
```bash
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=dQw4w9WgXcQ"}'

# Response:
{
  "status": "success",
  "video_id": "dQw4w9WgXcQ",
  "message": "Video added to queue"
}
```

#### 2. Check Queue Status
```bash
curl http://localhost:8080/api/queue/status

# Response:
{
  "total": 2,
  "pending": 1,
  "processed": 1
}
```

#### 3. Health Check
```bash
curl http://localhost:8080/health

# Response:
{
  "status": "healthy",
  "timestamp": "2025-11-04T17:14:31+07:00"
}
```

### Supported YouTube URL Formats
- `https://youtube.com/watch?v=VIDEO_ID`
- `https://www.youtube.com/watch?v=VIDEO_ID`
- `https://youtu.be/VIDEO_ID`
- `https://youtube.com/watch?v=VIDEO_ID&t=123s`

### API Workflow
1. **Start Services**: `make run` (server) + `make worker` (processor)
2. **Send YouTube URL**: POST to `/api/process`
3. **Monitor Progress**: GET `/api/queue/status`
4. **Check Results**: Video clips with modern ASS subtitles in `data/temp/`

## 🎬 Advanced Subtitle System

### **Modern TikTok-Style Subtitles**
- **ASS Format** dengan kontrol penuh styling
- **Extended time range** - 3 detik buffer untuk percakapan lengkap
- **Font Poppins SemiBold** ukuran 11 dengan outline
- **Posisi tengah bawah** dengan margin optimal
- **Auto-fallback** ke SRT jika ASS generation gagal

### **Smart Caption Processing**
- **Context-aware generation** menggunakan original transcript
- **AI-enhanced captions** dengan Gemini integration
- **Hashtag optimization** untuk TikTok algorithm
- **Multi-language support** (Indonesian/English)

### **Technical Features**
- **VTT parsing** dari YouTube captions
- **Time synchronization** dengan video segments
- **Empty subtitle handling** - Process tanpa subtitle jika tidak ada
- **Debug logging** untuk troubleshooting

## 🔧 Testing & Usage

### **Production Testing (Recommended)**
```bash
# 1. Start all services
make run      # Terminal 1: HTTP Server (port 8080)
make worker   # Terminal 2: Background Worker (trigger-based)
make scheduler # Terminal 3: Auto-posting Scheduler

# 2. Process video via API (auto-triggers worker)
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=VIDEO_ID"}'

# 3. Monitor progress
curl http://localhost:8080/api/queue/status
curl http://localhost:8080/health

# 4. Check database results (clips & scheduled posts created)
```

### **Expected Results**
- ✅ **Instant processing** via trigger system
- ✅ **4-8 clips generated** dengan modern subtitles
- ✅ **Database entries** untuk clips & scheduled_posts
- ✅ **Auto-cleanup** files setelah processing
- ✅ **Scheduled posting** ke TikTok accounts

### **Development Testing**
```bash
# Test individual components
make transcript URL="https://youtube.com/watch?v=VIDEO_ID"
make db-test
./bin/cli -cmd health
```

## 📄 License

MIT License

---

## 📊 **Current System Status**

### **✅ Production Ready (95%)**
- **Database**: Supabase PostgreSQL dengan 8 tables
- **Processing**: Trigger-based dengan mutex protection
- **Subtitles**: Modern ASS format dengan extended range
- **API**: HTTP endpoints dengan auto-trigger
- **Storage**: Auto-cleanup menghemat 90%+ space

### **⚠️ Remaining 5%**
- TikTok production credentials (currently sandbox)
- Web dashboard untuk user management
- Payment system untuk subscriptions

---

## 🎯 **Next Steps**

1. **[Setup Production](SETUP_CHECKLIST.md)** - Complete setup guide
2. **[Check Status](PRODUCTION_READINESS.md)** - System readiness
3. **[TikTok Setup](TIKTOK_INTEGRATION.md)** - API integration
4. **[Development Plan](DEVELOPMENT_ROADMAP.md)** - Future roadmap

---

**🚀 AutoClipper - Production-Ready YouTube to TikTok Automation with Modern Subtitles!**