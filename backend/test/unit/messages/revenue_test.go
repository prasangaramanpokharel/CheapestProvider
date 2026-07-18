package messages

import (
	"net/http"
	"testing"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// TestCacheDiscountCapturedAsMargin verifies R2: when the provider serves some
// input tokens from ITS prompt cache, the user still pays the full metered rate
// but our recorded provider cost drops by the cache-read discount — the spread
// becomes margin.
func TestCacheDiscountCapturedAsMargin(t *testing.T) {
	e, key := prepare(t, 100)
	e.Store.SetMargin(1.0) // isolate the discount from any markup

	// Provider prices: 1000/1M input, 2000/1M output; cache-read rate 100/1M.
	e.Store.SetModelCacheReadCost("gpt-priced", 100)

	// 1000 in (800 served from provider cache) / 2000 out.
	// meteredCost = 1000/1e6*1000 + 2000/1e6*2000 = 1 + 4 = 5 credits.
	// saved = 800/1e6 * (1000 - 100) = 0.72 → providerCost = 5 - 0.72 = 4.28.
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000, CacheReadTokens: 800},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	// User still pays the full metered 5 credits (margin 1.0).
	w, _ := e.Store.GetWalletByUser(t.Context(), userIDFromKey(t, e, key))
	if diff := 100 - w.Balance; diff < 4.99 || diff > 5.01 {
		t.Fatalf("debit = %f, want ~5 (user pays full metered rate)", diff)
	}

	// Recorded provider cost is discounted → the spread is margin.
	u, ok := e.Store.LastUsage()
	if !ok {
		t.Fatal("no usage recorded")
	}
	if u.EstimatedCost < 4.27 || u.EstimatedCost > 4.29 {
		t.Fatalf("estimated_cost = %f, want ~4.28 (metered 5 − cache discount 0.72)", u.EstimatedCost)
	}
	if u.CreditsCharged <= u.EstimatedCost {
		t.Fatal("charged must exceed recorded cost (discount became margin)")
	}
}

// TestCacheDiscountSkippedWithoutCacheRate guards the production bug: a model
// whose active pricing row has a NULL cache_read_cost (e.g. deepseek-v3.2 on
// Comet, which bills cached tokens at the full input rate) must record the full
// provider cost — a missing rate is "no discount", not "cache is free".
func TestCacheDiscountSkippedWithoutCacheRate(t *testing.T) {
	e, key := prepare(t, 100)
	e.Store.SetMargin(1.0)
	// No SetModelCacheReadCost → CacheReadSet stays false → discount must skip.

	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000, CacheReadTokens: 800},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	u, ok := e.Store.LastUsage()
	if !ok {
		t.Fatal("no usage recorded")
	}
	if u.EstimatedCost < 4.99 || u.EstimatedCost > 5.01 {
		t.Fatalf("estimated_cost = %f, want ~5 (NULL cache rate = no discount)", u.EstimatedCost)
	}
}

// TestCacheDiscountIgnoredWithoutRate confirms that a cache-read rate that is
// not cheaper than the input rate yields no discount: cost equals the full
// metered price.
func TestCacheDiscountIgnoredWithoutRate(t *testing.T) {
	e, key := prepare(t, 100)
	e.Store.SetMargin(1.0)
	// Cache-read rate equal to the input rate → no saving.
	e.Store.SetModelCacheReadCost("gpt-priced", 1000)

	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000, CacheReadTokens: 800},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	u, ok := e.Store.LastUsage()
	if !ok {
		t.Fatal("no usage recorded")
	}
	if u.EstimatedCost < 4.99 || u.EstimatedCost > 5.01 {
		t.Fatalf("estimated_cost = %f, want ~5 (no discount when cache rate == input rate)", u.EstimatedCost)
	}
}

// TestCacheDiscountSkippedOnFallbackProvider guards the fix: when the fallback
// aggregator serves the call (as this model's native provider OR as the
// fallback), it must record full provider cost and log zero cache-read, since
// the aggregator bills cached tokens at the full input rate.
func TestCacheDiscountSkippedOnFallbackProvider(t *testing.T) {
	e := helpers.NewTestEnv(t, func(s *v1.Server) { s.FallbackProvider = "openai" })
	userID, access := helpers.RegisterUser(t, e, "fallback@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	// The only registered provider ("openai") is the configured aggregator, so
	// whatever it serves must not receive a cache discount.
	e.Store.AddModel("gpt-priced", "openai", 1000, 2000)
	e.Store.SetModelCacheReadCost("gpt-priced", 100)
	e.Store.SetBalance(userID, 100)
	e.Store.SetMargin(1.0)

	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000, CacheReadTokens: 800},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	u, ok := e.Store.LastUsage()
	if !ok {
		t.Fatal("no usage recorded")
	}
	if u.EstimatedCost < 4.99 || u.EstimatedCost > 5.01 {
		t.Fatalf("estimated_cost = %f, want ~5 (fallback bills full rate, no cache discount)", u.EstimatedCost)
	}
	if u.CacheReadTokens != 0 {
		t.Fatalf("cache_read logged = %d, want 0 (no realized cache benefit on fallback)", u.CacheReadTokens)
	}
}

// TestPerModelMarginOverride verifies R4: a per-model margin override replaces
// the platform-wide margin when set.
func TestPerModelMarginOverride(t *testing.T) {
	e, key := prepare(t, 100)
	e.Store.SetMargin(1.30)                            // platform default
	e.Store.SetModelMarginOverride("gpt-priced", 2.00) // this model overrides to 2×

	// meteredCost = 1000/1e6*1000 + 2000/1e6*2000 = 5 credits.
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	// User is charged 5 × 2.00 = 10 (override wins over the 1.30 default).
	w, _ := e.Store.GetWalletByUser(t.Context(), userIDFromKey(t, e, key))
	if diff := 100 - w.Balance; diff < 9.99 || diff > 10.01 {
		t.Fatalf("debit = %f, want ~10 (cost 5 × override 2.0)", diff)
	}

	u, ok := e.Store.LastUsage()
	if !ok {
		t.Fatal("no usage recorded")
	}
	if u.CreditsCharged < 9.99 || u.CreditsCharged > 10.01 {
		t.Fatalf("credits_charged = %f, want ~10 (per-model override)", u.CreditsCharged)
	}
	if u.EstimatedCost < 4.99 || u.EstimatedCost > 5.01 {
		t.Fatalf("estimated_cost = %f, want ~5 (provider cost unaffected by margin)", u.EstimatedCost)
	}
}

// TestPerModelMarginFallsBackToPlatform confirms that without an override the
// platform-wide margin still applies.
func TestPerModelMarginFallsBackToPlatform(t *testing.T) {
	e, key := prepare(t, 100)
	e.Store.SetMargin(1.30) // no per-model override set

	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	w, _ := e.Store.GetWalletByUser(t.Context(), userIDFromKey(t, e, key))
	if diff := 100 - w.Balance; diff < 6.49 || diff > 6.51 {
		t.Fatalf("debit = %f, want ~6.5 (cost 5 × platform margin 1.3)", diff)
	}
}
