.PHONY: build run worker test clean docker-build docker-run logs

# Build all binaries
build:
	@mkdir -p bin
	go build -o bin/server cmd/server/main.go
	go build -o bin/worker cmd/worker/main.go
	go build -o bin/cli cmd/cli/main.go
	go build -o bin/transcript cmd/transcript/main.go
	go build -o bin/modern-subtitle cmd/modern-subtitle/main.go
	go build -o bin/telegram-bot cmd/telegram-bot/main.go
	go build -o bin/scheduler cmd/scheduler/main.go
	go build -o bin/migrate cmd/migrate/main.go
	go build -o bin/test-supabase cmd/test-supabase/main.go
	go build -o bin/add-account cmd/add-account/main.go
	go build -o bin/test-whisper cmd/test-whisper/main.go

# Run server
run:
	go run cmd/server/main.go

# Run worker
worker:
	go run cmd/worker/main.go

# Test transcript extraction
transcript:
	go run cmd/transcript/main.go -url $(URL)

# Generate modern TikTok-style subtitles
modern-subtitle:
	go run cmd/modern-subtitle/main.go -url $(URL) -output $(OUTPUT)

# Run Telegram bot
telegram-bot:
	go run cmd/telegram-bot/main.go

# Run TikTok scheduler
scheduler:
	go run cmd/scheduler/main.go

# Database operations
migrate:
	go run cmd/migrate/main.go

# Setup Supabase database
db-setup: migrate
	@echo "Supabase database setup completed!"

# Test Supabase connection
db-test:
	go run cmd/test-supabase/main.go

# Test Whisper transcription
test-whisper:
	go run cmd/test-whisper/main.go $(VIDEO)

# Test PostgreSQL direct connection
db-test-pg:
	@go run -c 'package main; import ("database/sql"; "fmt"; "os"; _ "github.com/lib/pq"; "github.com/joho/godotenv"); func main() { godotenv.Load(); db, err := sql.Open("postgres", os.Getenv("DATABASE_URL")); if err != nil { panic(err) }; defer db.Close(); if err := db.Ping(); err != nil { panic(err) }; fmt.Println("✅ Database connection successful!") }' 2>/dev/null || echo "❌ Database connection failed. Check DATABASE_URL in .env"

# Run tests
test:
	go test ./...

# Clean build files
clean:
	rm -rf bin/
	rm -rf data/temp/*

# Install Whisper.cpp
install-whisper:
	./scripts/install_whisper.sh

# Complete setup
setup: install-whisper build
	@echo "Setup completed! Run 'make run' and 'make worker' to start."

# Build Docker image
docker-build:
	docker build -t auto-clipper .

# Run Docker container
docker-run:
	docker run -d --env-file .env auto-clipper

# View logs
logs:
	tail -f logs/app.log