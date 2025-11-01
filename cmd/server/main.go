package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"autocliper/config"
	"autocliper/internal/utils"
	"autocliper/internal/storage"
	"autocliper/internal/monitoring"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	
	logger := utils.SetupLogger(cfg.LogLevel)
	store := storage.NewFileStore(logger)
	
	channels, err := config.LoadChannels()
	if err != nil {
		logger.Error("failed to load channels", slog.String("error", err.Error()))
		return
	}
	
	monitor, err := monitoring.NewYouTubeMonitor(cfg.YoutubeAPIKey, store, logger, channels)
	if err != nil {
		logger.Error("failed to create monitor", slog.String("error", err.Error()))
		return
	}
	
	// Setup HTTP server
	mux := http.NewServeMux()
	
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"healthy","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
	})
	
	mux.HandleFunc("/api/check-updates", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		err := monitor.CheckNewVideos(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"success"}`)
	})
	
	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: mux,
	}
	
	// Graceful shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		logger.Info("shutdown signal received")
		cancel()
		server.Shutdown(context.Background())
	}()
	
	logger.Info("server starting", slog.String("port", cfg.AppPort))
	
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		logger.Error("server error", slog.String("error", err.Error()))
	}
}