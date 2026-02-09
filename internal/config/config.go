package config

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	URL         string
	Method      string
	Headers     map[string]string
	Body        string
	Concurrency int
	Duration    time.Duration
	Requests    int
	Timeout     time.Duration
	Rate        int
	Output      string
	Insecure    bool
	Headless    bool
}

type headerSlice []string

func (h *headerSlice) String() string { return strings.Join(*h, ", ") }
func (h *headerSlice) Set(value string) error {
	*h = append(*h, value)
	return nil
}

func Parse() *Config {
	cfg := &Config{
		Headers: make(map[string]string),
	}

	var headers headerSlice

	flag.IntVar(&cfg.Concurrency, "c", 10, "number of concurrent workers")
	flag.DurationVar(&cfg.Duration, "d", 10*time.Second, "test duration (e.g. 30s, 1m)")
	flag.IntVar(&cfg.Requests, "n", 0, "total requests (overrides -d)")
	flag.StringVar(&cfg.Method, "m", "GET", "HTTP method")
	flag.Var(&headers, "H", "HTTP header 'Key: Value' (repeatable)")
	flag.StringVar(&cfg.Body, "body", "", "request body (use @file to read from file)")
	flag.DurationVar(&cfg.Timeout, "t", 10*time.Second, "request timeout")
	flag.IntVar(&cfg.Rate, "r", 0, "rate limit in requests/sec (0 = unlimited)")
	flag.StringVar(&cfg.Output, "o", "text", "output format: text, json")
	flag.BoolVar(&cfg.Insecure, "k", false, "skip TLS verification")
	flag.BoolVar(&cfg.Headless, "headless", false, "disable TUI, print summary only")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: surge [options] <url>\n\n")
		fmt.Fprintf(os.Stderr, "A high-performance HTTP load testing tool.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  surge https://example.com\n")
		fmt.Fprintf(os.Stderr, "  surge -c 100 -d 30s https://api.example.com/health\n")
		fmt.Fprintf(os.Stderr, "  surge -m POST -body '{\"key\":\"val\"}' -H 'Content-Type: application/json' https://api.example.com\n")
		fmt.Fprintf(os.Stderr, "  surge -m POST -body @payload.json https://api.example.com\n")
		fmt.Fprintf(os.Stderr, "  surge -r 500 -c 50 -d 1m https://api.example.com/health\n")
		fmt.Fprintf(os.Stderr, "  surge -headless -o json https://api.example.com | jq .\n")
	}

	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	cfg.URL = flag.Arg(0)

	if _, err := url.ParseRequestURI(cfg.URL); err != nil {
		fmt.Fprintf(os.Stderr, "invalid URL: %s\n", cfg.URL)
		os.Exit(1)
	}

	for _, h := range headers {
		parts := strings.SplitN(h, ":", 2)
		if len(parts) == 2 {
			cfg.Headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}

	if cfg.Concurrency < 1 {
		cfg.Concurrency = 1
	}

	if strings.HasPrefix(cfg.Body, "@") {
		path := cfg.Body[1:]
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cannot read body file: %v\n", err)
			os.Exit(1)
		}
		cfg.Body = string(data)

		if _, ok := cfg.Headers["Content-Type"]; !ok {
			switch filepath.Ext(path) {
			case ".json":
				cfg.Headers["Content-Type"] = "application/json"
			case ".xml":
				cfg.Headers["Content-Type"] = "application/xml"
			case ".yaml", ".yml":
				cfg.Headers["Content-Type"] = "application/yaml"
			}
		}
	}

	return cfg
}
