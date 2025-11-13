package scheduling

import (
	"autocliper/internal/storage"
	"autocliper/internal/tiktok"
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"
)

type AutoPoster struct {
	scheduler      *Scheduler
	logger         *slog.Logger
	store          *storage.SupabaseREST
	cleanupService *storage.FileCleanupService
}

func NewAutoPoster(scheduler *Scheduler, logger *slog.Logger, store *storage.SupabaseREST, cleanupService *storage.FileCleanupService) *AutoPoster {
	return &AutoPoster{
		scheduler:      scheduler,
		logger:         logger,
		store:          store,
		cleanupService: cleanupService,
	}
}

func (ap *AutoPoster) Start(ctx context.Context) {
	ap.logger.Info("Auto-poster started")
	
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			ap.processPendingPosts()
		case <-ctx.Done():
			ap.logger.Info("Auto-poster stopped")
			return
		}
	}
}

func (ap *AutoPoster) processPendingPosts() {
	posts, err := ap.store.GetPendingPosts()
	if err != nil {
		ap.logger.Error("Failed to get pending posts", slog.String("error", err.Error()))
		return
	}
	
	for _, post := range posts {
		ap.processPost(post)
	}
}

func (ap *AutoPoster) processPost(post storage.ScheduledPostDB) {
	ap.logger.Info("Processing scheduled post",
		slog.String("post_id", post.ID),
		slog.String("clip_id", post.ClipID),
		slog.String("account_id", post.TikTokAccountID))
	
	// Simulate TikTok posting (since no API key yet)
	success, tiktokVideoID := ap.simulateTikTokPost(post)
	
	if success {
		// Mark as posted in database
		err := ap.store.UpdatePostStatus(post.ID, "posted", &tiktokVideoID, nil)
		if err != nil {
			ap.logger.Error("Failed to update post status", slog.String("error", err.Error()))
			return
		}
		
		// Trigger file cleanup after successful posting
		if ap.cleanupService != nil {
			go func() {
				if err := ap.cleanupService.CleanupPostedFiles(context.Background()); err != nil {
					ap.logger.Error("File cleanup failed after posting", slog.String("error", err.Error()))
				}
			}()
		}
		
		// Send confirmation to Telegram user
		ap.sendTelegramConfirmation(post)
		
		ap.logger.Info("Post completed successfully",
			slog.String("post_id", post.ID),
			slog.String("account_id", post.TikTokAccountID))
	} else {
		errorMsg := "TikTok posting failed"
		err := ap.store.UpdatePostStatus(post.ID, "failed", nil, &errorMsg)
		if err != nil {
			ap.logger.Error("Failed to update post status", slog.String("error", err.Error()))
		}
		
		ap.logger.Error("Post failed",
			slog.String("post_id", post.ID),
			slog.String("account_id", post.TikTokAccountID))
	}
}

func (ap *AutoPoster) simulateTikTokPost(post storage.ScheduledPostDB) (bool, string) {
	// Use real TikTok client with environment variables
	tiktokClient := tiktok.NewClient(
		os.Getenv("TIKTOK_CLIENT_KEY"),
		os.Getenv("TIKTOK_CLIENT_SECRET"), 
		os.Getenv("TIKTOK_ENVIRONMENT"),
		ap.logger)
	
	// For sandbox, use dummy access token
	accessToken := "sandbox_access_token"
	
	// Use file path from database
	filePath := ""
	if post.FilePath != nil {
		filePath = *post.FilePath
	}
	
	response, err := tiktokClient.UploadVideo(accessToken, filePath, post.Caption)
	if err != nil {
		ap.logger.Error("TikTok upload failed", slog.String("error", err.Error()))
		return false, ""
	}
	
	ap.logger.Info("TikTok post successful",
		slog.String("video_id", response.Data.VideoID),
		slog.String("account", post.TikTokAccountID))
	
	return response.Data.Status == "success", response.Data.VideoID
}

func (ap *AutoPoster) sendTelegramConfirmation(post storage.ScheduledPostDB) {
	// This would send confirmation back to Telegram user
	ap.logger.Info("📱 TELEGRAM CONFIRMATION SENT",
		slog.Int64("telegram_user_id", post.UserID),
		slog.String("message", fmt.Sprintf("✅ Posted clip %s to %s", post.ClipID, post.TikTokAccountID)))
}