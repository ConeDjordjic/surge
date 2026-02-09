package stats

import (
	"maps"
	"slices"
	"sync"
	"time"
)

type Result struct {
	StatusCode int
	Latency    time.Duration
	Bytes      int64
	Error      string
	Timestamp  time.Time
}

type Snapshot struct {
	Duration    time.Duration
	Total       int64
	Success     int64
	Errors      int64
	Bytes       int64
	RPS         float64
	LatencyAvg  time.Duration
	LatencyMin  time.Duration
	LatencyP50  time.Duration
	LatencyP90  time.Duration
	LatencyP95  time.Duration
	LatencyP99  time.Duration
	LatencyMax  time.Duration
	StatusCodes map[int]int64
	ErrorMap    map[string]int64
	Done        bool
}

type Collector struct {
	mu        sync.RWMutex
	latencies []time.Duration
	codes     map[int]int64
	errs      map[string]int64
	errTotal  int64
	total     int64
	bytes     int64
	start     time.Time
	done      bool
}

func NewCollector() *Collector {
	return &Collector{
		latencies: make([]time.Duration, 0, 10000),
		codes:     make(map[int]int64),
		errs:      make(map[string]int64),
	}
}

func (c *Collector) Start() {
	c.mu.Lock()
	c.start = time.Now()
	c.mu.Unlock()
}

func (c *Collector) Record(r Result) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.total++
	c.bytes += r.Bytes
	c.latencies = append(c.latencies, r.Latency)

	if r.Error != "" {
		c.errTotal++
		c.errs[r.Error]++
	} else {
		c.codes[r.StatusCode]++
	}
}

func (c *Collector) Finish() {
	c.mu.Lock()
	c.done = true
	c.mu.Unlock()
}

func (c *Collector) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	elapsed := time.Since(c.start)

	snap := Snapshot{
		Duration:    elapsed,
		Total:       c.total,
		Success:     c.total - c.errTotal,
		Errors:      c.errTotal,
		Bytes:       c.bytes,
		StatusCodes: make(map[int]int64, len(c.codes)),
		ErrorMap:    make(map[string]int64, len(c.errs)),
		Done:        c.done,
	}

	maps.Copy(snap.StatusCodes, c.codes)
	maps.Copy(snap.ErrorMap, c.errs)

	if elapsed.Seconds() > 0 {
		snap.RPS = float64(c.total) / elapsed.Seconds()
	}

	n := len(c.latencies)
	if n > 0 {
		sorted := make([]time.Duration, n)
		copy(sorted, c.latencies)
		slices.Sort(sorted)

		snap.LatencyMin = sorted[0]
		snap.LatencyMax = sorted[n-1]
		snap.LatencyP50 = pct(sorted, 50)
		snap.LatencyP90 = pct(sorted, 90)
		snap.LatencyP95 = pct(sorted, 95)
		snap.LatencyP99 = pct(sorted, 99)

		var sum time.Duration
		for _, d := range sorted {
			sum += d
		}
		snap.LatencyAvg = sum / time.Duration(n)
	}

	return snap
}

func pct(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p / 100)
	return sorted[idx]
}
