package render

import (
	"claude-statusline/internal/model"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

type RenderData struct {
	Input        *model.Input
	Cache        *model.CacheData
	ShowSevenDay bool
	ShowDir      bool
}

func StatusLine(data *RenderData) string {
	input := data.Input
	cache := data.Cache

	rl := ""
	if data.Cache.IsRateLimited {
		rl = "[r/l] "
	}

	dir := ""
	if input.Workspace != nil && input.Workspace.CurrentDir != "" {
		dir = filepath.Base(input.Workspace.CurrentDir)
	}

	modelName := ""
	if input.Model != nil && input.Model.DisplayName != "" {
		modelName = strings.TrimPrefix(input.Model.DisplayName, "Claude ")
	}

	if input.ContextWindow == nil {
		if data.ShowDir {
			return fmt.Sprintf("%s%s%s %s%s%s — initialising...", Dim, Reset, dir, Reset, Dim, modelName, Reset)
		}
		return fmt.Sprintf("%s%s%s — initialising...", Dim, modelName, Reset)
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

	if cache != nil {
		usingCache = true
		cacheAge = FormatMinutesAgo(cache.CachedAt)
		cacheStale = (now - cache.CachedAt) > 6*3600

		fhColor := ColorForPercentage(cache.FiveHourPct)
		fhBar := ProgressBar(cache.FiveHourPct, 10)
		if cacheStale {
			fiveHourStr = fmt.Sprintf("%s%s5h:%s %d%%(stale)%s", rl, fhColor, fhBar, int(cache.FiveHourPct), Reset)
		} else {
			fhCountdown := FormatCountdown(cache.FiveHourResetsAt)
			fiveHourStr = fmt.Sprintf("%s%s5h:%s %d%%%s ↺ %s", rl, fhColor, fhBar, int(cache.FiveHourPct), Reset, fhCountdown)
		}

		if data.ShowSevenDay {
			sdColor := ColorForPercentage(cache.SevenDayPct)
			sdBar := ProgressBar(cache.SevenDayPct, 10)
			if cacheStale {
				sevenDayStr = fmt.Sprintf("%s7d:%s %d%%(stale)%s", sdColor, sdBar, int(cache.SevenDayPct), Reset)
			} else {
				sdCountdown := FormatCountdown(cache.SevenDayResetsAt)
				sevenDayStr = fmt.Sprintf("%s7d:%s %d%%%s ↺ %s", sdColor, sdBar, int(cache.SevenDayPct), Reset, sdCountdown)
			}
		}
	}

	if fiveHourStr == "" {
		fiveHourStr = "5h:–"
	}
	if sevenDayStr == "" && data.ShowSevenDay {
		sevenDayStr = "7d:–"
	}

	_ = usingCache
	_ = cacheAge

	var parts []string

	if data.ShowDir && dir != "" {
		parts = append(parts, fmt.Sprintf("%s%s%s", Dim, dir, Reset))
	}

	parts = append(parts, fmt.Sprintf("%s%s%s", Dim, modelName, Reset))
	parts = append(parts, fmt.Sprintf("ctx:%s %d%% | ", ctxColor+ctxBar+Reset, int(ctxPct)))
	parts = append(parts, fmt.Sprintf("%sin:%s out:%s%s", Dim, inTokens, outTokens, Reset))
	parts = append(parts, fiveHourStr)

	if data.ShowSevenDay {
		parts = append(parts, sevenDayStr)
	}

	return strings.Join(parts, "  ")
}
