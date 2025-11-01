# How to Test Auto Clipper

## 🚀 Quick Test

```bash
# 1. Check system status
./bin/cli -cmd health

# 2. Check for new videos
./bin/cli -cmd check-updates

# 3. View saved videos
cat data/videos.json

# 4. Check queue status
./bin/cli -cmd queue-status
```

## 📋 Complete Testing Guide

### 1. Basic Component Testing

```bash
# Test YouTube API connection
./bin/cli -cmd check-updates

# Test video filtering
cat logs/app.log | grep -E "(optimal|skipping|too)"

# Test file storage
ls -la data/
cat data/videos.json | jq '.'
```

### 2. Worker Processing Test

```bash
# Start worker (processes videos sequentially)
./bin/worker

# Monitor processing in another terminal
tail -f logs/app.log | grep -E "(processing|completed|error)"

# Check results
cat data/analysis_cache.json | jq '.'
cat data/posting_queue.json | jq '.'
```

### 3. Server API Testing

```bash
# Terminal 1: Start server
./bin/server

# Terminal 2: Test endpoints
curl http://localhost:8080/health
curl http://localhost:8080/api/queue/status
curl -X POST http://localhost:8080/api/check-updates
curl http://localhost:8080/metrics
```

### 4. End-to-End Testing

```bash
# Terminal 1: Server
make run

# Terminal 2: Worker  
make worker

# Terminal 3: Monitor logs
tail -f logs/app.log

# Terminal 4: Trigger processing
curl -X POST http://localhost:8080/api/check-updates
```

## 🔧 Testing Scenarios

### Test New Video Detection

```bash
# Clear existing videos
echo '{"videos":[]}' > data/videos.json

# Check for videos
./bin/cli -cmd check-updates

# Verify detection
cat data/videos.json | jq '.videos | length'
```

### Test Video Filtering

```bash
# Check logs for filtering decisions
cat logs/app.log | grep -E "(optimal|skipping|too short|too long)"

# Test different channel configs
# Edit config/channels.json with different duration limits
# Run check-updates again
```

### Test Rate Limiting (Gemini Free Tier)

```bash
# Process multiple videos to test rate limiting
./bin/worker

# Monitor rate limit handling
cat logs/app.log | grep -E "(rate limit|waiting|delay)"
```

## 📊 Monitoring During Tests

### Real-time Processing Progress

```bash
# Monitor all file changes
watch -n 2 'ls -la data/*.json'

# Complete progress monitor
watch -n 5 'echo "=== VIDEOS ===" && cat data/videos.json | jq ".videos | length" && echo "=== ANALYSIS CACHE ===" && cat data/analysis_cache.json | jq "keys | length" && echo "=== QUEUE ===" && cat data/posting_queue.json | jq ".queue | length" && echo "=== METRICS ===" && cat data/metrics.json | jq "."'

# Monitor processing logs
tail -f logs/app.log | grep -E "(processing|analyzing|completed|error|downloading)"

# Check video processing status
cat data/videos.json | jq '.videos[] | {id, title, status, processed}'

# Quick status check (one-liner)
echo "Videos: $(cat data/videos.json | jq '.videos | length'), Analysis: $(cat data/analysis_cache.json | jq 'keys | length'), Queue: $(cat data/posting_queue.json | jq '.queue | length')"
```

### Real-time Monitoring

```bash
# Application logs
tail -f logs/app.log

# System metrics
watch -n 5 'cat data/metrics.json | jq "."'

# Queue status
watch -n 10 'cat data/posting_queue.json | jq ".queue | length"'
```

### Check All JSON Files Progress

```bash
# Videos detected
cat data/videos.json | jq '.videos[] | {id, title, duration, status}'

# AI analysis results
cat data/analysis_cache.json | jq 'keys'

# Queue for posting
cat data/posting_queue.json | jq '.queue[] | {video_id, status, scheduled_at}'

# System metrics
cat data/metrics.json | jq '.'

# Publishing logs
cat data/posting_logs.json | jq '.'
```

### Health Checks

```bash
# System health
curl http://localhost:8081/health

# Component status
./bin/cli -cmd health

# File integrity
ls -la data/ && echo "All data files present"
```

## 🐛 Troubleshooting Tests

### Common Issues

```bash
# API key issues
grep -i "error" logs/app.log | grep -i "api"

# Duration parsing issues  
grep "duration.*0" logs/app.log

# File permission issues
ls -la data/ logs/
```

### Debug Commands

```bash
# Verbose logging
LOG_LEVEL=debug ./bin/cli -cmd check-updates

# Test specific video
./bin/cli -cmd process --url "https://youtube.com/watch?v=VIDEO_ID"

# Clear all data for fresh test
rm data/*.json && bash scripts/setup.sh
```

## ✅ Expected Results

### Processing Flow
1. **Video Detection** → `data/videos.json` (status: "pending")
2. **AI Analysis** → `data/analysis_cache.json` + video status: "analyzing"
3. **Segment Creation** → `data/posting_queue.json` + video status: "processed"
4. **Publishing** → `data/posting_logs.json`

### Successful Video Detection
- Videos appear in `data/videos.json`
- Logs show "optimal video found"
- Duration parsing works correctly

### Successful Processing  
- Analysis cache populated
- Queue items created
- No rate limit errors (free tier)
- Sequential processing with 12s delays

### Successful API Response
- Health endpoint returns 200
- Queue status shows items
- Metrics update correctly

## 🎯 Performance Testing

### Free Tier Limits
```bash
# Test daily limit (25 videos max)
# Monitor: data/metrics.json for daily counts
# Expected: Processing stops at 25 videos

# Test rate limiting (5 RPM)
# Monitor: logs for 12-second delays between requests
# Expected: No rate limit errors
```

### Memory Usage
```bash
# Monitor during processing
top -p $(pgrep -f "bin/worker")

# Expected: Low memory usage (<100MB)
```

## 📝 Test Checklist

- [ ] YouTube API connection works
- [ ] Video duration parsing correct
- [ ] Filtering logic working
- [ ] Videos saved to JSON
- [ ] Worker processes videos
- [ ] Rate limiting respected
- [ ] API endpoints respond
- [ ] Logs are readable
- [ ] No memory leaks
- [ ] Graceful error handling