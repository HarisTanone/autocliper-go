# Auto Clipper Tools - YouTube to TikTok (Golang)

Tools otomatis untuk mengambil konten dari YouTube, memproses dengan AI, dan memposting ke TikTok secara terjadwal.

## 📋 Daftar Isi
- [Overview](#overview)
- [Fitur Utama](#fitur-utama)
- [Arsitektur Sistem](#arsitektur-sistem)
- [Alur Kerja Detail](#alur-kerja-detail)
- [Tech Stack](#tech-stack)
- [Struktur Project](#struktur-project)
- [Setup & Instalasi](#setup--instalasi)
- [Konfigurasi](#konfigurasi)
- [Penggunaan](#penggunaan)
- [Monitoring & Logging](#monitoring--logging)

## 🎯 Overview

Sistem ini secara otomatis mengkonversi video YouTube panjang menjadi clips TikTok vertikal yang dioptimalkan, lengkap dengan analisis AI untuk menentukan segment terbaik dan jadwal posting optimal. Dibangun dengan Golang untuk performa tinggi dan resource efficiency.

## ✨ Fitur Utama

- ✅ Monitoring otomatis channel YouTube untuk video baru
- ✅ Analisis video menggunakan Gemini AI
- ✅ Deteksi segment viral/menarik secara otomatis
- ✅ Auto-cropping dengan face/object tracking
- ✅ Resize otomatis ke format TikTok (9:16)
- ✅ Generate caption otomatis dengan AI
- ✅ Penjadwalan posting berdasarkan analisis AI
- ✅ Multi-account TikTok support
- ✅ Multi-source YouTube channel
- ✅ Retry mechanism untuk proses yang gagal
- ✅ File-based storage (no database needed)
- ✅ Concurrent processing dengan goroutines
- ✅ Low memory footprint

## 🏗️ Arsitektur Sistem

```
┌─────────────────┐
│  YouTube API    │
│  (Source)       │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Video Monitor  │ ◄── Cron Job (Check new videos)
│  Service        │     State: videos.json
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Download       │
│  Service        │ (yt-dlp via exec)
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  AI Analysis    │ ◄── Gemini API
│  Service        │     Cache: analysis_cache.json
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Video          │ ◄── FFmpeg via exec
│  Processing     │     (Cut, crop, resize, tracking)
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Caption        │ ◄── Gemini API
│  Generator      │     Cache: captions_cache.json
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Scheduling     │
│  Service        │ Queue: posting_queue.json
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  TikTok API     │ ◄── Multi-account posting
│  Publisher      │     Logs: posting_logs.json
└─────────────────┘
```

## 🔄 Alur Kerja Detail

### 1. **Video Monitoring & Acquisition**
- **1.1** Ticker goroutine memeriksa channel YouTube setiap X menit
- **1.2** Deteksi video baru melalui YouTube Data API v3
- **1.3** Validasi video (durasi, tipe konten, dll)
- **1.4** Download video dengan yt-dlp via `exec.Command`
- **1.5** Extract metadata dan simpan ke `videos.json`
- **1.6** Trigger worker goroutine untuk processing

### 2. **AI Analysis & Segment Detection**
- **2.1** HTTP client ke Gemini AI
- **2.2** Analisis konten untuk segment detection
- **2.3** Cache hasil ke `analysis_cache.json`
- **2.4** Generate JSON output:
```json
{
  "video_id": "youtube_video_id",
  "title": "Original Title",
  "analyzed_at": "2024-01-15T10:30:00Z",
  "segments": [
    {
      "id": 1,
      "start_time": "00:02:15",
      "end_time": "00:02:45",
      "duration": 30,
      "score": 9.2,
      "reason": "Hook kuat, emotional peak",
      "suggested_caption": "Caption suggestion",
      "has_face": true,
      "face_position": "center",
      "topic": "motivasi"
    }
  ],
  "posting_schedule": [
    {
      "segment_id": 1,
      "optimal_time": "2024-01-15T19:00:00Z",
      "reason": "Peak engagement time"
    }
  ]
}
```

### 3. **Video Processing & Editing**
- **3.1** Worker pool dengan buffered channels
- **3.2** FFmpeg processing via `exec.Command`
- **3.3** Face detection dengan OpenCV wrapper (CGo)
- **3.4** Auto-crop & resize ke 9:16
- **3.5** Export hasil ke temp directory
- **3.6** Cleanup dengan defer statements

### 4. **Caption Generation**
- **4.1** Concurrent API calls ke Gemini
- **4.2** Generate multiple caption variants
- **4.3** Cache hasil ke `captions_cache.json`
- **4.4** Validasi dengan regex

### 5. **Queue Management & Scheduling**
- **5.1** Write ke `posting_queue.json` dengan file lock
- **5.2** Priority queue implementation
- **5.3** Time-based scheduling dengan `time.Ticker`
- **5.4** Retry dengan exponential backoff

### 6. **TikTok Publishing**
- **6.1** HTTP client dengan OAuth2
- **6.2** Multipart upload
- **6.3** Async publishing dengan goroutines
- **6.4** Log hasil ke `posting_logs.json`
- **6.5** Cleanup files setelah berhasil

### 7. **Monitoring & Analytics**
- **7.1** Write metrics ke `metrics.json`
- **7.2** HTTP endpoint untuk health check
- **7.3** Structured logging dengan `log/slog`
- **7.4** Alert via webhook

### 8. **Automation & Maintenance**
- **8.1** Ticker goroutines untuk scheduled tasks
- **8.2** Graceful shutdown dengan context
- **8.3** Auto-restart dengan supervisor
- **8.4** File rotation dengan `lumberjack`

## 🛠️ Tech Stack

### Core
- **Go 1.22+** - Main language
- **Goroutines & Channels** - Concurrency
- **Context** - Cancellation & timeout
- **sync.Mutex** - File lock untuk concurrent writes
- **time.Ticker** - Scheduling

### Video Processing
- **FFmpeg** - Via `os/exec`
- **yt-dlp** - Via `os/exec`
- **gocv** - OpenCV wrapper untuk face detection

### HTTP & APIs
- **net/http** - HTTP client & server
- **google.golang.org/api/youtube/v3** - YouTube API
- **OAuth2** - TikTok authentication
- **encoding/json** - JSON parsing

### Utilities
- **github.com/joho/godotenv** - .env loading
- **github.com/robfig/cron/v3** - Cron scheduling
- **gopkg.in/natefinch/lumberjack.v2** - Log rotation
- **github.com/spf13/viper** - Configuration
- **log/slog** - Structured logging

### Infrastructure
- **Docker** - Containerization
- **Supervisor** - Process management

## 📁 Struktur Project

```
auto-clipper/
├── .env.example
├── .gitignore
├── Dockerfile
├── go.mod
├── go.sum
├── README.md
├── Makefile
│
├── cmd/
│   ├── server/
│   │   └── main.go              # HTTP server entry point
│   ├── worker/
│   │   └── main.go              # Background worker entry point
│   └── cli/
│       └── main.go              # CLI commands
│
├── config/
│   ├── accounts.json            # TikTok accounts
│   ├── channels.json            # YouTube channels
│   └── config.go                # Config loader
│
├── internal/
│   ├── monitoring/
│   │   ├── youtube_monitor.go   # Check new videos
│   │   └── health.go            # Health check
│   │
│   ├── download/
│   │   └── downloader.go        # yt-dlp wrapper
│   │
│   ├── ai/
│   │   ├── gemini_client.go     # Gemini API client
│   │   ├── analyzer.go          # Video analysis
│   │   └── caption_gen.go       # Caption generation
│   │
│   ├── processing/
│   │   ├── cutter.go            # Video cutting
│   │   ├── tracker.go           # Face tracking
│   │   ├── cropper.go           # Auto-crop
│   │   └── worker_pool.go       # Worker pool
│   │
│   ├── publishing/
│   │   ├── tiktok_client.go     # TikTok API
│   │   ├── scheduler.go         # Scheduling logic
│   │   └── queue.go             # Queue management
│   │
│   ├── storage/
│   │   ├── file_store.go        # JSON file operations
│   │   ├── cache.go             # Caching layer
│   │   └── models.go            # Data structures
│   │
│   └── utils/
│       ├── logger.go            # Logger setup
│       ├── helpers.go           # Helper functions
│       └── validators.go        # Validation
│
├── pkg/
│   └── ffmpeg/
│       └── wrapper.go           # FFmpeg wrapper
│
├── scripts/
│   ├── setup.sh                 # Initial setup
│   ├── start.sh                 # Start services
│   └── build.sh                 # Build script
│
├── data/
│   ├── videos.json              # Video state tracking
│   ├── analysis_cache.json      # AI analysis cache
│   ├── captions_cache.json      # Caption cache
│   ├── posting_queue.json       # Publishing queue
│   ├── posting_logs.json        # Publishing logs
│   ├── metrics.json             # Metrics data
│   ├── temp/                    # Temporary video files
│   └── cache/                   # General cache
│
└── logs/
    ├── app.log
    ├── error.log
    └── worker.log
```

## 🚀 Setup & Instalasi

### Prerequisites
- Go 1.22+
- FFmpeg
- yt-dlp
- Docker (optional)
- OpenCV (untuk face tracking)

### Instalasi

```bash
# Clone repository
git clone https://github.com/yourusername/auto-clipper.git
cd auto-clipper

# Install dependencies
go mod download

# Install FFmpeg
# Ubuntu/Debian:
sudo apt install ffmpeg

# macOS:
brew install ffmpeg

# Install yt-dlp
pip install yt-dlp
# atau
brew install yt-dlp

# Copy environment variables
cp .env.example .env

# Edit konfigurasi
nano .env
nano config/channels.json
nano config/accounts.json

# Build
make build

# Run
make run

# Atau dengan Docker
docker build -t auto-clipper .
docker run -d --env-file .env auto-clipper
```

## ⚙️ Konfigurasi

### 1. Environment Variables (.env)

```bash
# Application
APP_ENV=production
APP_PORT=8080
LOG_LEVEL=info

# YouTube API
YOUTUBE_API_KEY=your_youtube_api_key

# Gemini AI
GEMINI_API_KEY=your_gemini_api_key
GEMINI_MODEL=gemini-1.5-pro

# TikTok API
TIKTOK_CLIENT_KEY=your_client_key
TIKTOK_CLIENT_SECRET=your_client_secret

# Processing Settings
MAX_WORKERS=5
MAX_CONCURRENT_DOWNLOADS=3
VIDEO_QUALITY=1080p
TEMP_DIR=./data/temp
CACHE_DIR=./data/cache

# Scheduling
CHECK_INTERVAL_MINUTES=60
CLEANUP_INTERVAL_HOURS=24
RETRY_ATTEMPTS=3
RETRY_DELAY_SECONDS=300

# File Storage
DATA_DIR=./data
VIDEOS_FILE=./data/videos.json
ANALYSIS_CACHE_FILE=./data/analysis_cache.json
CAPTIONS_CACHE_FILE=./data/captions_cache.json
QUEUE_FILE=./data/posting_queue.json
LOGS_FILE=./data/posting_logs.json
METRICS_FILE=./data/metrics.json

# Monitoring
ENABLE_METRICS=true
HEALTH_CHECK_PORT=8081
ALERT_WEBHOOK_URL=https://hooks.slack.com/services/YOUR/WEBHOOK
```

### 2. YouTube Channels Config (config/channels.json)

```json
{
  "channels": [
    {
      "id": "channel_1",
      "youtube_id": "UCxxxxxxxxxxxxxx",
      "name": "Channel Motivasi",
      "target_accounts": ["tiktok_motivasi_1", "tiktok_motivasi_2"],
      "topic": "motivasi",
      "enabled": true,
      "min_duration": 300,
      "max_duration": 3600,
      "check_interval_minutes": 60
    },
    {
      "id": "channel_2",
      "youtube_id": "UCyyyyyyyyyyyyyy",
      "name": "Channel Bisnis",
      "target_accounts": ["tiktok_bisnis_1"],
      "topic": "bisnis",
      "enabled": true,
      "min_duration": 600,
      "max_duration": 7200,
      "check_interval_minutes": 120
    }
  ]
}
```

### 3. TikTok Accounts Config (config/accounts.json)

```json
{
  "accounts": [
    {
      "id": "tiktok_motivasi_1",
      "username": "@motivasiharianid",
      "access_token": "your_access_token_here",
      "refresh_token": "your_refresh_token_here",
      "token_expires_at": "2024-12-31T23:59:59Z",
      "topics": ["motivasi", "inspirasi"],
      "posting_times": ["07:00", "12:00", "19:00", "21:00"],
      "timezone": "Asia/Jakarta",
      "max_posts_per_day": 4,
      "enabled": true
    },
    {
      "id": "tiktok_bisnis_1",
      "username": "@tipsbisnisku",
      "access_token": "your_access_token_here",
      "refresh_token": "your_refresh_token_here",
      "token_expires_at": "2024-12-31T23:59:59Z",
      "topics": ["bisnis", "entrepreneur"],
      "posting_times": ["08:00", "13:00", "20:00"],
      "timezone": "Asia/Jakarta",
      "max_posts_per_day": 3,
      "enabled": true
    }
  ]
}
```

## 📊 Penggunaan

### Build & Run

```bash
# Build all
make build

# Build specific
go build -o bin/server cmd/server/main.go
go build -o bin/worker cmd/worker/main.go
go build -o bin/cli cmd/cli/main.go

# Run server (HTTP API)
./bin/server

# Run worker (background processing)
./bin/worker

# Run with hot reload (development)
go run cmd/server/main.go
```

### CLI Commands

```bash
# Process specific YouTube video
./bin/cli process --url "https://youtube.com/watch?v=xxxxx"

# Check for new videos manually
./bin/cli check-updates

# Process pending queue
./bin/cli process-queue

# Test TikTok posting
./bin/cli test-publish --account tiktok_motivasi_1

# View queue status
./bin/cli queue-status

# Clear cache
./bin/cli clear-cache

# Health check
./bin/cli health
```

### HTTP API Endpoints

```bash
# Health check
curl http://localhost:8080/health

# Metrics
curl http://localhost:8080/metrics

# Queue status
curl http://localhost:8080/api/queue/status

# Trigger manual check
curl -X POST http://localhost:8080/api/check-updates

# Get video info
curl http://localhost:8080/api/videos/{video_id}

# Retry failed job
curl -X POST http://localhost:8080/api/retry/{job_id}
```

### Makefile Commands

```bash
make build        # Build binaries
make run          # Run server
make worker       # Run worker
make test         # Run tests
make clean        # Clean build files
make docker-build # Build Docker image
make docker-run   # Run Docker container
make logs         # View logs
```

## 📈 Monitoring & Logging

### Logs
Menggunakan structured logging dengan `log/slog`:

```go
logger.Info("processing video",
    slog.String("video_id", videoID),
    slog.Int("segment_count", len(segments)),
    slog.Duration("duration", duration))
```

Logs disimpan di:
- `logs/app.log` - Application logs
- `logs/error.log` - Error logs
- `logs/worker.log` - Worker logs

### Metrics
File `data/metrics.json` berisi:
```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "videos_processed": 150,
  "clips_created": 450,
  "posts_published": 420,
  "posts_failed": 5,
  "avg_processing_time_seconds": 45.5,
  "cache_hit_rate": 0.85,
  "active_workers": 5,
  "queue_size": 12
}
```

### Health Check
```bash
curl http://localhost:8081/health
```

Response:
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "uptime_seconds": 86400,
  "workers_active": 5,
  "queue_size": 12,
  "last_check": "2024-01-15T10:29:00Z"
}
```

## 🔧 Data Storage Format

### videos.json
```json
{
  "videos": [
    {
      "id": "youtube_video_id",
      "title": "Video Title",
      "channel_id": "channel_1",
      "url": "https://youtube.com/watch?v=xxxxx",
      "duration": 1800,
      "published_at": "2024-01-15T10:00:00Z",
      "downloaded_at": "2024-01-15T10:30:00Z",
      "processed": true,
      "clips_created": 6,
      "status": "completed"
    }
  ]
}
```

### posting_queue.json
```json
{
  "queue": [
    {
      "id": "queue_item_1",
      "video_id": "youtube_video_id",
      "segment_id": 1,
      "clip_path": "./data/temp/clip_1.mp4",
      "caption": "Amazing content! #motivation #success",
      "account_id": "tiktok_motivasi_1",
      "scheduled_at": "2024-01-15T19:00:00Z",
      "priority": 10,
      "status": "pending",
      "retry_count": 0,
      "created_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

## 🚨 Error Handling

### Retry Logic
```go
func (p *Publisher) PublishWithRetry(ctx context.Context, item *QueueItem) error {
    var err error
    for i := 0; i < maxRetries; i++ {
        if err = p.Publish(ctx, item); err == nil {
            return nil
        }
        
        backoff := time.Duration(math.Pow(2, float64(i))) * time.Second
        logger.Warn("publish failed, retrying",
            slog.Int("attempt", i+1),
            slog.Duration("backoff", backoff),
            slog.String("error", err.Error()))
        
        time.Sleep(backoff)
    }
    return fmt.Errorf("failed after %d retries: %w", maxRetries, err)
}
```

### Graceful Shutdown
```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    
    go func() {
        <-sigChan
        logger.Info("shutdown signal received")
        cancel()
    }()
    
    // Run services
    if err := runServices(ctx); err != nil {
        logger.Error("service error", slog.String("error", err.Error()))
    }
}
```

## 🎯 Performance Tips

1. **Worker Pool Size**: Sesuaikan `MAX_WORKERS` dengan CPU cores
2. **File Caching**: Enable cache untuk AI results
3. **Concurrent Downloads**: Batasi `MAX_CONCURRENT_DOWNLOADS` untuk bandwidth
4. **Memory Management**: Use `defer` untuk cleanup
5. **Channel Buffering**: Buffer channels untuk reduce goroutine blocking
6. **Context Timeout**: Set appropriate timeout untuk operations
7. **File Locks**: Minimize lock duration untuk concurrent writes
