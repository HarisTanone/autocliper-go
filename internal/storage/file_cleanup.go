package storage

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

type FileCleanupService struct {
	store  *SupabaseStore
	logger *slog.Logger
}

func NewFileCleanupService(store *SupabaseStore, logger *slog.Logger) *FileCleanupService {
	return &FileCleanupService{
		store:  store,
		logger: logger,
	}
}

// CleanupPostedFiles removes video files after successful TikTok posting
func (fcs *FileCleanupService) CleanupPostedFiles(ctx context.Context) error {
	files, err := fcs.store.GetFilesToCleanup()
	if err != nil {
		return err
	}

	if len(files) == 0 {
		fcs.logger.Debug("No files to cleanup")
		return nil
	}

	fcs.logger.Info("Starting file cleanup", slog.Int("files_count", len(files)))

	var deletedCount int
	var errorCount int
	processedVideos := make(map[string]bool)

	for _, file := range files {
		if file.FilePath == "" {
			continue
		}

		// Check if file exists
		if _, err := os.Stat(file.FilePath); os.IsNotExist(err) {
			fcs.logger.Debug("File already deleted", slog.String("path", file.FilePath))
			continue
		}

		// Delete the file
		if err := os.Remove(file.FilePath); err != nil {
			fcs.logger.Error("Failed to delete file", 
				slog.String("path", file.FilePath),
				slog.String("error", err.Error()))
			errorCount++
			continue
		}

		fcs.logger.Info("File deleted successfully", 
			slog.String("path", file.FilePath),
			slog.String("type", file.FileType))
		deletedCount++

		// Mark video as processed for cleanup
		processedVideos[file.VideoID] = true
	}

	// Update database to clear file paths
	for videoID := range processedVideos {
		if err := fcs.store.MarkFilesAsDeleted(videoID); err != nil {
			fcs.logger.Error("Failed to update database after file deletion",
				slog.String("video_id", videoID),
				slog.String("error", err.Error()))
		}
	}

	fcs.logger.Info("File cleanup completed",
		slog.Int("deleted", deletedCount),
		slog.Int("errors", errorCount),
		slog.Int("videos_processed", len(processedVideos)))

	return nil
}

// CleanupTempFiles removes old temporary files (older than 24 hours)
func (fcs *FileCleanupService) CleanupTempFiles(tempDir string) error {
	if tempDir == "" {
		tempDir = "./data/temp"
	}

	cutoff := time.Now().Add(-24 * time.Hour)
	var deletedCount int

	err := filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Continue walking
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Delete files older than 24 hours
		if info.ModTime().Before(cutoff) {
			if err := os.Remove(path); err != nil {
				fcs.logger.Error("Failed to delete temp file",
					slog.String("path", path),
					slog.String("error", err.Error()))
			} else {
				fcs.logger.Debug("Deleted old temp file", slog.String("path", path))
				deletedCount++
			}
		}

		return nil
	})

	if err != nil {
		fcs.logger.Error("Error walking temp directory", slog.String("error", err.Error()))
		return err
	}

	if deletedCount > 0 {
		fcs.logger.Info("Temp file cleanup completed", slog.Int("deleted", deletedCount))
	}

	return nil
}

// StartCleanupScheduler runs file cleanup periodically
func (fcs *FileCleanupService) StartCleanupScheduler(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	fcs.logger.Info("File cleanup scheduler started", slog.Duration("interval", interval))

	for {
		select {
		case <-ticker.C:
			// Cleanup posted files
			if err := fcs.CleanupPostedFiles(ctx); err != nil {
				fcs.logger.Error("Posted files cleanup failed", slog.String("error", err.Error()))
			}

			// Cleanup old temp files
			if err := fcs.CleanupTempFiles("./data/temp"); err != nil {
				fcs.logger.Error("Temp files cleanup failed", slog.String("error", err.Error()))
			}

		case <-ctx.Done():
			fcs.logger.Info("File cleanup scheduler stopped")
			return
		}
	}
}