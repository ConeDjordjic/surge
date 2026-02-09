package engine

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"

	"github.com/ConeDjordjic/surge/internal/config"
	"github.com/ConeDjordjic/surge/internal/stats"
)

type Engine struct {
	cfg       *config.Config
	collector *stats.Collector
	client    *http.Client
	limiter   *rate.Limiter
	done      chan struct{}
}

func New(cfg *config.Config) *Engine {
	transport := &http.Transport{
		MaxIdleConns:        cfg.Concurrency,
		MaxIdleConnsPerHost: cfg.Concurrency,
		DisableCompression:  true,
	}

	if cfg.Insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	client := &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	var limiter *rate.Limiter
	if cfg.Rate > 0 {
		limiter = rate.NewLimiter(rate.Limit(cfg.Rate), max(1, cfg.Concurrency))
	}

	return &Engine{
		cfg:       cfg,
		collector: stats.NewCollector(),
		client:    client,
		limiter:   limiter,
		done:      make(chan struct{}),
	}
}

func (e *Engine) Run(ctx context.Context) {
	defer close(e.done)

	if e.cfg.Requests == 0 && e.cfg.Duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, e.cfg.Duration)
		defer cancel()
	}

	e.collector.Start()

	var remaining atomic.Int64
	if e.cfg.Requests > 0 {
		remaining.Store(int64(e.cfg.Requests))
	}

	var wg sync.WaitGroup
	for range e.cfg.Concurrency {
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				if e.cfg.Requests > 0 && remaining.Add(-1) < 0 {
					return
				}

				if e.limiter != nil {
					if err := e.limiter.Wait(ctx); err != nil {
						return
					}
				}

				e.doRequest(ctx)
			}
		})
	}

	wg.Wait()
	e.collector.Finish()
}

func (e *Engine) doRequest(ctx context.Context) {
	var body io.Reader
	if e.cfg.Body != "" {
		body = strings.NewReader(e.cfg.Body)
	}

	req, err := http.NewRequestWithContext(ctx, e.cfg.Method, e.cfg.URL, body)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		e.collector.Record(stats.Result{Error: err.Error(), Timestamp: time.Now()})
		return
	}

	for k, v := range e.cfg.Headers {
		req.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := e.client.Do(req)
	latency := time.Since(start)

	if err != nil {
		if ctx.Err() != nil {
			return
		}
		e.collector.Record(stats.Result{
			Latency:   latency,
			Error:     shortenError(err.Error()),
			Timestamp: time.Now(),
		})
		return
	}

	n, _ := io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	e.collector.Record(stats.Result{
		StatusCode: resp.StatusCode,
		Latency:    latency,
		Bytes:      n,
		Timestamp:  time.Now(),
	})
}

func (e *Engine) Snapshot() stats.Snapshot {
	return e.collector.Snapshot()
}

func (e *Engine) Config() *config.Config {
	return e.cfg
}

func (e *Engine) Wait() {
	<-e.done
}

func shortenError(s string) string {
	if idx := strings.Index(s, "\": "); idx != -1 {
		s = s[idx+3:]
	}
	if len(s) > 60 {
		return s[:57] + "..."
	}
	return s
}
