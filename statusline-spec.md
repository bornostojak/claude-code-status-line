# Claude Code Status Line — Go Implementation Spec

## Overview

A compiled Go binary that replaces the current bash script as the Claude Code
`statusLine` command. It reads a JSON payload from stdin on each invocation,
renders a single-line status bar to stdout, writes a human-readable summary to
`/tmp/claude-status-line-info`, and caches rate-limit values to disk so they
persist across invocations where the data is absent.

---

## Invocation

Claude Code calls the binary on every status-line update:

```
echo '<json>' | claude-statusline
```

The binary must complete and exit quickly (target: < 5 ms). It writes one line
to stdout (the status bar) and exits 0.

---

## Input JSON Schema

Fields provided by Claude Code (all may be absent/null — handle gracefully):

```json
{
  "model": {
    "display_name": "Claude Sonnet 4.6"
  },
  "workspace": {
    "current_dir": "/home/user/project"
  },
  "context_window": {
    "used_percentage": 42.5,
    "remaining_percentage": 57.5,
    "total_input_tokens": 85000,
    "total_output_tokens": 12000,
    "context_window_size": 200000
  },
  "rate_limits": {
    "five_hour": {
      "used_percentage": 91.0,
      "resets_at": 1738425600
    },
    "seven_day": {
      "used_percentage": 15.0,
      "resets_at": 1738857600
    }
  }
}
```

---

## Cache File

**Path:** `~/.claude/statusline-cache.json`

**Purpose:** Store the last known rate_limits values so they display
immediately on invocations where `rate_limits` is absent from stdin.

**Schema:**
```json
{
  "five_hour_pct": 91.0,
  "five_hour_resets_at": 1738425600,
  "seven_day_pct": 15.0,
  "seven_day_resets_at": 1738857600,
  "cached_at": 1738422000
}
```

**Behaviour:**
- On startup, read cache file concurrently with stdin parsing (goroutines).
- If stdin JSON contains `rate_limits`, update cache atomically (write to
  `.tmp` then rename).
- If stdin JSON does not contain `rate_limits`, fall back to cached values.
- Cache is considered stale if `cached_at` is older than 6 hours — show a
  `(stale)` indicator instead of percentage.

---

## Concurrency Model

Use goroutines + channels for all I/O so nothing blocks the critical path:

```
main()
  ├── go readStdin()        → chan InputJSON
  ├── go readCache()        → chan CacheData
  ├── <-both channels>
  ├── merge(input, cache)   → RenderData
  ├── go writeCache()       (fire-and-forget, only if rate_limits present)
  ├── go writeDebugFile()   (fire-and-forget)
  └── renderStatusLine()    → stdout  (sync, must be last)
```

`writeCache` and `writeDebugFile` are launched as goroutines after stdout is
written, then the process exits — they run concurrently with process teardown.
Use `sync.WaitGroup` only if you need to guarantee writes complete before exit;
otherwise fire-and-forget is acceptable since the next invocation will retry.

---

## Progress Bar Rendering

Bar width: **10 characters** using `█` (filled) and `░` (empty).

```go
func progressBar(pct float64, width int) string {
    filled := int(math.Round(pct / 100.0 * float64(width)))
    // clamp to [0, width]
    return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}
```

---

## Color Coding (ANSI)

| Usage %    | Color          | ANSI code     |
|------------|----------------|---------------|
| < 50%      | Green          | `\033[32m`    |
| 50% – 79%  | Yellow         | `\033[33m`    |
| ≥ 80%      | Red (bold)     | `\033[1;31m`  |
| Unknown    | Dim            | `\033[2m`     |

Reset: `\033[0m`

---

## Status Line Output Format

Single line to stdout, no trailing newline issues:

```
[dir]  Model  CTX:[████████░░] 82%  in:85K out:12K  │  5h:[█████████░] 91% ↺1h20m  7d:[██░░░░░░░░] 15% ↺5d3h
```

Segments:
1. `[dir]` — basename of `workspace.current_dir`, dim
2. `Model` — display_name with "Claude " stripped, dim
3. `CTX:` — context bar + percentage, colored by usage
4. `in:X out:X` — formatted token counts (K/M suffix), dim
5. `│` — separator
6. `5h:` — 5-hour plan usage bar + % + reset countdown, colored by usage
7. `7d:` — 7-day plan usage bar + % + reset countdown, colored by usage

If rate_limits are unavailable AND no cache exists: show `5h:– 7d:–`
If cache is stale: show `5h:91%(stale) 7d:15%(stale)`
If no context data yet (first invocation): show `[dir] Model — initialising...`

---

## Reset Countdown Format

```
< 1 min   → "now"
< 1 hour  → "42m"
< 1 day   → "1h20m"
≥ 1 day   → "5d3h"
```

---

## Debug File: `/tmp/claude-status-line-info`

Overwrite on each invocation. Human-readable:

```
Claude Code Status  (14:32:01)
──────────────────────────────────────────────
Context window  [████████░░] 82%
  Input tokens  :  85,432
  Output tokens :  12,891

Plan (5-hour)   [█████████░] 91%   resets in 1h 20m
Plan (7-day)    [██░░░░░░░░] 15%   resets in 5d 3h
  (values from cache, cached 4 min ago)
──────────────────────────────────────────────
```

Include `(values from cache, cached N min ago)` only when using cached data.
Include `(stale)` warning if cache is older than 6 hours.

---

## Token Formatting

```
< 1,000       → exact number   e.g. "847"
1,000–999,999 → K suffix       e.g. "85K"
≥ 1,000,000   → M suffix       e.g. "1.2M"
```

---

## Build & Installation

```
# Build
go build -o ~/.claude/claude-statusline ./cmd/claude-statusline

# settings.json entry
{
  "statusLine": {
    "type": "command",
    "command": "/home/<user>/.claude/claude-statusline"
  }
}
```

Target binary size: < 3 MB. No external dependencies beyond Go stdlib.

---

## Error Handling

- Malformed stdin JSON → render `[dir] Model — bad input` to stdout, exit 0
- Cache read failure → proceed without cache, no crash
- Cache write failure → silently ignore (non-critical)
- Debug file write failure → silently ignore (non-critical)
- All errors written to stderr are ignored by Claude Code

---

## File Structure

```
~/.claude/statusline/
  cmd/
    claude-statusline/
      main.go
  internal/
    cache/
      cache.go       # read/write cache file
    render/
      bar.go         # progress bar + color helpers
      format.go      # token/time formatting
      statusline.go  # compose status line string
      debugfile.go   # write /tmp/claude-status-line-info
    model/
      input.go       # JSON input structs
      cache.go       # cache JSON structs
  go.mod
```

---

## Acceptance Criteria

- [ ] Binary exits in < 5 ms on a warm filesystem (cache already exists)
- [ ] Rate limit values persist across sessions via cache file
- [ ] Progress bars display for context window, 5h usage, and 7d usage
- [ ] Colors update correctly at 50% and 80% thresholds
- [ ] Reset countdown is accurate to the minute
- [ ] `/tmp/claude-status-line-info` is always overwritten (not appended)
- [ ] No panic on any missing/null JSON field
- [ ] Binary is statically linked, no runtime dependencies
