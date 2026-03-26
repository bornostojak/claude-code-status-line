package main

import (
	"claude-statusline/internal/api"
	"claude-statusline/internal/render"
	"fmt"
)

func main() {
	cache, _ := api.FetchUsage()
	if cache == nil {
		fmt.Println("5h: –  7d: –")
		return
	}

	fhColor := render.ColorForPercentage(cache.FiveHourPct)
	fhBar := render.ProgressBar(cache.FiveHourPct, 10)
	fhCountdown := render.FormatCountdown(cache.FiveHourResetsAt)

	sdColor := render.ColorForPercentage(cache.SevenDayPct)
	sdBar := render.ProgressBar(cache.SevenDayPct, 10)
	sdCountdown := render.FormatCountdown(cache.SevenDayResetsAt)

	fmt.Printf("%s5h:[%s] %d%%%s ↺%s  %s7d:[%s] %d%%%s ↺%s\n",
		fhColor, fhBar, int(cache.FiveHourPct), render.Reset, fhCountdown,
		sdColor, sdBar, int(cache.SevenDayPct), render.Reset, sdCountdown)
}
