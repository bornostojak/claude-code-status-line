package render

import (
	"claude-statusline/internal/model"
	"fmt"
	"os"
	"strings"
	"time"
)

func DebugFile(input *model.Input, cache *model.CacheData) {
	var sb strings.Builder

	now := time.Now()
	sb.WriteString(fmt.Sprintf("Claude Code Status  (%s)\n", now.Format("15:04:05")))
	sb.WriteString("──────────────────────────────────────────────\n")

	if input.ContextWindow != nil {
		ctx := input.ContextWindow
		ctxBar := ProgressBar(ctx.UsedPercentage, 10)
		sb.WriteString(fmt.Sprintf("Context window  [%s] %d%%\n", ctxBar, int(ctx.UsedPercentage)))
		sb.WriteString(fmt.Sprintf("  Input tokens  :  %s\n", formatNumber(ctx.TotalInputTokens)))
		sb.WriteString(fmt.Sprintf("  Output tokens :  %s\n", formatNumber(ctx.TotalOutputTokens)))
	} else {
		sb.WriteString("Context window  — no data\n")
	}

	sb.WriteString("\n")

	nowUnix := time.Now().Unix()
	var usingCache bool
	var cacheAge string
	var cacheStale bool

	if input.RateLimits != nil {
		fh := input.RateLimits.FiveHour
		sd := input.RateLimits.SevenDay

		if fh != nil {
			fhBar := ProgressBar(fh.UsedPercentage, 10)
			fhCountdown := FormatCountdownLong(fh.ResetsAt)
			sb.WriteString(fmt.Sprintf("Plan (5-hour)   [%s] %d%%   resets in %s\n", fhBar, int(fh.UsedPercentage), fhCountdown))
		} else {
			sb.WriteString("Plan (5-hour)   — no data\n")
		}

		if sd != nil {
			sdBar := ProgressBar(sd.UsedPercentage, 10)
			sdCountdown := FormatCountdownLong(sd.ResetsAt)
			sb.WriteString(fmt.Sprintf("Plan (7-day)    [%s] %d%%   resets in %s\n", sdBar, int(sd.UsedPercentage), sdCountdown))
		} else {
			sb.WriteString("Plan (7-day)    — no data\n")
		}
	} else if cache != nil {
		usingCache = true
		cacheAge = FormatMinutesAgo(cache.CachedAt)
		cacheStale = (nowUnix - cache.CachedAt) > 6*3600

		fhBar := ProgressBar(cache.FiveHourPct, 10)
		sdBar := ProgressBar(cache.SevenDayPct, 10)

		if cacheStale {
			sb.WriteString(fmt.Sprintf("Plan (5-hour)   [%s] %d%%   (stale)\n", fhBar, int(cache.FiveHourPct)))
			sb.WriteString(fmt.Sprintf("Plan (7-day)    [%s] %d%%   (stale)\n", sdBar, int(cache.SevenDayPct)))
		} else {
			fhCountdown := FormatCountdownLong(cache.FiveHourResetsAt)
			sdCountdown := FormatCountdownLong(cache.SevenDayResetsAt)
			sb.WriteString(fmt.Sprintf("Plan (5-hour)   [%s] %d%%   resets in %s\n", fhBar, int(cache.FiveHourPct), fhCountdown))
			sb.WriteString(fmt.Sprintf("Plan (7-day)    [%s] %d%%   resets in %s\n", sdBar, int(cache.SevenDayPct), sdCountdown))
		}
	} else {
		sb.WriteString("Plan (5-hour)   — no data\n")
		sb.WriteString("Plan (7-day)    — no data\n")
	}

	if usingCache && !cacheStale {
		sb.WriteString(fmt.Sprintf("  (values from cache, cached %s ago)\n", cacheAge))
	}

	sb.WriteString("──────────────────────────────────────────────\n")

	os.WriteFile("/tmp/claude-status-line-info", []byte(sb.String()), 0644)
}

func formatNumber(n int64) string {
	s := fmt.Sprintf("%d", n)
	var result []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, c)
	}
	return string(result)
}
