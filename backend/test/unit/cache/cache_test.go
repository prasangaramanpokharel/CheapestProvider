package cache

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"

	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/internal/provider"
)

// newCache spins up an in-memory Redis (miniredis) and connects the real client.
func newCache(t *testing.T) (*cache.Client, *miniredis.Miniredis) {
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
	return c, mr
}

func TestCacheSetGetHit(t *testing.T) {
	c, _ := newCache(t)
	if err := c.Set(t.Context(), "k", "v", 0).Err(); err != nil {
		t.Fatalf("set: %v", err)
	}
	got, err := c.Get(t.Context(), "k").Result()
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != "v" {
		t.Fatalf("got %q, want v", got)
	}
}

func TestCacheMiss(t *testing.T) {
	c, _ := newCache(t)
	_, err := c.Get(t.Context(), "absent").Result()
	if !errors.Is(err, goredis.Nil) {
		t.Fatalf("expected cache miss (redis.Nil), got %v", err)
	}
}

func TestCacheTTLExpiration(t *testing.T) {
	c, mr := newCache(t)
	if err := c.Set(t.Context(), "k", "v", 100*time.Millisecond).Err(); err != nil {
		t.Fatalf("set: %v", err)
	}
	mr.FastForward(200 * time.Millisecond) // advance virtual time past TTL
	if _, err := c.Get(t.Context(), "k").Result(); !errors.Is(err, goredis.Nil) {
		t.Fatalf("key should have expired, got %v", err)
	}
}

func TestCacheInvalidation(t *testing.T) {
	c, _ := newCache(t)
	c.Set(t.Context(), "k", "v", 0)
	if err := c.Del(t.Context(), "k").Err(); err != nil {
		t.Fatalf("del: %v", err)
	}
	if _, err := c.Get(t.Context(), "k").Result(); !errors.Is(err, goredis.Nil) {
		t.Fatalf("key should be gone, got %v", err)
	}
}

func TestCacheConnectInvalidURL(t *testing.T) {
	if _, err := cache.New(t.Context(), "not-a-valid-url"); err == nil {
		t.Fatal("expected error for invalid redis URL")
	}
}

// TestResponseKeyIncludesTools: tool declarations must key the cache entry.
// Otherwise a tool-enabled request could be served a cached plain-text answer
// with no tool_calls, silently breaking agentic clients.
func TestResponseKeyIncludesTools(t *testing.T) {
	base := provider.ChatRequest{
		Model:    "m",
		Messages: []provider.Message{{Role: "user", Content: "weather in Tokyo?"}},
	}
	withTool := base
	withTool.Tools = []provider.Tool{{
		Type: "function", Name: "get_weather",
		Parameters: json.RawMessage(`{"type":"object"}`),
	}}
	otherTool := base
	otherTool.Tools = []provider.Tool{{Type: "function", Name: "get_time"}}
	forced := withTool
	forced.ToolChoice = "required"

	if cache.ResponseKey(base) == cache.ResponseKey(withTool) {
		t.Fatal("tools must change the cache key")
	}
	if cache.ResponseKey(withTool) == cache.ResponseKey(otherTool) {
		t.Fatal("different tool sets must not collide")
	}
	if cache.ResponseKey(withTool) == cache.ResponseKey(forced) {
		t.Fatal("tool_choice must change the cache key")
	}
	// Identical requests still collide, so caching keeps working.
	if cache.ResponseKey(withTool) != cache.ResponseKey(withTool) {
		t.Fatal("identical requests must share a key")
	}
}
