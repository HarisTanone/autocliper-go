FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o bin/server cmd/server/main.go
RUN go build -o bin/worker cmd/worker/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates ffmpeg python3 py3-pip
RUN pip3 install yt-dlp

WORKDIR /root/

COPY --from=builder /app/bin/ ./bin/
COPY --from=builder /app/config/ ./config/

RUN mkdir -p data logs data/temp data/cache

EXPOSE 8080 8081

CMD ["./bin/server"]