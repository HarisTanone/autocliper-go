# 🎬 TikTok API Integration

## ✅ **Current Status**

### **Real TikTok API Implementation**
- ✅ **OAuth2 Flow** untuk mendapatkan access token
- ✅ **Video Upload API** dengan multipart upload
- ✅ **Async Processing** dengan status polling
- ✅ **Error Handling** dengan retry logic
- ✅ **Sandbox Support** untuk testing

### **Current Credentials**
```bash
TIKTOK_CLIENT_KEY=sbaw5dux8q417cjx98
TIKTOK_CLIENT_SECRET=CVzYxxO3LX4eHfAyjsybfMAITjFt7IBq
TIKTOK_ENVIRONMENT=sandbox
```

---

## 🔧 **Setup TikTok Account**

### **1. Get Access Token via OAuth**
```bash
# Start server
make run

# Open browser untuk connect TikTok account
http://localhost:8080/tiktok/auth?user_id=123456789

# Follow OAuth flow:
# 1. Redirect ke TikTok login
# 2. User login & authorize
# 3. Callback dengan access token
# 4. Token saved to accounts.json
```

### **2. Manual Token Setup**
Edit `config/accounts.json`:
```json
{
  "accounts": [
    {
      "id": "tiktok_user_123",
      "username": "@your_tiktok_username",
      "access_token": "YOUR_REAL_ACCESS_TOKEN",
      "refresh_token": "YOUR_REFRESH_TOKEN",
      "token_expires_at": "2024-12-31T23:59:59Z",
      "enabled": true
    }
  ]
}
```

---

## 🚀 **How It Works**

### **Video Upload Flow**
```
1. Initialize Upload → Get publish_id & upload_url
2. Upload Video File → Multipart upload to TikTok
3. Publish Video → Trigger processing
4. Poll Status → Wait for PUBLISHED status
5. Get Video ID → Return final video ID
```

### **API Implementation**
```go
// Real TikTok API client
realClient := tiktok.NewRealClient(clientKey, clientSecret, "sandbox", logger)

// Upload video with caption
response, err := realClient.UploadVideo(accessToken, videoPath, caption)
if err != nil {
    return err
}

// Success - video uploaded to TikTok
videoID := response.Data.VideoID
```

---

## 📊 **Testing**

### **Sandbox Mode**
```bash
# Current setup uses TikTok Sandbox
TIKTOK_ENVIRONMENT=sandbox

# Sandbox features:
- ✅ OAuth flow works
- ✅ Video upload API works  
- ✅ No real posting to TikTok
- ✅ Safe for testing
```

### **Production Mode**
```bash
# For real TikTok posting
TIKTOK_ENVIRONMENT=production

# Requirements:
- Real TikTok Developer App
- Production client credentials
- User consent for video.upload scope
```

---

## 🔄 **Current Behavior**

### **With Valid Access Token**
- ✅ **Real API calls** ke TikTok
- ✅ **Video upload** via multipart
- ✅ **Status polling** untuk completion
- ✅ **File cleanup** setelah berhasil
- ✅ **Error handling** dengan retry

### **Without Access Token**
- ✅ **Simulation mode** (development)
- ✅ **File cleanup** tetap jalan
- ✅ **Logging** untuk debugging
- ✅ **No errors** - graceful fallback

---

## 🎯 **Next Steps**

### **For Real TikTok Posting**
1. **Get Production Credentials**
   - Apply for TikTok Developer Account
   - Create production app
   - Get real client_key & client_secret

2. **User Authorization**
   - Users connect via OAuth flow
   - Grant video.upload permission
   - Store access tokens securely

3. **Switch to Production**
   ```bash
   TIKTOK_ENVIRONMENT=production
   TIKTOK_CLIENT_KEY=your_production_key
   TIKTOK_CLIENT_SECRET=your_production_secret
   ```

### **Current Testing**
```bash
# Test OAuth flow
curl "http://localhost:8080/tiktok/auth?user_id=123456789"

# Test video processing (will use simulation)
curl -X POST http://localhost:8080/api/process \
  -H "Content-Type: application/json" \
  -d '{"url": "https://youtube.com/watch?v=VIDEO_ID"}'

# Check results
curl http://localhost:8080/api/queue/status
```

---

## 🚨 **Important Notes**

### **Sandbox vs Production**
- **Sandbox**: Safe testing, no real posts
- **Production**: Real TikTok posts, needs approval

### **Access Token Management**
- Tokens expire (usually 24 hours)
- Refresh tokens untuk renewal
- Store securely in database/config

### **Rate Limits**
- TikTok has upload limits per user
- Implement proper rate limiting
- Handle 429 responses gracefully

### **Video Requirements**
- Format: MP4, MOV, WEBM
- Duration: 15s - 10min
- Size: Max 128MB
- Resolution: Min 540p, Max 4K

---

**🎬 TikTok API integration ready - connect your account to start real posting!**