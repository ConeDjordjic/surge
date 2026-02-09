# surge

A high-performance HTTP load testing tool with a real-time TUI dashboard.

![surge demo](demo.svg)

## Install

```
go install github.com/ConeDjordjic/surge@latest
```

## Usage

```
surge [options] <url>
```

### Examples

```bash
# Basic load test — 10 workers for 10 seconds
surge https://api.example.com/health

# 200 concurrent workers, 30 second duration
surge -c 200 -d 30s https://api.example.com/health

# Rate-limited to 500 req/s
surge -r 500 -c 50 -d 1m https://api.example.com/health

# POST with JSON payload from file
surge -m POST -body @payload.json https://api.example.com/users

# JSON output for CI pipelines
surge -headless -o json -c 100 -d 30s https://api.example.com | jq .latency.p99_ms
```

### Flags

```
-c int          concurrent workers (default 10)
-d duration     test duration (default 10s)
-n int          total requests (overrides -d)
-r int          rate limit in req/s (0 = unlimited)
-m string       HTTP method (default GET)
-H value        HTTP header, repeatable (-H 'Key: Value')
-body string    request body (use @file to read from file)
-t duration     request timeout (default 10s)
-o string       output format: text, json (default text)
-k              skip TLS verification
-headless       disable TUI, print summary only
```

## Architecture

```
main.go                        entry point, CLI routing, summary output
internal/
  config/config.go             flag parsing, @file body loading, validation
  engine/engine.go             worker pool, token-bucket rate limiter, HTTP execution
  stats/stats.go               thread-safe collector, percentile calculation, snapshots
  stats/stats_test.go          unit tests, concurrency tests, benchmarks
  format/format.go             duration, byte, number formatting
  tui/tui.go                   real-time terminal dashboard (bubbletea)
```

**Concurrency model**: N goroutines managed by `sync.WaitGroup.Go`, each pulling from a shared `rate.Limiter` (token bucket) before executing requests. Results are recorded into a mutex-protected collector. The TUI polls point-in-time snapshots every 250ms without blocking workers.

## License

MIT
