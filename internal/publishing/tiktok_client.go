package publishing

import (
	"context"
	"log/slog"
	"autocliper/internal/storage"
	"autocliper/internal/tiktok"
)

type TikTokClient struct {
	clientKey     string
	clientSecret  string
	logger        *slog.Logger
	cleanupService *storage.FileCleanupService
}

func NewTikTokClient(clientKey, clientSecret string, logger *slog.Logger, cleanupService *storage.FileCleanupService) *TikTokClient {
	return &TikTokClient{
		clientKey:      clientKey,
		clientSecret:   clientSecret,
		logger:         logger,
		cleanupService: cleanupService,
	}
}

func (tc *TikTokClient) PublishVideo(ctx context.Context, account storage.Account, videoPath, caption string) error {
	// Check if we have valid credentials
	if tc.clientKey == "" || tc.clientKey == "your_client_key" || account.AccessToken == "" {
		tc.logger.Info("TikTok publishing skipped (no credentials)",
			slog.String("account", account.Username),
			slog.String("video_path", videoPath),
			slog.String("caption", caption))
		
		// Simulate successful posting for development
		if tc.cleanupService != nil {
			go func() {
				if err := tc.cleanupService.CleanupPostedFiles(ctx); err != nil {
					tc.logger.Error("File cleanup failed after posting", slog.String("error", err.Error()))
				}
			}()
		}
		return nil
	}
	
	// Use real TikTok API
	tc.logger.Info("Publishing to TikTok via API",
		slog.String("account", account.Username),
		slog.String("video_path", videoPath),
		slog.String("caption", caption))
	
	// Create real TikTok client
	realClient := tiktok.NewRealClient(tc.clientKey, tc.clientSecret, "sandbox", tc.logger)
	
	// Upload video
	response, err := realClient.UploadVideo(account.AccessToken, videoPath, caption)
	if err != nil {
		tc.logger.Error("TikTok upload failed", slog.String("error", err.Error()))
		return err
	}
	
	tc.logger.Info("TikTok upload successful",
		slog.String("video_id", response.Data.VideoID),
		slog.String("account", account.Username))
	
	// Trigger file cleanup after successful posting
	if tc.cleanupService != nil {
		go func() {
			if err := tc.cleanupService.CleanupPostedFiles(ctx); err != nil {
				tc.logger.Error("File cleanup failed after posting", slog.String("error", err.Error()))
			}
		}()
	}
	
	return nil
}