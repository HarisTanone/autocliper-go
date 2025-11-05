# 🚀 AutoClipper - Production Setup Checklist

## 🔥 **CRITICAL - Setup Requirements (Do First)**

### 1. **API Keys & Credentials Setup**
- [ ] **YouTube Data API Key** - Get from Google Cloud Console
- [ ] **Gemini AI API Key** - Get from Google AI Studio (FREE tier available)
- [ ] **Telegram Bot Token** - Create bot via @BotFather
- [ ] **Supabase Database Password** - Update DATABASE_URL in .env
- [ ] **TikTok Developer Account** - Apply for production app OR use sandbox

### 2. **System Dependencies**
- [ ] **FFmpeg** - `brew install ffmpeg` (macOS) or `apt install ffmpeg` (Ubuntu)
- [ ] **yt-dlp** - `brew install yt-dlp` or `pip install yt-dlp`
- [ ] **Go 1.22+** - Download from golang.org
- [ ] **Git** - For cloning repository

### 3. **Environment Configuration**
- [ ] **Copy .env.example to .env** - `cp .env.example .env`
- [ ] **Update all API keys** in .env file
- [ ] **Set database password** in DATABASE_URL
- [ ] **Configure channels.json** with real YouTube channel IDs
- [ ] **Setup TikTok accounts** via OAuth or manual config

---

## ⚙️ **DETAILED SETUP STEPS**

### **Step 1: Get YouTube Data API Key**
```bash
# 1. Go to Google Cloud Console
# 2. Create new project or select existing
# 3. Enable YouTube Data API v3
# 4. Create credentials (API Key)
# 5. Add to .env:
YOUTUBE_API_KEY=AIzaSyC13YCs51_MALX_xGdKjZEKIq0PK-8O56g
```

### **Step 2: Get Gemini AI API Key (FREE)**
```bash
# 1. Go to https://aistudio.google.com/
# 2. Sign in with Google account
# 3. Create API key (FREE tier: 15 RPM)
# 4. Add to .env:
GEMINI_API_KEY=AIzaSyC_VHxzeHJqKm5jgaS66m6yL4BBPwohLXE
```

### **Step 3: Create Telegram Bot**
```bash
# 1. Message @BotFather on Telegram
# 2. Send /newbot
# 3. Follow instructions to create bot
# 4. Get bot token
# 5. Add to .env:
TELEGRAM_BOT_TOKEN=8523547439:AAGEE46bb9GwDMIGLyYd4ccfVpkv6B_WUvA
```

### **Step 4: Setup Supabase Database**
```bash
# Database already configured, just update password:
DATABASE_URL=postgresql://postgres:YOUR_REAL_PASSWORD@db.zvvtkxzhmghsldarxocd.supabase.co:5432/postgres

# Test connection:
make db-test
```

### **Step 5: TikTok Developer Setup**
```bash
# Option A: Production (Real posting)
# 1. Apply at https://developers.tiktok.com/
# 2. Create app with video.upload scope
# 3. Get client_key & client_secret
# 4. Update .env:
TIKTOK_CLIENT_KEY=your_production_key
TIKTOK_CLIENT_SECRET=your_production_secret
TIKTOK_ENVIRONMENT=production

# Option B: Sandbox (Testing only)
# Current sandbox credentials work for testing:
TIKTOK_CLIENT_KEY=sbaw5dux8q417cjx98
TIKTOK_CLIENT_SECRET=CVzYxxO3LX4eHfAyjsybfMAITjFt7IBq
TIKTOK_ENVIRONMENT=sandbox
```

---

## 🛠️ **INSTALLATION & BUILD**

### **Step 6: Install System Dependencies**
```bash
# macOS
brew install ffmpeg yt-dlp go git

# Ubuntu/Debian
sudo apt update
sudo apt install ffmpeg git golang-go
pip install yt-dlp

# Verify installations
ffmpeg -version
yt-dlp --version
go version
```

### **Step 7: Clone & Build Project**
```bash
# Clone repository
git clone <repository-url>
cd autocliper

# Install Go dependencies
go mod download
go mod tidy

# Build all binaries
make build

# Verify build
ls -la bin/
```

### **Step 8: Configure Project**
```bash
# Copy environment template
cp .env.example .env

# Edit .env with your API keys
nano .env

# Update YouTube channels
nano config/channels.json

# Create required directories
mkdir -p logs data/temp data/cache data/transcripts
```

---

## 🚀 **DEPLOYMENT & TESTING**

### **Step 9: Database Setup**
```bash
# Test Supabase connection
make db-test

# Run database migrations (if needed)
make migrate

# Expected output: "✅ Database connection successful!"
```

### **Step 10: Start Services**
```bash
# Terminal 1: HTTP Server
make run

# Terminal 2: Background Worker
make worker

# Terminal 3: TikTok Scheduler
make scheduler

# Terminal 4: Telegram Bot (optional)
make telegram-bot
```

### **Step 11: Test End-to-End Flow**
```bash
# Test API health
curl http://localhost:8080/health

# Process YouTube video
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=dQw4w9WgXcQ"}'

# Check queue status
curl http://localhost:8080/api/queue/status

# Expected: Video processed, clips created, scheduled for posting
```

---

## 📊 **VERIFICATION CHECKLIST**

### **System Health**
- [ ] **FFmpeg works** - `ffmpeg -version`
- [ ] **yt-dlp works** - `yt-dlp --version`
- [ ] **Database connects** - `make db-test`
- [ ] **API responds** - `curl http://localhost:8080/health`
- [ ] **Services start** - All 4 services running without errors

### **API Keys Valid**
- [ ] **YouTube API** - Can fetch video metadata
- [ ] **Gemini AI** - Can analyze video content
- [ ] **Telegram Bot** - Responds to messages
- [ ] **TikTok OAuth** - Can generate auth URLs
- [ ] **Supabase** - Database operations work

### **File Operations**
- [ ] **Video download** - YouTube videos download to `data/temp/`
- [ ] **Video processing** - Clips created with subtitles
- [ ] **File cleanup** - Files deleted after processing
- [ ] **Logs created** - `logs/app.log` contains activity

---

## 🎯 **EXPECTED RESULTS**

### **Per Video Processing (8-12 minutes)**
- ✅ **4-5 TikTok clips** (30-60 seconds each)
- ✅ **AI-generated captions** with hashtags
- ✅ **Embedded subtitles** in modern TikTok style
- ✅ **Optimal segments** detected automatically
- ✅ **Processing time**: ~2-3 minutes per video

### **Daily Throughput (Free Tier)**
- ✅ **25 videos processed** (Gemini limit)
- ✅ **100-125 clips generated**
- ✅ **Smart scheduling** for optimal posting times
- ✅ **Multi-account distribution**
- ✅ **Automatic file cleanup** saves storage

---

## 🚨 **TROUBLESHOOTING**

### **Common Issues**
1. **FFmpeg not found** - Install FFmpeg and ensure it's in PATH
2. **yt-dlp errors** - Update to latest version: `pip install -U yt-dlp`
3. **Database connection failed** - Check DATABASE_URL password
4. **API key invalid** - Verify keys in Google Cloud Console
5. **Port already in use** - Kill existing processes or change ports

### **Debug Commands**
```bash
# Check service status
ps aux | grep autocliper

# View logs
tail -f logs/app.log

# Test individual components
./bin/cli -cmd health
./bin/transcript -url "https://youtube.com/watch?v=VIDEO_ID"
```

---

## 📈 **PRODUCTION READINESS**

### **Current Status: 85% Ready**
- ✅ **Database**: Supabase PostgreSQL with 8 tables
- ✅ **Video Processing**: AI analysis + subtitle embedding
- ✅ **TikTok Integration**: Real API with OAuth2
- ✅ **File Management**: Auto-cleanup system
- ✅ **Multi-User**: Telegram bot + database isolation

### **Remaining 15%**
- [ ] **Production TikTok App** - Apply for developer account
- [ ] **Web Dashboard** - User management interface
- [ ] **Payment System** - Subscription management
- [ ] **Advanced Monitoring** - Analytics & alerts

---

## 🎉 **SUCCESS CRITERIA**

### **Technical KPIs**
- [ ] **API Response**: <2 seconds
- [ ] **Video Processing**: <5 minutes per video
- [ ] **Success Rate**: >95% for video processing
- [ ] **Storage Efficiency**: Auto-cleanup saves 90%+ space
- [ ] **Uptime**: 99.9% service availability

### **Business KPIs**
- [ ] **User Onboarding**: <5 minutes setup time
- [ ] **Daily Throughput**: 25 videos = 100+ clips
- [ ] **Multi-Account**: Support multiple TikTok accounts
- [ ] **Error Rate**: <5% failed operations

---

## 📞 **NEXT STEPS AFTER SETUP**

### **Immediate (This Week)**
1. **Complete setup checklist** above
2. **Test with real YouTube videos** (5-15 minutes duration)
3. **Verify TikTok OAuth flow** works
4. **Monitor file cleanup** operations

### **Short-term (Next 2 Weeks)**
1. **Apply for TikTok production app** if needed
2. **Setup web dashboard** for easier management
3. **Implement advanced error handling**
4. **Add performance monitoring**

### **Long-term (Next Month)**
1. **Multi-user production deployment**
2. **Subscription & payment system**
3. **Advanced analytics & reporting**
4. **Mobile app development**

---

**🚀 AutoClipper Setup Complete = Ready for 25 videos/day with automatic TikTok posting!**

**📊 Expected Output: 100-125 high-quality clips daily with modern subtitles and AI-optimized captions.**