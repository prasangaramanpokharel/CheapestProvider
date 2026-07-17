package messages

import (
	"log/slog"
	"net/http"
	"testing"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"

	"github.com/alicebob/miniredis/v2"
)

// withCache builds a real (miniredis-backed) response cache and injects it.
func withCache(t *testing.T) func(*v1.Server) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	t.Cleanup(mr.Close)
	c, err := cache.New(t.Context(), "redis://"+mr.Addr())
	if err != nil {
		t.Fatalf("cache connect: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	rc := cache.NewResponseCache(c, slog.Default())
	return func(s *v1.Server) { s.Cache = rc }
}

// prepareCached mirrors prepare() but wires a response cache into the server.
func prepareCached(t *testing.T, balance float64) (*helpers.TestEnv, string) {
	e := helpers.NewTestEnv(t, withCache(t))
	userID, access := helpers.RegisterUser(t, e, "cache@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.AddModel("gpt-priced", "openai", 1000, 2000)
	e.Store.SetBalance(userID, balance)
	return e, key
}

// TestResponseCacheHitSkipsProvider verifies that an identical second request is
// served from the cache: the provider is called once, the cached row records a
// cache read with zero provider cost, and the user is still billed full price.
func TestResponseCacheHitSkipsProvider(t *testing.T) {
	e, key := prepareCached(t, 100)
	e.Store.SetMargin(1.30)
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000},
	}
	body := fixtures.ValidMessageRequest("gpt-priced")

	// First call: provider is hit, response cached.
	status, resp := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key), body)
	helpers.AssertStatus(t, http.StatusOK, status, resp)

	first, _ := e.Store.LastUsage()
	if first.CacheReadTokens != 0 {
		t.Fatalf("first call should not be a cache read, got %d", first.CacheReadTokens)
	}
	if first.EstimatedCost < 4.99 {
		t.Fatalf("first call should record provider cost ~5, got %f", first.EstimatedCost)
	}

	// Second identical call: served from cache, provider not called again.
	status, resp = helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key), body)
	helpers.AssertStatus(t, http.StatusOK, status, resp)

	if calls := e.Provider.Calls(); calls != 1 {
		t.Fatalf("provider called %d times, want 1 (second served from cache)", calls)
	}

	hit, _ := e.Store.LastUsage()
	if hit.CacheReadTokens != 1000 {
		t.Fatalf("cache hit read tokens = %d, want 1000", hit.CacheReadTokens)
	}
	if hit.EstimatedCost != 0 {
		t.Fatalf("cache hit provider cost = %f, want 0 (no upstream spend)", hit.EstimatedCost)
	}
	if hit.CreditsCharged < 6.49 || hit.CreditsCharged > 6.51 {
		t.Fatalf("cache hit charged = %f, want ~6.5 (full price × margin)", hit.CreditsCharged)
	}

	// Two ledger rows, two usage rows: both requests billed.
	if e.Store.LedgerCount() != 2 {
		t.Fatalf("ledger rows = %d, want 2", e.Store.LedgerCount())
	}
	if e.Store.UsageCount() != 2 {
		t.Fatalf("usage rows = %d, want 2", e.Store.UsageCount())
	}
}

// TestResponseCacheKeyDeterminism locks the key contract: identical requests
// share a key; a changed model does not.
func TestResponseCacheKeyDeterminism(t *testing.T) {
	base := provider.ChatRequest{
		Model:     "gpt-priced",
		System:    "sys",
		Messages:  []provider.Message{{Role: "user", Content: "hello"}},
		MaxTokens: 128,
	}
	same := base
	if cache.ResponseKey(base) != cache.ResponseKey(same) {
		t.Fatal("identical requests must produce the same key")
	}
	diff := base
	diff.Model = "other-model"
	if cache.ResponseKey(base) == cache.ResponseKey(diff) {
		t.Fatal("different models must produce different keys")
	}
}

// TestResponseCacheKeyNormalization verifies that prompts differing only in
// transport-level whitespace (CRLF vs LF, surrounding whitespace) collapse onto
// the same cache key — each such collision is a 100%-margin cache hit. Prompts
// differing in significant internal whitespace must NOT collide.
func TestResponseCacheKeyNormalization(t *testing.T) {
	base := provider.ChatRequest{
		Model:     "gpt-priced",
		System:    "sys",
		Messages:  []provider.Message{{Role: "user", Content: "hello"}},
		MaxTokens: 128,
	}

	// CRLF vs LF and outer whitespace normalize to the same key.
	crlf := base
	crlf.System = "  sys  "
	crlf.Messages = []provider.Message{{Role: "user", Content: "hello\r\n"}}
	if cache.ResponseKey(base) != cache.ResponseKey(crlf) {
		t.Fatal("whitespace-only differences must produce the same key")
	}

	// Significant internal whitespace stays distinct (never serve a wrong answer).
	internal := base
	internal.Messages = []provider.Message{{Role: "user", Content: "he  llo"}}
	if cache.ResponseKey(base) == cache.ResponseKey(internal) {
		t.Fatal("internal whitespace is significant and must produce a different key")
	}
}
