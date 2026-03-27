package cache

import (
	"claude-statusline/internal/model"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const staleSecs = 30

func GetCachePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude", ".usage.json")
}

//	func IsRateLimited(data *model.CacheData) bool {
//		if data.Error == nil {
//			return false
//		}
//		if data.Error.Type == "rate_limit_error" {
//			return true
//		}
//		return false
//	}
func IsStale(data *model.CacheData) bool {
	if data == nil {
		return true
	}
	return time.Now().Unix()-data.CachedAt > staleSecs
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

func Write(cache *model.CacheData, wg *sync.WaitGroup) {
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
	wg.Done()
}
