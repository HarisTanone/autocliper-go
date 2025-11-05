# 🗄️ Supabase Database Setup Guide

## 📋 Overview

AutoClipper sekarang menggunakan **Supabase PostgreSQL** sebagai database utama untuk:
- ✅ **Multi-user support** (Telegram users)
- ✅ **Scalable storage** untuk video, clips, dan scheduled posts
- ✅ **Automatic file cleanup** setelah posting berhasil
- ✅ **Real-time analytics** dan monitoring
- ✅ **Row Level Security** untuk data isolation

---

## 🚀 Quick Setup

### 1. **Create Supabase Project**
```bash
# 1. Go to https://supabase.com
# 2. Create new project
# 3. Wait for database to be ready (2-3 minutes)
# 4. Copy connection details
```

### 2. **Configure Environment**
```bash
# Copy and edit .env file
cp .env.example .env

# Add your Supabase credentials:
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=your_anon_key
SUPABASE_SERVICE_KEY=your_service_role_key
DATABASE_URL=postgresql://postgres:your_password@db.your-project.supabase.co:5432/postgres
```

### 3. **Run Database Migration**
```bash
# Install dependencies
go mod download

# Run migration
make migrate

# Or manually:
go run cmd/migrate/main.go
```

### 4. **Test Connection**
```bash
# Test database connection
make db-test

# Expected output:
# ✅ Database connection successful!
```

---

## 📊 Database Schema

### **Core Tables**

#### 1. **users** - Telegram Users
```sql
- telegram_id (BIGINT, PRIMARY KEY)
- username, first_name
- subscription_plan (free/premium/enterprise)
- credits_remaining, credits_used_this_month
- created_at, updated_at
```

#### 2. **videos** - YouTube Videos
```sql
- id (VARCHAR, YouTube video ID)
- user_id (BIGINT, FK to users)
- title, url, duration
- original_file_path (for cleanup)
- processed, clips_created, status
- created_at, updated_at
```

#### 3. **clips** - Processed Video Clips
```sql
- id (UUID, PRIMARY KEY)
- video_id (FK to videos)
- segment_id, file_path, subtitle_path
- start_time, end_time, duration, score
- caption, has_face, face_position, topic
- created_at
```

#### 4. **scheduled_posts** - TikTok Posting Queue
```sql
- id (UUID, PRIMARY KEY)
- clip_id (FK to clips)
- tiktok_account_id (FK to tiktok_accounts)
- user_id (FK to users)
- scheduled_time, caption, priority
- status (pending/posted/failed/cancelled)
- posted_at, tiktok_video_id, error_message
- created_at, updated_at
```

#### 5. **tiktok_accounts** - User TikTok Accounts
```sql
- id (UUID, PRIMARY KEY)
- user_id (FK to users)
- username, display_name
- access_token, refresh_token, token_expires_at
- topics[], posting_times[], timezone
- max_posts_per_day, enabled
- created_at, updated_at
```

---

## 🔄 File Cleanup System

### **Automatic Cleanup Flow**
1. **Video Processing**: Original video + clips disimpan di `data/temp/`
2. **TikTok Posting**: Setelah berhasil posting ke TikTok
3. **File Cleanup**: Otomatis hapus file original + clips
4. **Database Update**: Clear file paths dari database

### **Cleanup Configuration**
```go
// File cleanup setelah posting berhasil
func (tc *TikTokClient) PublishVideo() error {
    // ... TikTok API call ...
    
    // Trigger cleanup after successful posting
    if success && tc.cleanupService != nil {
        go tc.cleanupService.CleanupPostedFiles(ctx)
    }
    
    return nil
}
```

### **Manual Cleanup Commands**
```bash
# Cleanup posted files
curl -X POST http://localhost:8080/api/cleanup/posted

# Cleanup old temp files (>24h)
curl -X POST http://localhost:8080/api/cleanup/temp

# View cleanup status
curl http://localhost:8080/api/cleanup/status
```

---

## 🔧 Migration System

### **Running Migrations**
```bash
# Run all pending migrations
make migrate

# Check migration status
psql $DATABASE_URL -c "SELECT * FROM migrations ORDER BY executed_at;"
```

### **Creating New Migrations**
```bash
# Create new migration file
touch migrations/002_add_new_feature.sql

# Add SQL commands
echo "ALTER TABLE users ADD COLUMN new_field VARCHAR(255);" > migrations/002_add_new_feature.sql

# Run migration
make migrate
```

---

## 🔐 Security Features

### **Row Level Security (RLS)**
- ✅ Users can only access their own data
- ✅ Automatic data isolation by `telegram_id`
- ✅ Secure API endpoints with user context

### **Environment Security**
```bash
# Production .env example
DATABASE_URL=postgresql://postgres:STRONG_PASSWORD@db.project.supabase.co:5432/postgres
SUPABASE_SERVICE_KEY=eyJ...very_long_jwt_token...
```

---

## 📈 Performance Optimizations

### **Database Indexes**
```sql
-- Optimized queries for common operations
CREATE INDEX idx_videos_user_id ON videos(user_id);
CREATE INDEX idx_scheduled_posts_status ON scheduled_posts(status);
CREATE INDEX idx_scheduled_posts_scheduled_time ON scheduled_posts(scheduled_time);
```

### **Connection Pooling**
```go
// Optimized connection settings
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

---

## 🚨 Troubleshooting

### **Common Issues**

#### 1. **Connection Failed**
```bash
# Check DATABASE_URL format
echo $DATABASE_URL
# Should be: postgresql://postgres:password@db.project.supabase.co:5432/postgres

# Test connection
make db-test
```

#### 2. **Migration Errors**
```bash
# Check migrations table
psql $DATABASE_URL -c "SELECT * FROM migrations;"

# Reset migrations (DANGER: drops all data)
psql $DATABASE_URL -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
make migrate
```

#### 3. **RLS Policy Errors**
```bash
# Check current user context
psql $DATABASE_URL -c "SELECT current_setting('app.current_user_id', true);"

# Set user context for testing
psql $DATABASE_URL -c "SET app.current_user_id = '123456789';"
```

#### 4. **File Cleanup Issues**
```bash
# Check cleanup logs
tail -f logs/app.log | grep "cleanup"

# Manual cleanup
curl -X POST http://localhost:8080/api/cleanup/posted

# Check disk usage
du -sh data/temp/
```

---

## 📊 Monitoring & Analytics

### **Database Metrics**
```sql
-- Check table sizes
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables 
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Check active connections
SELECT count(*) as active_connections FROM pg_stat_activity;

-- Check recent activity
SELECT * FROM scheduled_posts WHERE created_at > NOW() - INTERVAL '1 day';
```

### **API Endpoints for Monitoring**
```bash
# Database health
curl http://localhost:8080/health/database

# Storage usage
curl http://localhost:8080/api/storage/usage

# User statistics
curl http://localhost:8080/api/stats/users

# Processing queue status
curl http://localhost:8080/api/queue/status
```

---

## 🎯 Migration from File Storage

### **Data Migration Steps**
```bash
# 1. Backup existing JSON files
cp -r data/ data_backup/

# 2. Setup Supabase database
make db-setup

# 3. Run data migration script (if needed)
go run scripts/migrate_json_to_db.go

# 4. Test new system
make test

# 5. Switch to database mode
# Update code to use SupabaseStore instead of FileStore
```

### **Rollback Plan**
```bash
# If issues occur, rollback to file storage
git checkout HEAD~1  # or specific commit
cp -r data_backup/* data/
make build && make run
```

---

## 🚀 Production Deployment

### **Environment Setup**
```bash
# Production .env
APP_ENV=production
DATABASE_URL=postgresql://postgres:PROD_PASSWORD@db.project.supabase.co:5432/postgres
SUPABASE_SERVICE_KEY=eyJ...production_key...

# Enable connection pooling
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=300s
```

### **Backup Strategy**
```bash
# Daily database backup
pg_dump $DATABASE_URL > backup_$(date +%Y%m%d).sql

# Automated backup with cron
0 2 * * * pg_dump $DATABASE_URL | gzip > /backups/autocliper_$(date +\%Y\%m\%d).sql.gz
```

---

**🎉 Supabase integration completed! Your AutoClipper now has scalable database storage with automatic file cleanup.**