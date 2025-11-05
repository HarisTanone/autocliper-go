package tiktok

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type RealClient struct {
	clientKey    string
	clientSecret string
	environment  string
	logger       *slog.Logger
	httpClient   *http.Client
}

type VideoUploadRequest struct {
	PostInfo PostInfo `json:"post_info"`
	SourceInfo SourceInfo `json:"source_info"`
}

type PostInfo struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Privacy     string `json:"privacy_level"`
}

type SourceInfo struct {
	Source   string `json:"source"`
	VideoURL string `json:"video_url,omitempty"`
}

type VideoUploadResponse struct {
	Data struct {
		PublishID string `json:"publish_id"`
		UploadURL string `json:"upload_url"`
	} `json:"data"`
	Error *APIError `json:"error,omitempty"`
}

type VideoStatusResponse struct {
	Data struct {
		Status    string `json:"status"`
		VideoID   string `json:"video_id,omitempty"`
		ShareURL  string `json:"share_url,omitempty"`
		EmbedURL  string `json:"embed_url,omitempty"`
	} `json:"data"`
	Error *APIError `json:"error,omitempty"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	LogID   string `json:"log_id"`
}

func NewRealClient(clientKey, clientSecret, environment string, logger *slog.Logger) *RealClient {
	return &RealClient{
		clientKey:    clientKey,
		clientSecret: clientSecret,
		environment:  environment,
		logger:       logger,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *RealClient) getBaseURL() string {
	if c.environment == "sandbox" {
		return "https://open-api.tiktok-sandbox.com"
	}
	return "https://open-api.tiktok.com"
}

func (c *RealClient) UploadVideo(accessToken, videoPath, caption string) (*UploadResponse, error) {
	c.logger.Info("Starting TikTok video upload",
		slog.String("video_path", videoPath),
		slog.String("caption", caption))

	// Step 1: Initialize upload
	publishID, uploadURL, err := c.initializeUpload(accessToken, caption)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize upload: %w", err)
	}

	// Step 2: Upload video file
	if err := c.uploadVideoFile(uploadURL, videoPath); err != nil {
		return nil, fmt.Errorf("failed to upload video file: %w", err)
	}

	// Step 3: Publish video
	videoID, err := c.publishVideo(accessToken, publishID)
	if err != nil {
		return nil, fmt.Errorf("failed to publish video: %w", err)
	}

	response := &UploadResponse{
		Data: struct {
			VideoID string `json:"video_id"`
			Status  string `json:"status"`
		}{
			VideoID: videoID,
			Status:  "success",
		},
	}

	c.logger.Info("TikTok video upload completed",
		slog.String("video_id", videoID),
		slog.String("publish_id", publishID))

	return response, nil
}

func (c *RealClient) initializeUpload(accessToken, caption string) (string, string, error) {
	url := fmt.Sprintf("%s/v2/post/video/init/", c.getBaseURL())

	request := VideoUploadRequest{
		PostInfo: PostInfo{
			Title:   caption,
			Privacy: "SELF_ONLY", // Start with private for testing
		},
		SourceInfo: SourceInfo{
			Source: "FILE_UPLOAD",
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", "", err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	var uploadResp VideoUploadResponse
	if err := json.Unmarshal(body, &uploadResp); err != nil {
		return "", "", err
	}

	if uploadResp.Error != nil {
		return "", "", fmt.Errorf("TikTok API error: %s - %s", uploadResp.Error.Code, uploadResp.Error.Message)
	}

	return uploadResp.Data.PublishID, uploadResp.Data.UploadURL, nil
}

func (c *RealClient) uploadVideoFile(uploadURL, videoPath string) error {
	file, err := os.Open(videoPath)
	if err != nil {
		return err
	}
	defer file.Close()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("video", filepath.Base(videoPath))
	if err != nil {
		return err
	}

	if _, err := io.Copy(part, file); err != nil {
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", uploadURL, &buf)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *RealClient) publishVideo(accessToken, publishID string) (string, error) {
	url := fmt.Sprintf("%s/v2/post/video/publish/", c.getBaseURL())

	requestData := map[string]string{
		"publish_id": publishID,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var statusResp VideoStatusResponse
	if err := json.Unmarshal(body, &statusResp); err != nil {
		return "", err
	}

	if statusResp.Error != nil {
		return "", fmt.Errorf("TikTok API error: %s - %s", statusResp.Error.Code, statusResp.Error.Message)
	}

	// For async processing, we might need to poll for status
	if statusResp.Data.Status == "PROCESSING" {
		return c.waitForProcessing(accessToken, publishID)
	}

	return statusResp.Data.VideoID, nil
}

func (c *RealClient) waitForProcessing(accessToken, publishID string) (string, error) {
	url := fmt.Sprintf("%s/v2/post/video/status/", c.getBaseURL())
	
	for i := 0; i < 30; i++ { // Wait up to 5 minutes
		time.Sleep(10 * time.Second)

		requestData := map[string]string{
			"publish_id": publishID,
		}

		jsonData, _ := json.Marshal(requestData)
		req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
		req.Header.Set("Authorization", "Bearer "+accessToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var statusResp VideoStatusResponse
		if json.Unmarshal(body, &statusResp) != nil {
			continue
		}

		if statusResp.Data.Status == "PUBLISHED" {
			return statusResp.Data.VideoID, nil
		}

		if statusResp.Data.Status == "FAILED" {
			return "", fmt.Errorf("video processing failed")
		}
	}

	return "", fmt.Errorf("video processing timeout")
}