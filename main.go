package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"time"

	"github.com/ConeDjordjic/surge/internal/config"
	"github.com/ConeDjordjic/surge/internal/engine"
	"github.com/ConeDjordjic/surge/internal/format"
	"github.com/ConeDjordjic/surge/internal/stats"
	"github.com/ConeDjordjic/surge/internal/tui"
)

func main() {
	cfg := config.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	eng := engine.New(cfg)

	if cfg.Headless || cfg.Output == "json" {
		eng.Run(ctx)
		outputResult(eng.Snapshot(), cfg)
		return
	}

	go eng.Run(ctx)

	if err := tui.Run(eng); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	stop()
	eng.Wait()
	outputResult(eng.Snapshot(), cfg)
}

func outputResult(s stats.Snapshot, cfg *config.Config) {
	if cfg.Output == "json" {
		printJSON(s, cfg)
	} else {
		printSummary(s)
	}
}

type jsonReport struct {
	URL         string           `json:"url"`
	Method      string           `json:"method"`
	Concurrency int              `json:"concurrency"`
	RateLimit   int              `json:"rate_limit"`
	DurationS   float64          `json:"duration_s"`
	Total       int64            `json:"total"`
	Success     int64            `json:"success"`
	Errors      int64            `json:"errors"`
	RPS         float64          `json:"rps"`
	Bytes       int64            `json:"bytes"`
	Latency     jsonLatency      `json:"latency"`
	StatusCodes map[int]int64    `json:"status_codes"`
	ErrorDetail map[string]int64 `json:"error_detail,omitempty"`
}

type jsonLatency struct {
	Min float64 `json:"min_ms"`
	Avg float64 `json:"avg_ms"`
	P50 float64 `json:"p50_ms"`
	P90 float64 `json:"p90_ms"`
	P95 float64 `json:"p95_ms"`
	P99 float64 `json:"p99_ms"`
	Max float64 `json:"max_ms"`
}

func ms(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}

func printJSON(s stats.Snapshot, cfg *config.Config) {
	report := jsonReport{
		URL:         cfg.URL,
		Method:      cfg.Method,
		Concurrency: cfg.Concurrency,
		RateLimit:   cfg.Rate,
		DurationS:   s.Duration.Seconds(),
		Total:       s.Total,
		Success:     s.Success,
		Errors:      s.Errors,
		RPS:         s.RPS,
		Bytes:       s.Bytes,
		Latency: jsonLatency{
			Min: ms(s.LatencyMin),
			Avg: ms(s.LatencyAvg),
			P50: ms(s.LatencyP50),
			P90: ms(s.LatencyP90),
			P95: ms(s.LatencyP95),
			P99: ms(s.LatencyP99),
			Max: ms(s.LatencyMax),
		},
		StatusCodes: s.StatusCodes,
		ErrorDetail: s.ErrorMap,
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(report)
}

func printSummary(s stats.Snapshot) {
	fmt.Println()
	fmt.Println("  Summary")
	fmt.Println("  ─────────────────────────────────────────")
	fmt.Printf("  Requests    %s in %s\n", format.Int(s.Total), s.Duration.Round(time.Millisecond))
	fmt.Printf("  Throughput  %.2f req/s\n", s.RPS)
	fmt.Printf("  Transfer    %s\n", format.Bytes(s.Bytes))

	fmt.Println()
	fmt.Println("  Latency")
	fmt.Printf("    min    %10s\n", format.Duration(s.LatencyMin))
	fmt.Printf("    avg    %10s\n", format.Duration(s.LatencyAvg))
	fmt.Printf("    p50    %10s\n", format.Duration(s.LatencyP50))
	fmt.Printf("    p90    %10s\n", format.Duration(s.LatencyP90))
	fmt.Printf("    p95    %10s\n", format.Duration(s.LatencyP95))
	fmt.Printf("    p99    %10s\n", format.Duration(s.LatencyP99))
	fmt.Printf("    max    %10s\n", format.Duration(s.LatencyMax))

	if len(s.StatusCodes) > 0 {
		fmt.Println()
		fmt.Println("  Status Codes")
		codes := make([]int, 0, len(s.StatusCodes))
		for k := range s.StatusCodes {
			codes = append(codes, k)
		}
		sort.Ints(codes)
		for _, code := range codes {
			count := s.StatusCodes[code]
			pct := float64(count) / float64(max(s.Total, 1)) * 100
			fmt.Printf("    %d    %8s  (%5.2f%%)\n", code, format.Int(count), pct)
		}
	}

	if len(s.ErrorMap) > 0 {
		fmt.Println()
		fmt.Println("  Errors")
		for msg, count := range s.ErrorMap {
			fmt.Printf("    %-40s  %s\n", msg, format.Int(count))
		}
	}

	fmt.Println()
}
