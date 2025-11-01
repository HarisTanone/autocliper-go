package ai

import (
	"context"
	"log/slog"
	"time"
	"autocliper/internal/storage"
)

type Analyzer struct {
	client *GeminiClient
	store  *storage.FileStore
	logger *slog.Logger
}

func NewAnalyzer(client *GeminiClient, store *storage.FileStore, logger *slog.Logger) *Analyzer {
	return &Analyzer{
		client: client,
		store:  store,
		logger: logger,
	}
}

func (a *Analyzer) AnalyzeVideo(ctx context.Context, video storage.Video) (*storage.Analysis, error) {
	// Check cache first
	if cached := a.getCachedAnalysis(video.ID); cached != nil {
		a.logger.Info("using cached analysis", slog.String("video_id", video.ID))
		return cached, nil
	}
	
	// Perform analysis
	analysis, err := a.client.AnalyzeVideo(ctx, video.ID, video.URL)
	if err != nil {
		return nil, err
	}
	
	// Cache result
	a.cacheAnalysis(analysis)
	
	a.logger.Info("video analysis completed",
		slog.String("video_id", video.ID),
		slog.Int("segments", len(analysis.Segments)))
	
	return analysis, nil
}

func (a *Analyzer) getCachedAnalysis(videoID string) *storage.Analysis {
	var cache map[string]storage.Analysis
	if err := a.store.ReadJSON("data/analysis_cache.json", &cache); err != nil {
		return nil
	}
	
	if analysis, exists := cache[videoID]; exists {
		// Check if cache is still valid (24 hours)
		if time.Since(analysis.AnalyzedAt) < 24*time.Hour {
			return &analysis
		}
	}
	
	return nil
}

func (a *Analyzer) cacheAnalysis(analysis *storage.Analysis) {
	var cache map[string]storage.Analysis
	a.store.ReadJSON("data/analysis_cache.json", &cache)
	
	if cache == nil {
		cache = make(map[string]storage.Analysis)
	}
	
	cache[analysis.VideoID] = *analysis
	a.store.WriteJSON("data/analysis_cache.json", cache)
}