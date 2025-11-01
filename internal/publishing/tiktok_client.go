package publishing

import (
	"context"
	"fmt"
	"log/slog"
	"autocliper/internal/storage"
)

type TikTokClient struct {
	clientKey    string
	clientSecret string
	logger       *slog.Logger
}

func NewTikTokClient(clientKey, clientSecret string, logger *slog.Logger) *TikTokClient {
	return &TikTokClient{
		clientKey:    clientKey,
		clientSecret: clientSecret,
		logger:       logger,
	}
}

func (tc *TikTokClient) PublishVideo(ctx context.Context, account storage.Account, videoPath, caption string) error {
	// Skip actual TikTok publishing for now since credentials not set up
	if tc.clientKey == "" || tc.clientKey == "your_client_key" {
		tc.logger.Info("TikTok publishing skipped (no credentials)",
			slog.String("account", account.Username),
			slog.String("video_path", videoPath),
			slog.String("caption", caption))
		return nil
	}
	
	// TODO: Implement actual TikTok API publishing
	tc.logger.Info("publishing to TikTok",
		slog.String("account", account.Username),
		slog.String("video_path", videoPath),
		slog.String("caption", caption))
	
	// Simulate publishing delay
	// time.Sleep(2 * time.Second)
	
	return fmt.Errorf("TikTok API not implemented yet")
}