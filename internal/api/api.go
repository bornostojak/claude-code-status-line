package api

import (
	"claude-statusline/internal/model"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type UsageResponse struct {
	FiveHour *RateLimitInfo `json:"five_hour"`
	SevenDay *RateLimitInfo `json:"seven_day"`
	Error    *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

type RateLimitInfo struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    string  `json:"resets_at"`
}

type Credentials struct {
	ClaudeAiOauth struct {
		AccessToken string `json:"accessToken"`
	} `json:"claudeAiOauth"`
}

func getCredentialsPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude", ".credentials.json")
}

func readToken() string {
	path := getCredentialsPath()
	if path == "" {
		return ""
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return ""
	}

	return creds.ClaudeAiOauth.AccessToken
}

func FetchUsage() (*model.CacheData, string) {
	token := readToken()
	if token == "" {
		return nil, ""
	}

	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequest("GET", "https://api.anthropic.com/api/oauth/usage", nil)
	if err != nil {
		return nil, ""
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("anthropic-beta", "oauth-2025-04-20")

	resp, err := client.Do(req)
	if err != nil {
		return nil, ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, ""
	}

	rawResponse := string(body)

	if resp.StatusCode == 429 {
		return &model.CacheData{
			IsRateLimited: true,
		}, rawResponse
	}

	if resp.StatusCode != 200 {
		return nil, rawResponse
	}

	var usage UsageResponse
	if err := json.Unmarshal(body, &usage); err != nil {
		return nil, rawResponse
	}

	cache := &model.CacheData{
		CachedAt: time.Now().Unix(),
	}

	if usage.FiveHour != nil {
		cache.FiveHourPct = usage.FiveHour.Utilization
		if t, err := time.Parse(time.RFC3339, usage.FiveHour.ResetsAt); err == nil {
			cache.FiveHourResetsAt = t.Unix()
		}
	}

	if usage.SevenDay != nil {
		cache.SevenDayPct = usage.SevenDay.Utilization
		if t, err := time.Parse(time.RFC3339, usage.SevenDay.ResetsAt); err == nil {
			cache.SevenDayResetsAt = t.Unix()
		}
	}

	return cache, rawResponse
}
