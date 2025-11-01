#!/bin/bash

echo "Setting up Auto Clipper Tools..."

# Create directories
mkdir -p data/temp data/cache logs

# Initialize data files
echo '{"videos":[]}' > data/videos.json
echo '{"queue":[]}' > data/posting_queue.json
echo '{}' > data/analysis_cache.json
echo '{}' > data/captions_cache.json
echo '[]' > data/posting_logs.json
echo '{}' > data/metrics.json

# Set permissions
chmod +x scripts/*.sh

echo "Setup completed!"
echo "Next steps:"
echo "1. Copy .env.example to .env and configure"
echo "2. Update config/channels.json with your YouTube channels"
echo "3. Update config/accounts.json with your TikTok accounts"
echo "4. Run 'make build' to build binaries"