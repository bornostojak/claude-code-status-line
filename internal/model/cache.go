package model

type CacheData struct {
	FiveHourPct      float64 `json:"five_hour_pct"`
	FiveHourResetsAt int64   `json:"five_hour_resets_at"`
	SevenDayPct      float64 `json:"seven_day_pct"`
	SevenDayResetsAt int64   `json:"seven_day_resets_at"`
	CachedAt         int64   `json:"cached_at"`
}
