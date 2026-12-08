// In-memory route cache with TTL
package core

import (
	"context"
	"sync"
	"time"

	"github.com/prasanga/ai-gateway/internal/store"
)

// RouteCache caches model routing information to avoid DB lookups.
type RouteCache struct {
	mu         sync.RWMutex
	entries    map[string]*routeCacheEntry
	planModels map[string]*planModelsCacheEntry
	ttl        time.Duration
}

type routeCacheEntry struct {
	route    store.ModelRoute
	cachedAt time.Time
}

type planModelsCacheEntry struct {
	slugs    []string
	cachedAt time.Time
}

// NewRouteCache creates a new route cache with the given TTL.
func NewRouteCache(ttl time.Duration) *RouteCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute // Default 5 minutes
	}
	return &RouteCache{
		entries:    make(map[string]*routeCacheEntry),
		planModels: make(map[string]*planModelsCacheEntry),
		ttl:        ttl,
	}
}

// Get returns a cached route if present and not expired.
func (rc *RouteCache) Get(modelSlug string) (store.ModelRoute, bool) {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	entry, ok := rc.entries[modelSlug]
	if !ok {
		return store.ModelRoute{}, false
	}

	// Check if expired
	if time.Since(entry.cachedAt) > rc.ttl {
		return store.ModelRoute{}, false
	}

	return entry.route, true
}

// Set stores a route in the cache.
func (rc *RouteCache) Set(modelSlug string, route store.ModelRoute) {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	rc.entries[modelSlug] = &routeCacheEntry{
		route:    route,
		cachedAt: time.Now(),
	}
}

// Invalidate removes a specific model from the cache.
func (rc *RouteCache) Invalidate(modelSlug string) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	delete(rc.entries, modelSlug)
}

// InvalidateAll clears the entire cache.
func (rc *RouteCache) InvalidateAll() {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.entries = make(map[string]*routeCacheEntry)
	rc.planModels = make(map[string]*planModelsCacheEntry)
}

// Cleanup removes expired entries (should be called periodically).
func (rc *RouteCache) Cleanup() {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	now := time.Now()
	for slug, entry := range rc.entries {
		if now.Sub(entry.cachedAt) > rc.ttl {
			delete(rc.entries, slug)
		}
	}
	for id, entry := range rc.planModels {
		if now.Sub(entry.cachedAt) > rc.ttl {
			delete(rc.planModels, id)
		}
	}
}

// GetModelBySlugCached wraps store.GetModelBySlug with caching.
func (d *Deps) GetModelBySlugCached(ctx context.Context, slug string) (store.ModelRoute, error) {
	// Check cache first
	if d.RouteCache != nil {
		if route, ok := d.RouteCache.Get(slug); ok {
			return route, nil
		}
	}

	// Cache miss - fetch from DB
	route, err := d.Store.GetModelBySlug(ctx, slug)
	if err != nil {
		return store.ModelRoute{}, err
	}

	// Store in cache
	if d.RouteCache != nil {
		d.RouteCache.Set(slug, route)
	}

	return route, nil
}

// GetPlanModels returns cached plan model slugs if present and not expired.
func (rc *RouteCache) GetPlanModels(planID string) ([]string, bool) {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	entry, ok := rc.planModels[planID]
	if !ok || time.Since(entry.cachedAt) > rc.ttl {
		return nil, false
	}
	return entry.slugs, true
}

// SetPlanModels stores plan model slugs in cache.
func (rc *RouteCache) SetPlanModels(planID string, slugs []string) {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	rc.planModels[planID] = &planModelsCacheEntry{
		slugs:    slugs,
		cachedAt: time.Now(),
	}
}

// PlanModelSlugsCached returns allowed model slugs for plan, reading from cache when available.
func (d *Deps) PlanModelSlugsCached(ctx context.Context, planID string) ([]string, error) {
	if d.RouteCache != nil {
		if slugs, ok := d.RouteCache.GetPlanModels(planID); ok {
			return slugs, nil
		}
	}
	slugs, err := d.Store.PlanModelSlugs(ctx, planID)
	if err != nil {
		return nil, err
	}
	if d.RouteCache != nil {
		d.RouteCache.SetPlanModels(planID, slugs)
	}
	return slugs, nil
}
