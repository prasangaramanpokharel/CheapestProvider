package pipeline

import (
	"time"

	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/pkg/vision"
)

// VisionRegistry holds the set of named vision engine clients used by the
// vision fallback pipeline, plus an optional result cache keyed by image
// content. Built once at startup from config.
type VisionRegistry struct {
	clients  map[string]*vision.Client
	rdb      *cache.ResponseCache // nil disables the vision-analysis cache
	cacheTTL time.Duration
}

// NewVisionRegistry creates a registry with the given name-to-client map.
func NewVisionRegistry(clients map[string]*vision.Client) *VisionRegistry {
	return &VisionRegistry{clients: clients}
}

// SetCache attaches a content-hash keyed result cache. When present, repeated
// analysis of the same image bytes is served from cache instead of a second
// (or third, fourth...) upstream vision round-trip. ttl <= 0 falls back to
// 1h. Call before the registry is shared across goroutines.
func (r *VisionRegistry) SetCache(rdb *cache.ResponseCache, ttl time.Duration) *VisionRegistry {
	r.rdb = rdb
	if ttl <= 0 {
		ttl = time.Hour
	}
	r.cacheTTL = ttl
	return r
}

// Cache returns the optional result cache, or nil when disabled.
func (r *VisionRegistry) Cache() *cache.ResponseCache { return r.rdb }

// CacheTTL returns the result-cache TTL.
func (r *VisionRegistry) CacheTTL() time.Duration { return r.cacheTTL }

// Get returns the vision client for name and whether it was found.
func (r *VisionRegistry) Get(name string) (*vision.Client, bool) {
	c, ok := r.clients[name]
	return c, ok
}

// Default returns the default vision client (prefers "qwen-vl-flash" for speed & low cost).
func (r *VisionRegistry) Default() (*vision.Client, string, bool) {
	if r == nil || len(r.clients) == 0 {
		return nil, "", false
	}
	if c, ok := r.clients["qwen-vl-flash"]; ok {
		return c, "qwen-vl-flash", true
	}
	for name, c := range r.clients {
		return c, name, true
	}
	return nil, "", false
}
