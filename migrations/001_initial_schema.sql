-- AutoClipper Database Schema for Supabase
-- Run this in Supabase SQL Editor

-- Users table (Telegram users)
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    telegram_id BIGINT UNIQUE NOT NULL,
    username VARCHAR(255),
    first_name VARCHAR(255),
    subscription_plan VARCHAR(50) DEFAULT 'free',
    credits_remaining INTEGER DEFAULT 5,
    credits_used_this_month INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- TikTok accounts table
CREATE TABLE tiktok_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT REFERENCES users(telegram_id) ON DELETE CASCADE,
    username VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    access_token TEXT,
    refresh_token TEXT,
    token_expires_at TIMESTAMP WITH TIME ZONE,
    topics TEXT[] DEFAULT '{}',
    posting_times TEXT[] DEFAULT '{}',
    timezone VARCHAR(50) DEFAULT 'Asia/Jakarta',
    max_posts_per_day INTEGER DEFAULT 4,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Videos table
CREATE TABLE videos (
    id VARCHAR(255) PRIMARY KEY, -- YouTube video ID
    user_id BIGINT REFERENCES users(telegram_id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    url TEXT NOT NULL,
    duration INTEGER NOT NULL,
    published_at TIMESTAMP WITH TIME ZONE,
    downloaded_at TIMESTAMP WITH TIME ZONE,
    original_file_path TEXT, -- Path to original downloaded video
    processed BOOLEAN DEFAULT false,
    clips_created INTEGER DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Video clips table
CREATE TABLE clips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    video_id VARCHAR(255) REFERENCES videos(id) ON DELETE CASCADE,
    segment_id INTEGER NOT NULL,
    file_path TEXT NOT NULL, -- Path to processed clip file
    subtitle_path TEXT, -- Path to subtitle file
    start_time VARCHAR(20) NOT NULL,
    end_time VARCHAR(20) NOT NULL,
    duration INTEGER NOT NULL,
    score DECIMAL(3,1),
    reason TEXT,
    caption TEXT,
    has_face BOOLEAN DEFAULT false,
    face_position VARCHAR(50),
    topic VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Scheduled posts table
CREATE TABLE scheduled_posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clip_id UUID REFERENCES clips(id) ON DELETE CASCADE,
    tiktok_account_id UUID REFERENCES tiktok_accounts(id) ON DELETE CASCADE,
    user_id BIGINT REFERENCES users(telegram_id) ON DELETE CASCADE,
    scheduled_time TIMESTAMP WITH TIME ZONE NOT NULL,
    caption TEXT NOT NULL,
    priority INTEGER DEFAULT 10,
    status VARCHAR(50) DEFAULT 'pending', -- pending, posted, failed, cancelled
    retry_count INTEGER DEFAULT 0,
    posted_at TIMESTAMP WITH TIME ZONE,
    tiktok_video_id VARCHAR(255),
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Processing queue table
CREATE TABLE processing_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    video_id VARCHAR(255) REFERENCES videos(id) ON DELETE CASCADE,
    user_id BIGINT REFERENCES users(telegram_id) ON DELETE CASCADE,
    status VARCHAR(50) DEFAULT 'pending', -- pending, processing, completed, failed
    priority INTEGER DEFAULT 10,
    retry_count INTEGER DEFAULT 0,
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Metrics table for analytics
CREATE TABLE metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    date DATE NOT NULL,
    videos_processed INTEGER DEFAULT 0,
    clips_created INTEGER DEFAULT 0,
    posts_published INTEGER DEFAULT 0,
    posts_failed INTEGER DEFAULT 0,
    avg_processing_time_seconds DECIMAL(10,2),
    active_users INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(date)
);

-- Indexes for performance
CREATE INDEX idx_users_telegram_id ON users(telegram_id);
CREATE INDEX idx_videos_user_id ON videos(user_id);
CREATE INDEX idx_videos_status ON videos(status);
CREATE INDEX idx_clips_video_id ON clips(video_id);
CREATE INDEX idx_scheduled_posts_status ON scheduled_posts(status);
CREATE INDEX idx_scheduled_posts_scheduled_time ON scheduled_posts(scheduled_time);
CREATE INDEX idx_processing_queue_status ON processing_queue(status);
CREATE INDEX idx_processing_queue_created_at ON processing_queue(created_at);

-- Row Level Security (RLS) policies
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE tiktok_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE videos ENABLE ROW LEVEL SECURITY;
ALTER TABLE clips ENABLE ROW LEVEL SECURITY;
ALTER TABLE scheduled_posts ENABLE ROW LEVEL SECURITY;
ALTER TABLE processing_queue ENABLE ROW LEVEL SECURITY;

-- Users can only access their own data
CREATE POLICY "Users can view own data" ON users FOR ALL USING (telegram_id = current_setting('app.current_user_id')::BIGINT);
CREATE POLICY "Users can view own accounts" ON tiktok_accounts FOR ALL USING (user_id = current_setting('app.current_user_id')::BIGINT);
CREATE POLICY "Users can view own videos" ON videos FOR ALL USING (user_id = current_setting('app.current_user_id')::BIGINT);
CREATE POLICY "Users can view own clips" ON clips FOR ALL USING (video_id IN (SELECT id FROM videos WHERE user_id = current_setting('app.current_user_id')::BIGINT));
CREATE POLICY "Users can view own posts" ON scheduled_posts FOR ALL USING (user_id = current_setting('app.current_user_id')::BIGINT);
CREATE POLICY "Users can view own queue" ON processing_queue FOR ALL USING (user_id = current_setting('app.current_user_id')::BIGINT);

-- Functions for updated_at timestamps
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_tiktok_accounts_updated_at BEFORE UPDATE ON tiktok_accounts FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_videos_updated_at BEFORE UPDATE ON videos FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_scheduled_posts_updated_at BEFORE UPDATE ON scheduled_posts FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_processing_queue_updated_at BEFORE UPDATE ON processing_queue FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert default user for testing
INSERT INTO users (telegram_id, username, first_name, subscription_plan, credits_remaining) 
VALUES (123456789, 'test_user', 'Test User', 'free', 100)
ON CONFLICT (telegram_id) DO NOTHING;