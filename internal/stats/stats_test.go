package stats

import (
	"sync"
	"testing"
	"time"
)

func TestCollectorBasic(t *testing.T) {
	c := NewCollector()
	c.Start()

	c.Record(Result{StatusCode: 200, Latency: 10 * time.Millisecond, Bytes: 100})
	c.Record(Result{StatusCode: 200, Latency: 20 * time.Millisecond, Bytes: 200})
	c.Record(Result{StatusCode: 404, Latency: 5 * time.Millisecond, Bytes: 50})
	c.Record(Result{Error: "connection refused", Latency: 2 * time.Millisecond})

	snap := c.Snapshot()

	if snap.Total != 4 {
		t.Errorf("Total: got %d, want 4", snap.Total)
	}
	if snap.Success != 3 {
		t.Errorf("Success: got %d, want 3", snap.Success)
	}
	if snap.Errors != 1 {
		t.Errorf("Errors: got %d, want 1", snap.Errors)
	}
	if snap.StatusCodes[200] != 2 {
		t.Errorf("StatusCodes[200]: got %d, want 2", snap.StatusCodes[200])
	}
	if snap.StatusCodes[404] != 1 {
		t.Errorf("StatusCodes[404]: got %d, want 1", snap.StatusCodes[404])
	}
	if snap.Bytes != 350 {
		t.Errorf("Bytes: got %d, want 350", snap.Bytes)
	}
	if snap.ErrorMap["connection refused"] != 1 {
		t.Errorf("ErrorMap[connection refused]: got %d, want 1", snap.ErrorMap["connection refused"])
	}
}

func TestCollectorPercentiles(t *testing.T) {
	c := NewCollector()
	c.Start()

	for i := 1; i <= 100; i++ {
		c.Record(Result{
			StatusCode: 200,
			Latency:    time.Duration(i) * time.Millisecond,
		})
	}

	snap := c.Snapshot()

	if snap.LatencyMin != 1*time.Millisecond {
		t.Errorf("Min: got %v, want 1ms", snap.LatencyMin)
	}
	if snap.LatencyMax != 100*time.Millisecond {
		t.Errorf("Max: got %v, want 100ms", snap.LatencyMax)
	}
	// p50 should be around 50ms (index 49 = 50ms)
	if snap.LatencyP50 < 49*time.Millisecond || snap.LatencyP50 > 51*time.Millisecond {
		t.Errorf("P50: got %v, want ~50ms", snap.LatencyP50)
	}
	// p99 should be around 99ms
	if snap.LatencyP99 < 98*time.Millisecond || snap.LatencyP99 > 100*time.Millisecond {
		t.Errorf("P99: got %v, want ~99ms", snap.LatencyP99)
	}
}

func TestCollectorEmpty(t *testing.T) {
	c := NewCollector()
	c.Start()

	snap := c.Snapshot()

	if snap.Total != 0 {
		t.Errorf("Total: got %d, want 0", snap.Total)
	}
	if snap.LatencyAvg != 0 {
		t.Errorf("LatencyAvg: got %v, want 0", snap.LatencyAvg)
	}
}

func TestCollectorConcurrent(t *testing.T) {
	c := NewCollector()
	c.Start()

	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 100 {
				c.Record(Result{StatusCode: 200, Latency: time.Millisecond})
			}
		})
	}
	wg.Wait()

	snap := c.Snapshot()
	if snap.Total != 10000 {
		t.Errorf("Total: got %d, want 10000", snap.Total)
	}
}

func TestCollectorDone(t *testing.T) {
	c := NewCollector()
	c.Start()

	snap := c.Snapshot()
	if snap.Done {
		t.Error("expected Done=false before Finish()")
	}

	c.Finish()

	snap = c.Snapshot()
	if !snap.Done {
		t.Error("expected Done=true after Finish()")
	}
}

func BenchmarkRecord(b *testing.B) {
	c := NewCollector()
	c.Start()
	r := Result{StatusCode: 200, Latency: 10 * time.Millisecond, Bytes: 1024}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c.Record(r)
		}
	})
}
