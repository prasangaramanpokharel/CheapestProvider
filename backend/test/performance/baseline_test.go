package performance_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// BenchmarkBaselineLatency measures baseline performance of the full request path
func BenchmarkBaselineLatency(b *testing.B) {
	env := helpers.NewTestEnv(b)

	// Create test user and API key
	user, err := env.Store.CreateUser(context.Background(), "perf@test.com", "", nil)
	if err != nil {
		b.Fatal(err)
	}

	// Add credits to wallet
	_, err = env.Store.CreditWallet(context.Background(), store.CreditParams{
		UserID:      user.ID,
		Amount:      1000.0,
		Type:        "deposit",
		Description: "test setup",
	})
	if err != nil {
		b.Fatal(err)
	}

	token, _, _ := env.Tokens.IssueAccess(user.ID)

	payload := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []map[string]string{
			{"role": "user", "content": "Hello, world!"},
		},
		"max_tokens": 10,
	}
	body, _ := json.Marshal(payload)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("POST", env.URL("/v1/messages"), bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}

// TestLatencyBreakdown measures latency of each component
func TestLatencyBreakdown(t *testing.T) {
	env := helpers.NewTestEnv(t)

	// Create test user
	user, err := env.Store.CreateUser(context.Background(), "perf@test.com", "", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Add credits
	_, err = env.Store.CreditWallet(context.Background(), store.CreditParams{
		UserID:      user.ID,
		Amount:      1000.0,
		Type:        "deposit",
		Description: "test setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	token, _, _ := env.Tokens.IssueAccess(user.ID)

	// Measure model routing
	start := time.Now()
	_, err = env.Store.GetModelBySlug(context.Background(), "gpt-4o-mini")
	routingTime := time.Since(start)
	t.Logf("Model routing (DB query): %v", routingTime)

	// Measure cache key generation
	req := provider.ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []provider.Message{
			{Role: "user", Content: "Hello"},
		},
		MaxTokens: 10,
	}
	start = time.Now()
	_ = cache.ResponseKey(req)
	keyGenTime := time.Since(start)
	t.Logf("Cache key generation: %v", keyGenTime)

	// Measure full request
	payload := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []map[string]string{
			{"role": "user", "content": "Hello"},
		},
		"max_tokens": 10,
	}
	body, _ := json.Marshal(payload)

	start = time.Now()
	httpReq, _ := http.NewRequest("POST", env.URL("/v1/messages"), bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(httpReq)
	totalTime := time.Since(start)
	if resp != nil {
		resp.Body.Close()
	}

	// Report breakdown
	t.Logf("\n=== LATENCY BREAKDOWN ===")
	t.Logf("Model routing:     %v", routingTime)
	t.Logf("Cache key gen:     %v", keyGenTime)
	t.Logf("Full HTTP request: %v", totalTime)
	t.Logf("Status: %d", resp.StatusCode)
}

// BenchmarkCacheKeyGeneration measures cache key generation performance
func BenchmarkCacheKeyGeneration(b *testing.B) {
	req := provider.ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []provider.Message{
			{Role: "user", Content: "Hello, world! This is a test prompt."},
		},
		MaxTokens: 100,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cache.ResponseKey(req)
	}
}

// BenchmarkDatabaseRouting measures model resolution performance
func BenchmarkDatabaseRouting(b *testing.B) {
	env := helpers.NewTestEnv(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = env.Store.GetModelBySlug(context.Background(), "gpt-4o-mini")
	}
}

// TestProviderLatency measures provider call time separately
func TestProviderLatency(t *testing.T) {
	env := helpers.NewTestEnv(t)

	// Mock provider is already registered as "openai"
	req := provider.ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []provider.Message{
			{Role: "user", Content: "Hello"},
		},
		MaxTokens: 10,
	}

	start := time.Now()
	_, err := env.Provider.CreateMessage(context.Background(), req)
	providerTime := time.Since(start)

	if err == nil {
		t.Logf("Mock provider call time: %v", providerTime)
	} else {
		t.Logf("Provider error: %v", err)
	}
}
