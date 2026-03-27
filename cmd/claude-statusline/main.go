package main

import (
	"claude-statusline/internal/api"
	"claude-statusline/internal/cache"
	"claude-statusline/internal/model"
	"claude-statusline/internal/render"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

var debugMode bool
var showSevenDay bool
var showDir bool
var rawStdin string

func readStdin(ch chan<- *model.Input) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		ch <- nil
		return
	}

	rawStdin = string(data)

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
	var wg sync.WaitGroup
	for _, arg := range os.Args {
		if arg == "--debug" {
			debugMode = true
		}
		if arg == "--seven-day" {
			showSevenDay = true
		}
		if arg == "--dir" {
			showDir = true
		}
	}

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
	renderData.ShowSevenDay = showSevenDay
	renderData.ShowDir = showDir

	var apiData *model.CacheData
	var rawAPIResponse string
	if cache.IsStale(cachedData) {
		apiData, rawAPIResponse = api.FetchUsage()
		// fmt.Fprintf(os.Stderr, "\n\n%s\n\n%#v\n\n", rawAPIResponse, apiData)
		if apiData != nil {
			// fmt.Fprintf(os.Stderr, "\n\n%s\n\n%#v\n\n", rawAPIResponse, apiData)
			if apiData.IsRateLimited {
				renderData.Cache = cachedData
				renderData.Cache.IsRateLimited = true
			} else {
				wg.Add(1)
				renderData.Cache = apiData
				go cache.Write(apiData, &wg)
			}
		}
	}

	if debugMode {
		writeDebugFile(rawStdin, rawAPIResponse)
	}

	fmt.Print(render.StatusLine(&renderData))

	go render.DebugFile(input, renderData.Cache)
	wg.Wait()
}

func writeDebugFile(stdin, apiResponse string) {
	var sb strings.Builder
	sb.WriteString("=== INPUT JSON ===\n")
	sb.WriteString(stdin)
	sb.WriteString("\n\n=== API RESPONSE ===\n")
	sb.WriteString(apiResponse)
	sb.WriteString("\n")
	os.WriteFile(".claude-status-line.debug", []byte(sb.String()), 0644)
}
