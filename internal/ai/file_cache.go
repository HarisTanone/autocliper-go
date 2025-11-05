package ai

import (
	"encoding/json"
	"os"
)

// Simple file cache for AI operations only
type FileCache struct{}

func NewFileCache() *FileCache {
	return &FileCache{}
}

func (fc *FileCache) ReadJSON(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, v)
}

func (fc *FileCache) WriteJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}