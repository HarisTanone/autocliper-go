package main

import (
	"autocliper/config"
	"autocliper/internal/scheduling"
	"autocliper/internal/storage"
	"autocliper/internal/utils"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	fmt.Println("Starting TikTok Auto-Poster Scheduler...")
	
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	
	logger := utils.SetupLogger(cfg.LogLevel)
	
	// Use Supabase REST API
	supabaseStore, err := storage.NewSupabaseREST(logger)
	if err != nil {
		logger.Error("Failed to initialize Supabase REST", slog.String("error", err.Error()))
		panic(err)
	}
	
	// Create cleanup service (placeholder for REST API)
	var cleanupService *storage.FileCleanupService
	// TODO: Implement cleanup service for REST API
	
	// Create scheduler and auto-poster
	scheduler := scheduling.NewScheduler(logger, storage.NewFileStore(logger))
	autoPoster := scheduling.NewAutoPoster(scheduler, logger, supabaseStore, cleanupService)
	
	// Setup context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		logger.Info("Shutdown signal received")
		cancel()
	}()
	
	logger.Info("TikTok Auto-Poster started",
		slog.String("environment", cfg.TikTokEnvironment),
		slog.String("client_key", cfg.TikTokClientKey[:8]+"..."))
	
	// Start auto-poster (this will run indefinitely)
	autoPoster.Start(ctx)
	
	logger.Info("TikTok Auto-Poster stopped")
}