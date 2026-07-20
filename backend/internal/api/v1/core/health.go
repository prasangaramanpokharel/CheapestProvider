package core

import (
	"context"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/store"
)

// SyncProviderHealth probes every catalog provider and persists a health status:
// a registered adapter that pings ok is healthy, one that errors is degraded, and
// a provider with no registered adapter (missing/blank key) is unhealthy. Probes
// run concurrently with a short per-provider timeout. Returns slug -> status.
func (d *Deps) SyncProviderHealth(ctx context.Context) (map[string]string, error) {
	providers, err := d.Store.ListProviders(ctx, 200, 0)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(providers))
	var mu sync.Mutex
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(8)
	for _, p := range providers {
		p := p
		g.Go(func() error {
			prov, ok := d.Registry.Get(p.Slug)
			status := probeProvider(gctx, prov, ok)
			if serr := d.Store.UpdateProvider(gctx, p.ID, store.ProviderUpdate{HealthStatus: &status}); serr != nil {
				return serr
			}
			mu.Lock()
			result[p.Slug] = status
			mu.Unlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return result, err
	}
	return result, nil
}

func probeProvider(ctx context.Context, p provider.Provider, ok bool) string {
	if !ok {
		return "unhealthy"
	}
	pinger, canPing := p.(provider.Pinger)
	if !canPing {
		return "healthy" // registered but no probe: assume reachable
	}
	pctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := pinger.Ping(pctx); err != nil {
		return "degraded"
	}
	return "healthy"
}
