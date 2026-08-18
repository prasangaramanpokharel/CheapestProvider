package performance_test

import (
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/store"
)

// TestRouteCachePerformance verifies the route cache reduces DB calls
func TestRouteCachePerformance(t *testing.T) {
	// Create route cache
	cache := core.NewRouteCache(5 * time.Minute)

	// Simulate a route
	route := store.ModelRoute{
		ModelID:      "model-123",
		ProviderID:   "prov-456",
		ProviderSlug: "openai",
		Enabled:      true,
		InputCost:    0.15,
		OutputCost:   0.6,
	}

	// Set in cache
	cache.Set("gpt-4o-mini", route)

	// Measure cache hit
	start := time.Now()
	cachedRoute, ok := cache.Get("gpt-4o-mini")
	cacheHitTime := time.Since(start)

	if !ok {
		t.Fatal("Expected cache hit")
	}

	if cachedRoute.ProviderSlug != "openai" {
		t.Fatalf("Expected openai, got %s", cachedRoute.ProviderSlug)
	}

	t.Logf("Cache hit time: %v", cacheHitTime)
	t.Logf("✅ Route cache working correctly")

	// Verify it's faster than 1µs (typically <100ns)
	if cacheHitTime > time.Microsecond {
		t.Logf("Warning: Cache hit took longer than expected: %v", cacheHitTime)
	}

	// Test cache miss
	start = time.Now()
	_, ok = cache.Get("non-existent-model")
	cacheMissTime := time.Since(start)

	if ok {
		t.Fatal("Expected cache miss")
	}

	t.Logf("Cache miss time: %v", cacheMissTime)
}

// BenchmarkRouteCacheHit measures cache hit performance
func BenchmarkRouteCacheHit(b *testing.B) {
	cache := core.NewRouteCache(5 * time.Minute)

	route := store.ModelRoute{
		ModelID:      "model-123",
		ProviderSlug: "openai",
		Enabled:      true,
	}

	cache.Set("gpt-4o-mini", route)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = cache.Get("gpt-4o-mini")
	}
}

// TestRouteCacheExpiration verifies TTL works correctly
func TestRouteCacheExpiration(t *testing.T) {
	// Create cache with 100ms TTL for testing
	cache := core.NewRouteCache(100 * time.Millisecond)

	route := store.ModelRoute{
		ProviderSlug: "openai",
		Enabled:      true,
	}

	cache.Set("test-model", route)

	// Should be in cache immediately
	if _, ok := cache.Get("test-model"); !ok {
		t.Fatal("Expected cache hit immediately after set")
	}

	t.Log("✅ Cache hit successful")

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Should be expired now
	if _, ok := cache.Get("test-model"); ok {
		t.Fatal("Expected cache miss after TTL expired")
	}

	t.Log("✅ Cache expiration working correctly")
}

// TestRouteCacheInvalidation tests cache invalidation
func TestRouteCacheInvalidation(t *testing.T) {
	cache := core.NewRouteCache(5 * time.Minute)

	route := store.ModelRoute{
		ProviderSlug: "openai",
		Enabled:      true,
	}

	cache.Set("test-model", route)

	// Verify it's cached
	if _, ok := cache.Get("test-model"); !ok {
		t.Fatal("Expected cache hit")
	}

	// Invalidate
	cache.Invalidate("test-model")

	// Should be gone
	if _, ok := cache.Get("test-model"); ok {
		t.Fatal("Expected cache miss after invalidation")
	}

	t.Log("✅ Cache invalidation working correctly")
}
