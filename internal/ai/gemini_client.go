package ai

import (
	"autocliper/internal/storage"
	"bytes"
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

type RateLimiter struct {
	rpm   int
	rpd   int
	lastRequest time.Time
	dailyCount  int
	lastReset   time.Time
	mu          sync.Mutex
}

func NewRateLimiter(rpm, rpd int) *RateLimiter {
	return &RateLimiter{
		rpm: rpm,
		rpd: rpd,
		lastReset: time.Now(),
	}
}

func (rl *RateLimiter) Wait(ctx context.Context) error {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	// Reset daily counter if needed
	if time.Since(rl.lastReset) >= 24*time.Hour {
		rl.dailyCount = 0
		rl.lastReset = time.Now()
	}
	
	// Check daily limit
	if rl.dailyCount >= rl.rpd {
		return fmt.Errorf("daily rate limit exceeded")
	}
	
	// Check per-minute limit
	sinceLastRequest := time.Since(rl.lastRequest)
	minInterval := time.Minute / time.Duration(rl.rpm)
	
	if sinceLastRequest < minInterval {
		waitTime := minInterval - sinceLastRequest
		fmt.Printf("Rate limiting: waiting %v before next request\n", waitTime)
		select {
		case <-time.After(waitTime):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	
	rl.lastRequest = time.Now()
	rl.dailyCount++
	return nil
}

type GeminiClient struct {
	apiKey        string
	analysisModel string
	captionModel  string
	logger        *slog.Logger
	client        *http.Client
	rateLimiter   *RateLimiter
	cache         map[string]interface{}
	cacheMu       sync.RWMutex
	lastProcessed time.Time
	processedToday int
	lastReset     time.Time
}

func NewGeminiClient(apiKey, analysisModel, captionModel string, logger *slog.Logger) *GeminiClient {
	return &GeminiClient{
		apiKey:        apiKey,
		analysisModel: analysisModel,
		captionModel:  captionModel,
		logger:        logger,
		client:        &http.Client{Timeout: 30 * time.Second}, // Reduced timeout
		rateLimiter:   NewRateLimiter(5, 25),
		cache:         make(map[string]interface{}),
		lastReset:     time.Now(),
	}
}

func (gc *GeminiClient) AnalyzeVideo(ctx context.Context, videoID, videoURL string) (*storage.Analysis, error) {
	fmt.Printf("AI Analysis: Starting for video %s\n", videoID)
	
	// Check daily limit
	if !gc.canProcessToday() {
		fmt.Printf("AI Analysis: Daily limit reached\n")
		return nil, fmt.Errorf("daily limit reached")
	}

	// Check cache first
	gc.cacheMu.RLock()
	if cached, exists := gc.cache["analysis_"+videoID]; exists {
		gc.cacheMu.RUnlock()
		fmt.Printf("AI Analysis: Using cached result for %s\n", videoID)
		gc.logger.Info("using cached analysis", slog.String("video_id", videoID))
		return cached.(*storage.Analysis), nil
	}
	gc.cacheMu.RUnlock()

	fmt.Printf("AI Analysis: Waiting for rate limit\n")
	// Wait for rate limit
	if err := gc.rateLimiter.Wait(ctx); err != nil {
		fmt.Printf("AI Analysis: Rate limit error: %v\n", err)
		return nil, fmt.Errorf("rate limit exceeded: %w", err)
	}

	fmt.Printf("AI Analysis: Making API request to Gemini\n")
	prompt := fmt.Sprintf(`Kamu adalah asisten analisis video yang ahli dalam mendeteksi perubahan topik dan momen penting dalam video.

Tugasmu adalah menganalisis video YouTube berikut dan menghasilkan daftar klip potensial dalam format JSON.

[VIDEO_URL]: %s

🎯 Instruksi:
1. Tonton dan pahami seluruh isi video.
2. Identifikasi HANYA 4 bagian TERBAIK dan PALING MENARIK yang bisa dijadikan potongan (klip) berdasarkan perubahan topik, emosi, atau momen penting dalam cerita.
3. Untuk setiap bagian (klip), tentukan:
   - **nomor_klip**: nomor urut (1, 2, 3, dst)
   - **judul**: ringkasan singkat topik utama pada bagian tersebut
   - **isi**: deskripsi ringkas tentang apa yang dibahas dalam klip (1–3 kalimat)
   - **mulai**: waktu dimulainya klip dalam format HH:MM:SS
   - **selesai**: waktu berakhirnya klip dalam format HH:MM:SS
4. Penentuan waktu **"mulai"** dan **"selesai"** harus berdasarkan:
   - Pergantian topik pembicaraan,
   - Pergantian narasi atau suasana,
   - Awal dan akhir kalimat penting dalam transkrip.
5. Setiap klip harus berdurasi 1-3 menit (60-180 detik) untuk konten yang lebih lengkap.
6. Pilih bagian yang memiliki cerita atau topik yang utuh dan menarik.
7. Pastikan timing mulai dan selesai berada di jeda natural (tidak memotong di tengah kalimat).
8. Hasil akhir harus **format JSON valid** tanpa penjelasan tambahan.
9. WAJIB hanya 4 klip terbaik, jangan lebih.

Contoh format output JSON:
{
  "video_url": "%s",
  "klip_potensial": [
    {
      "nomor_klip": 1,
      "judul": "Alasan Tertarik dengan Transgender (Leo)",
      "isi": "Narasumber (Nicole) menjelaskan mengapa ia tertarik pada Leo, rekan kerja di salon yang bergaya feminin.",
      "mulai": "00:01:38",
      "selesai": "00:04:50"
    }
  ]
}

🎬 Keluaran hanya dalam format JSON yang valid.
Jangan sertakan teks lain selain JSON.`, videoURL, videoURL)

	response, err := gc.makeRequest(ctx, prompt, gc.analysisModel)
	if err != nil {
		fmt.Printf("AI Analysis: API request failed: %v\n", err)
		return nil, err
	}

	fmt.Printf("AI Analysis: Parsing response\n")
	// Parse response
	analysis, err := gc.parseResponse(response, videoID, videoURL)
	if err != nil {
		fmt.Printf("AI Analysis: Parse failed: %v\n", err)
		return nil, err
	}

	// Cache result
	gc.cacheMu.Lock()
	gc.cache["analysis_"+videoID] = analysis
	gc.cacheMu.Unlock()

	// Mark as processed today
	gc.markProcessedToday()

	fmt.Printf("AI Analysis: Completed successfully, found %d segments\n", len(analysis.Segments))
	gc.logger.Info("video analyzed",
		slog.String("video_id", videoID),
		slog.Int("segments", len(analysis.Segments)))

	return analysis, nil
}

func (gc *GeminiClient) GenerateCaption(ctx context.Context, segment storage.Segment, topic string) (string, error) {
	return gc.GenerateCaptionWithTranscript(ctx, segment, topic, "")
}

func (gc *GeminiClient) GenerateCaptionWithTranscript(ctx context.Context, segment storage.Segment, topic, originalText string) (string, error) {
	cacheKey := fmt.Sprintf("caption_%d_%s_%s", segment.ID, topic, hashStringMD5(originalText))

	// Check cache
	gc.cacheMu.RLock()
	if cached, exists := gc.cache[cacheKey]; exists {
		gc.cacheMu.RUnlock()
		return cached.(string), nil
	}
	gc.cacheMu.RUnlock()

	// Wait for rate limit
	if err := gc.rateLimiter.Wait(ctx); err != nil {
		return "", fmt.Errorf("rate limit exceeded: %w", err)
	}

	var prompt string
	if originalText != "" {
		prompt = fmt.Sprintf(`Generate viral TikTok caption for %s topic based on this content:

"%s"

Requirements:
- Max 150 characters
- Include relevant hashtags
- Make it engaging and viral
- Use Indonesian language
- Keep the essence of the original content`, topic, originalText)
	} else {
		prompt = fmt.Sprintf(`Generate viral TikTok caption for %s topic. Max 150 chars with hashtags in Indonesian.`, topic)
	}

	caption, err := gc.makeRequest(ctx, prompt, gc.captionModel)
	if err != nil {
		return "", err
	}

	// Cache result
	gc.cacheMu.Lock()
	gc.cache[cacheKey] = caption
	gc.cacheMu.Unlock()

	return caption, nil
}

func (gc *GeminiClient) makeRequest(ctx context.Context, prompt, model string) (string, error) {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, gc.apiKey)

	payload := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
	}

	jsonData, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	fmt.Printf("Making HTTP request to Gemini API...\n")
	resp, err := gc.client.Do(req)
	if err != nil {
		fmt.Printf("HTTP request failed: %v\n", err)
		return "", err
	}
	defer resp.Body.Close()

	fmt.Printf("Received response with status: %d\n", resp.StatusCode)

	// Read response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// Log response for debugging
	maxLen := len(body)
	if maxLen > 500 {
		maxLen = 500
	}
	gc.logger.Info("gemini response",
		slog.Int("status", resp.StatusCode),
		slog.String("body", string(body)[:maxLen]))

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		maxLen := len(body)
		if maxLen > 200 {
			maxLen = 200
		}
		return "", fmt.Errorf("failed to parse response: %w, body: %s", err, string(body)[:maxLen])
	}

	// Extract text from Gemini response structure
	candidatesRaw, exists := result["candidates"]
	if !exists || candidatesRaw == nil {
		return "", fmt.Errorf("no candidates in response: %+v", result)
	}

	candidates, ok := candidatesRaw.([]interface{})
	if !ok || len(candidates) == 0 {
		return "", fmt.Errorf("invalid candidates format: %+v", candidatesRaw)
	}

	candidateMap, ok := candidates[0].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid candidate format: %+v", candidates[0])
	}

	content, ok := candidateMap["content"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid content format: %+v", candidateMap["content"])
	}

	parts, ok := content["parts"].([]interface{})
	if !ok || len(parts) == 0 {
		return "", fmt.Errorf("invalid parts format: %+v", content["parts"])
	}

	partMap, ok := parts[0].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid part format: %+v", parts[0])
	}

	text, ok := partMap["text"].(string)
	if !ok {
		return "", fmt.Errorf("invalid text format: %+v", partMap["text"])
	}

	// Strip markdown code blocks if present
	if strings.HasPrefix(text, "```json") {
		lines := strings.Split(text, "\n")
		if len(lines) > 2 {
			// Remove first line (```json) and last line (```)
			text = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	return text, nil
}

func (gc *GeminiClient) canProcessToday() bool {
	if time.Since(gc.lastReset) >= 24*time.Hour {
		gc.processedToday = 0
		gc.lastReset = time.Now()
	}
	return gc.processedToday < 25
}

func (gc *GeminiClient) markProcessedToday() {
	gc.processedToday++
}

func (gc *GeminiClient) parseResponse(response, videoID, videoURL string) (*storage.Analysis, error) {
	// Simple JSON parsing for Indonesian format
	var result struct {
		KlipPotensial []struct {
			NomorKlip int    `json:"nomor_klip"`
			Judul     string `json:"judul"`
			Isi       string `json:"isi"`
			Mulai     string `json:"mulai"`
			Selesai   string `json:"selesai"`
		} `json:"klip_potensial"`
	}
	
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	
	analysis := &storage.Analysis{
		VideoID:    videoID,
		Title:      "Analyzed Video",
		AnalyzedAt: time.Now(),
		Segments:   []storage.Segment{},
	}
	
	for _, klip := range result.KlipPotensial {
		segment := storage.Segment{
			ID:        klip.NomorKlip,
			StartTime: klip.Mulai,
			EndTime:   klip.Selesai,
			Reason:    klip.Isi,
		}
		analysis.Segments = append(analysis.Segments, segment)
	}
	
	return analysis, nil
}

func hashStringMD5(s string) string {
	if s == "" {
		return "empty"
	}
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))[:8]
}