package render

import (
	"claude-statusline/internal/model"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

type RenderData struct {
	Input *model.Input
	Cache *model.CacheData
}

func StatusLine(data *RenderData) string {
	input := data.Input
	cache := data.Cache

	dir := ""
	if input.Workspace != nil && input.Workspace.CurrentDir != "" {
		dir = filepath.Base(input.Workspace.CurrentDir)
	}

	modelName := ""
	if input.Model != nil && input.Model.DisplayName != "" {
		modelName = strings.TrimPrefix(input.Model.DisplayName, "Claude ")
	}

	if input.ContextWindow == nil {
		return fmt.Sprintf("%s%s[%s]%s %s%s%s — initialising...", Dim, Reset, dir, Reset, Dim, modelName, Reset)
	}

	ctx := input.ContextWindow
	ctxPct := ctx.UsedPercentage
	ctxBar := ProgressBar(ctxPct, 10)
	ctxColor := ColorForPercentage(ctxPct)

	inTokens := FormatTokens(ctx.TotalInputTokens)
	outTokens := FormatTokens(ctx.TotalOutputTokens)

	var fiveHourStr, sevenDayStr string
	var usingCache bool
	var cacheAge string
	var cacheStale bool

	now := time.Now().Unix()

	if input.RateLimits != nil {
		fh := input.RateLimits.FiveHour
		sd := input.RateLimits.SevenDay

		if fh != nil {
			fhColor := ColorForPercentage(fh.UsedPercentage)
			fhBar := ProgressBar(fh.UsedPercentage, 10)
			fhCountdown := FormatCountdown(fh.ResetsAt)
			fiveHourStr = fmt.Sprintf("%s5h:[%s] %d%%%s ↺%s", fhColor, fhBar, int(fh.UsedPercentage), Reset, fhCountdown)
		}

		if sd != nil {
			sdColor := ColorForPercentage(sd.UsedPercentage)
			sdBar := ProgressBar(sd.UsedPercentage, 10)
			sdCountdown := FormatCountdown(sd.ResetsAt)
			sevenDayStr = fmt.Sprintf("%s7d:[%s] %d%%%s ↺%s", sdColor, sdBar, int(sd.UsedPercentage), Reset, sdCountdown)
		}
	} else if cache != nil {
		usingCache = true
		cacheAge = FormatMinutesAgo(cache.CachedAt)
		cacheStale = (now - cache.CachedAt) > 6*3600

		fhColor := ColorForPercentage(cache.FiveHourPct)
		fhBar := ProgressBar(cache.FiveHourPct, 10)
		if cacheStale {
			fiveHourStr = fmt.Sprintf("%s5h:[%s] %d%%(stale)%s", fhColor, fhBar, int(cache.FiveHourPct), Reset)
		} else {
			fhCountdown := FormatCountdown(cache.FiveHourResetsAt)
			fiveHourStr = fmt.Sprintf("%s5h:[%s] %d%%%s ↺%s", fhColor, fhBar, int(cache.FiveHourPct), Reset, fhCountdown)
		}

		sdColor := ColorForPercentage(cache.SevenDayPct)
		sdBar := ProgressBar(cache.SevenDayPct, 10)
		if cacheStale {
			sevenDayStr = fmt.Sprintf("%s7d:[%s] %d%%(stale)%s", sdColor, sdBar, int(cache.SevenDayPct), Reset)
		} else {
			sdCountdown := FormatCountdown(cache.SevenDayResetsAt)
			sevenDayStr = fmt.Sprintf("%s7d:[%s] %d%%%s ↺%s", sdColor, sdBar, int(cache.SevenDayPct), Reset, sdCountdown)
		}
	}

	if fiveHourStr == "" && sevenDayStr == "" {
		fiveHourStr = "5h:–"
		sevenDayStr = "7d:–"
	}

	_ = usingCache
	_ = cacheAge

	return fmt.Sprintf("%s[%s]%s %s%s%s  CTX:[%s] %d%%  %sin:%s out:%s%s  │  %s  %s",
		Dim, dir, Reset,
		Dim, modelName, Reset,
		ctxColor+ctxBar+Reset, int(ctxPct),
		Dim, inTokens, outTokens, Reset,
		fiveHourStr, sevenDayStr,
	)
}
