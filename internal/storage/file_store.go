package storage

import (
	"encoding/json"
	"log/slog"
	"os"
	"sync"
)

type FileStore struct {
	mu     sync.RWMutex
	logger *slog.Logger
}

func NewFileStore(logger *slog.Logger) *FileStore {
	return &FileStore{
		logger: logger,
	}
}

func (fs *FileStore) ReadJSON(path string, v interface{}) error {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, v)
}

func (fs *FileStore) WriteJSON(path string, v interface{}) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (fs *FileStore) AppendJSON(path string, item interface{}) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	
	var items []interface{}
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &items)
	}
	
	items = append(items, item)
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}