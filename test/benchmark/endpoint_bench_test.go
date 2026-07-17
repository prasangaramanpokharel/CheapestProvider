package benchmark

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// messageBody is a small, fixed /messages request used by benchmarks + load.
var messageBody = []byte(`{"model":"gpt-bench","max_tokens":16,"messages":[{"role":"user","content":"hi"}]}`)

// setupBenchUser provisions a funded user + API key + priced model directly in
// the in-memory store and returns the plaintext API key.
func setupBenchUser(tb testing.TB, e *helpers.TestEnv) string {
	tb.Helper()
	ctx := context.Background()
	u, err := e.Store.CreateUser(ctx, "bench@test.local", "hash", nil)
	if err != nil {
		tb.Fatalf("create user: %v", err)
	}
	gen, _ := auth.GenerateAPIKey()
	if _, err := e.Store.CreateAPIKey(ctx, u.ID, nil, "personal", gen.Prefix, gen.Hash, nil, nil); err != nil {
		tb.Fatalf("create key: %v", err)
	}
	e.Store.AddModel("gpt-bench", "openai", 1000, 2000)
	e.Store.SetBalance(u.ID, 1e18) // effectively unlimited for the run
	return gen.Full
}

// BenchmarkMessageEndpoint measures the full HTTP path: auth -> route -> mock
// provider -> billing -> usage log -> JSON response.
func BenchmarkMessageEndpoint(b *testing.B) {
	e := helpers.NewTestEnv(b)
	key := setupBenchUser(b, e)
	client := e.Server.Client()
	url := e.URL("/api/v1/messages")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(messageBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-api-key", key)
		resp, err := client.Do(req)
		if err != nil {
			b.Fatalf("request: %v", err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b.Fatalf("status %d", resp.StatusCode)
		}
	}
}

// BenchmarkHealthEndpoint is a lightweight baseline (no auth, no store writes).
func BenchmarkHealthEndpoint(b *testing.B) {
	e := helpers.NewTestEnv(b)
	client := e.Server.Client()
	url := e.URL("/api/v1/health")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := client.Get(url)
		if err != nil {
			b.Fatalf("request: %v", err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
}
