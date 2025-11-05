package tiktok

import (
	"fmt"
	"log/slog"
	"time"
)

type Client struct {
	clientKey    string
	clientSecret string
	environment  string
	logger       *slog.Logger

}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type UploadResponse struct {
	Data struct {
		VideoID string `json:"video_id"`
		Status  string `json:"status"`
	} `json:"data"`
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func NewClient(clientKey, clientSecret, environment string, logger *slog.Logger) *Client {
	return &Client{
		clientKey:    clientKey,
		clientSecret: clientSecret,
		environment:  environment,
		logger:       logger,

	}
}

func (c *Client) UploadVideo(accessToken, videoPath, caption string) (*UploadResponse, error) {
	// For sandbox, simulate successful upload
	c.logger.Info("🎬 TIKTOK SANDBOX UPLOAD",
		slog.String("video_path", videoPath),
		slog.String("caption", caption),
		slog.String("environment", c.environment))
	
	// Simulate API call delay
	time.Sleep(2 * time.Second)
	
	uploadResp := &UploadResponse{}
	uploadResp.Data.VideoID = fmt.Sprintf("sandbox_video_%d", time.Now().Unix())
	uploadResp.Data.Status = "success"
	
	c.logger.Info("✅ TikTok upload completed",
		slog.String("video_id", uploadResp.Data.VideoID),
		slog.String("status", uploadResp.Data.Status))
	
	return uploadResp, nil
}