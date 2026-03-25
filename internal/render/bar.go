package render

import (
	"math"
	"strings"
)

func ProgressBar(pct float64, width int) string {
	filled := int(math.Round(pct / 100.0 * float64(width)))
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

const (
	Reset  = "\033[0m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Red    = "\033[1;31m"
	Dim    = "\033[2m"
)

func ColorForPercentage(pct float64) string {
	if pct < 50 {
		return Green
	} else if pct < 80 {
		return Yellow
	}
	return Red
}
