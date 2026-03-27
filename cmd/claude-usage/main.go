package main

import (
	"claude-statusline/internal/api"
	"claude-statusline/internal/cache"
	"claude-statusline/internal/render"
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	data := cache.Read()
	if cache.IsStale(data) {
		fresh, _ := api.FetchUsage()
		if fresh != nil {
			wg.Add(1)
			go cache.Write(fresh, &wg)
			data = fresh
		}
	}

	if data == nil {
		fmt.Println("5h: –  7d: –")
		return
	}

	fhColor := render.ColorForPercentage(data.FiveHourPct)
	fhBar := render.ProgressBar(data.FiveHourPct, 10)
	fhCountdown := render.FormatCountdown(data.FiveHourResetsAt)

	sdColor := render.ColorForPercentage(data.SevenDayPct)
	sdBar := render.ProgressBar(data.SevenDayPct, 10)
	sdCountdown := render.FormatCountdown(data.SevenDayResetsAt)

	fmt.Printf("%s5h:[%s] %d%%%s ↺ %s  %s7d:[%s] %d%%%s ↺ %s\n",
		fhColor, fhBar, int(data.FiveHourPct), render.Reset, fhCountdown,
		sdColor, sdBar, int(data.SevenDayPct), render.Reset, sdCountdown)
	wg.Wait()
}
