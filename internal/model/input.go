package model

type Input struct {
	Model         *ModelInfo     `json:"model"`
	Workspace     *WorkspaceInfo `json:"workspace"`
	ContextWindow *ContextWindow `json:"context_window"`
	RateLimits    *RateLimits    `json:"rate_limits"`
}

type ModelInfo struct {
	DisplayName string `json:"display_name"`
}

type WorkspaceInfo struct {
	CurrentDir string `json:"current_dir"`
}

type ContextWindow struct {
	UsedPercentage      float64 `json:"used_percentage"`
	RemainingPercentage float64 `json:"remaining_percentage"`
	TotalInputTokens    int64   `json:"total_input_tokens"`
	TotalOutputTokens   int64   `json:"total_output_tokens"`
	ContextWindowSize   int64   `json:"context_window_size"`
}

type RateLimits struct {
	FiveHour *RateLimitInfo `json:"five_hour"`
	SevenDay *RateLimitInfo `json:"seven_day"`
}

type RateLimitInfo struct {
	UsedPercentage float64 `json:"used_percentage"`
	ResetsAt       int64   `json:"resets_at"`
}
