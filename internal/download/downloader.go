package download

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"
)

type Downloader struct {
	logger  *slog.Logger
	tempDir string
}

func NewDownloader(logger *slog.Logger, tempDir string) *Downloader {
	return &Downloader{
		logger:  logger,
		tempDir: tempDir,
	}
}

func (d *Downloader) Download(ctx context.Context, videoURL, videoID string) (string, error) {
	outputPath := filepath.Join(d.tempDir, fmt.Sprintf("%s.%%(ext)s", videoID))
	
	cmd := exec.CommandContext(ctx, "yt-dlp",
		"-f", "best[height<=1080]",
		"-o", outputPath,
		videoURL,
	)
	
	d.logger.Info("starting download",
		slog.String("video_id", videoID),
		slog.String("url", videoURL))
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		d.logger.Error("download failed",
			slog.String("video_id", videoID),
			slog.String("error", err.Error()),
			slog.String("output", string(output)))
		return "", err
	}
	
	// Return the actual downloaded file path
	downloadedPath := filepath.Join(d.tempDir, fmt.Sprintf("%s.mp4", videoID))
	
	d.logger.Info("download completed",
		slog.String("video_id", videoID),
		slog.String("path", downloadedPath))
	
	return downloadedPath, nil
}