package main

import (
	"claude-statusline/internal/cache"
	"claude-statusline/internal/model"
	"claude-statusline/internal/render"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

func readStdin(ch chan<- *model.Input) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		ch <- nil
		return
	}

	os.WriteFile("/tmp/claude-session-data.json", data, 0644)

	var input model.Input
	if err := json.Unmarshal(data, &input); err != nil {
		ch <- nil
		return
	}
	ch <- &input
}

func readCache(ch chan<- *model.CacheData) {
	ch <- cache.Read()
}

func main() {
	stdinCh := make(chan *model.Input, 1)
	cacheCh := make(chan *model.CacheData, 1)

	go readStdin(stdinCh)
	go readCache(cacheCh)

	input := <-stdinCh
	cachedData := <-cacheCh

	if input == nil {
		fmt.Print("— bad input")
		os.Exit(0)
	}

	var renderData render.RenderData
	renderData.Input = input
	renderData.Cache = cachedData

	if input.RateLimits != nil {
		now := time.Now().Unix()
		newCache := &model.CacheData{
			CachedAt: now,
		}

		if input.RateLimits.FiveHour != nil {
			newCache.FiveHourPct = input.RateLimits.FiveHour.UsedPercentage
			newCache.FiveHourResetsAt = input.RateLimits.FiveHour.ResetsAt
		} else if cachedData != nil {
			newCache.FiveHourPct = cachedData.FiveHourPct
			newCache.FiveHourResetsAt = cachedData.FiveHourResetsAt
		}

		if input.RateLimits.SevenDay != nil {
			newCache.SevenDayPct = input.RateLimits.SevenDay.UsedPercentage
			newCache.SevenDayResetsAt = input.RateLimits.SevenDay.ResetsAt
		} else if cachedData != nil {
			newCache.SevenDayPct = cachedData.SevenDayPct
			newCache.SevenDayResetsAt = cachedData.SevenDayResetsAt
		}

		go cache.Write(newCache)
		renderData.Cache = newCache
	}

	fmt.Print(render.StatusLine(&renderData))

	go render.DebugFile(input, renderData.Cache)
}
