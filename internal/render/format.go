package render

import (
	"fmt"
	"time"
)

func FormatTokens(n int64) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	} else if n < 1000000 {
		return fmt.Sprintf("%dK", n/1000)
	}
	return fmt.Sprintf("%.1fM", float64(n)/1000000)
}

func FormatCountdown(resetsAt int64) string {
	now := time.Now().Unix()
	remaining := resetsAt - now
	if remaining <= 0 {
		return "now"
	}

	d := remaining / 86400
	h := (remaining % 86400) / 3600
	m := (remaining % 3600) / 60

	if d > 0 {
		return fmt.Sprintf("%dd%dh", d, h)
	} else if h > 0 {
		return fmt.Sprintf("%dh%dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}

func FormatCountdownLong(resetsAt int64) string {
	now := time.Now().Unix()
	remaining := resetsAt - now
	if remaining <= 0 {
		return "now"
	}

	d := remaining / 86400
	h := (remaining % 86400) / 3600
	m := (remaining % 3600) / 60

	if d > 0 {
		return fmt.Sprintf("%d day(s) %d hour(s)", d, h)
	} else if h > 0 {
		return fmt.Sprintf("%d hour(s) %d min", h, m)
	}
	return fmt.Sprintf("%d min", m)
}

func FormatMinutesAgo(cachedAt int64) string {
	now := time.Now().Unix()
	mins := (now - cachedAt) / 60
	if mins < 1 {
		return "less than 1 min"
	} else if mins == 1 {
		return "1 min"
	}
	return fmt.Sprintf("%d min", mins)
}
