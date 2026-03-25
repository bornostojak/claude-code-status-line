package cache

import (
	"claude-statusline/internal/model"
	"encoding/json"
	"os"
	"path/filepath"
)

func GetCachePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude", "statusline-cache.json")
}

func Read() *model.CacheData {
	path := GetCachePath()
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var cache model.CacheData
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil
	}

	return &cache
}

func Write(cache *model.CacheData) {
	path := GetCachePath()
	if path == "" {
		return
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}

	data, err := json.Marshal(cache)
	if err != nil {
		return
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return
	}

	os.Rename(tmpPath, path)
}
