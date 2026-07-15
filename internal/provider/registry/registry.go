// Package registry holds registered providers and resolves them by slug.
// Adding a provider is: implement provider.Provider and Register it here.
package registry

import (
	"sync"

	"github.com/prasanga/ai-gateway/internal/provider"
)

// Registry is a concurrency-safe provider lookup table.
type Registry struct {
	mu        sync.RWMutex
	providers map[string]provider.Provider
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{providers: make(map[string]provider.Provider)}
}

// Register adds (or replaces) a provider under its Name().
func (r *Registry) Register(p provider.Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[p.Name()] = p
}

// Get returns the provider for slug and whether it was found.
func (r *Registry) Get(slug string) (provider.Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.providers[slug]
	return p, ok
}

// List returns the registered provider slugs.
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.providers))
	for name := range r.providers {
		out = append(out, name)
	}
	return out
}
