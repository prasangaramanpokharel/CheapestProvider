//go:build load

// Load harness. Run with:
//
//	go test -tags=load -run TestLoad -v ./test/benchmark/...
//
// Simulates concurrent users hitting /messages against the in-memory stack and
// reports latency percentiles, throughput, and error rate per level. This
// isolates gateway overhead (mock provider, no DB), so numbers reflect the
// framework — not upstream provider or Neon latency.
package benchmark

import (
	"bytes"
	"io"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/test/helpers"
)

func TestLoad(t *testing.T) {
	e := helpers.NewTestEnv(t)
	key := setupBenchUser(t, e)
	url := e.URL("/api/v1/messages")

	for _, users := range []int{100, 500, 1000, 5000, 10000} {
		runLevel(t, url, key, users)
	}
}

// maxConcurrency bounds in-flight requests so the client doesn't exhaust local
// sockets/file descriptors (a client-OS limit, not the gateway). Real load
// tools (k6, vegeta) work the same way: a fixed worker pool drains a request
// queue. "users" here is the total request count for the level.
const maxConcurrency = 512

func runLevel(t *testing.T, url, key string, users int) {
	concurrency := users
	if concurrency > maxConcurrency {
		concurrency = maxConcurrency
	}
	tr := &http.Transport{
		MaxIdleConns:        concurrency,
		MaxIdleConnsPerHost: concurrency,
		IdleConnTimeout:     30 * time.Second,
	}
	client := &http.Client{Timeout: 30 * time.Second, Transport: tr}
	defer client.CloseIdleConnections()

	latencies := make([]time.Duration, users)
	var errCount int64
	sem := make(chan struct{}, concurrency)

	var wg sync.WaitGroup
	wg.Add(users)
	start := time.Now()
	for i := 0; i < users; i++ {
		sem <- struct{}{}
		go func(idx int) {
			defer wg.Done()
			defer func() { <-sem }()
			t0 := time.Now()
			req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(messageBody))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("x-api-key", key)
			resp, err := client.Do(req)
			if err != nil {
				atomic.AddInt64(&errCount, 1)
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				atomic.AddInt64(&errCount, 1)
			}
			latencies[idx] = time.Since(t0)
		}(i)
	}
	wg.Wait()
	total := time.Since(start)

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p := func(q float64) time.Duration {
		if len(latencies) == 0 {
			return 0
		}
		idx := int(q * float64(len(latencies)-1))
		return latencies[idx]
	}
	throughput := float64(users) / total.Seconds()
	errRate := float64(errCount) / float64(users) * 100

	t.Logf("reqs=%-6d conc=%-4d total=%-9v thrpt=%8.0f req/s  p50=%-9v p95=%-9v p99=%-9v  errors=%.2f%%",
		users, concurrency, total.Round(time.Millisecond), throughput,
		p(0.50).Round(time.Microsecond), p(0.95).Round(time.Microsecond), p(0.99).Round(time.Microsecond), errRate)

	if errRate > 1.0 {
		t.Errorf("error rate %.2f%% exceeds 1%% at %d users", errRate, users)
	}
}
