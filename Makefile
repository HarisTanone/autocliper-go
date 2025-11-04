.PHONY: build run worker test clean docker-build docker-run logs

# Build all binaries
build:
	@mkdir -p bin
	go build -o bin/server cmd/server/main.go
	go build -o bin/worker cmd/worker/main.go
	go build -o bin/cli cmd/cli/main.go
	go build -o bin/transcript cmd/transcript/main.go

# Run server
run:
	go run cmd/server/main.go

# Run worker
worker:
	go run cmd/worker/main.go

# Test transcript extraction
transcript:
	go run cmd/transcript/main.go -url $(URL)

# Run tests
test:
	go test ./...

# Clean build files
clean:
	rm -rf bin/
	rm -rf data/temp/*

# Build Docker image
docker-build:
	docker build -t auto-clipper .

# Run Docker container
docker-run:
	docker run -d --env-file .env auto-clipper

# View logs
logs:
	tail -f logs/app.log