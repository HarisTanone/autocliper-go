package ai

import (
	"context"
	"fmt"
	"log/slog"
	"autocliper/internal/storage"
)

type CaptionGenerator struct {
	client *GeminiClient
	store  *storage.FileStore
	logger *slog.Logger
}

func NewCaptionGenerator(client *GeminiClient, store *storage.FileStore, logger *slog.Logger) *CaptionGenerator {
	return &CaptionGenerator{
		client: client,
		store:  store,
		logger: logger,
	}
}

func (cg *CaptionGenerator) GenerateCaption(ctx context.Context, segment storage.Segment, topic string) (string, error) {
	cacheKey := fmt.Sprintf("%d_%s", segment.ID, topic)
	
	// Check cache
	if cached := cg.getCachedCaption(cacheKey); cached != "" {
		cg.logger.Info("using cached caption", slog.String("cache_key", cacheKey))
		return cached, nil
	}
	
	// Generate new caption
	caption, err := cg.client.GenerateCaption(ctx, segment, topic)
	if err != nil {
		return "", err
	}
	
	// Cache result
	cg.cacheCaption(cacheKey, caption)
	
	cg.logger.Info("caption generated",
		slog.Int("segment_id", segment.ID),
		slog.String("topic", topic))
	
	return caption, nil
}

func (cg *CaptionGenerator) getCachedCaption(key string) string {
	var cache map[string]string
	if err := cg.store.ReadJSON("data/captions_cache.json", &cache); err != nil {
		return ""
	}
	
	return cache[key]
}

func (cg *CaptionGenerator) cacheCaption(key, caption string) {
	var cache map[string]string
	cg.store.ReadJSON("data/captions_cache.json", &cache)
	
	if cache == nil {
		cache = make(map[string]string)
	}
	
	cache[key] = caption
	cg.store.WriteJSON("data/captions_cache.json", cache)
}