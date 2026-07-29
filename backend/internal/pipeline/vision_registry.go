package pipeline

import "github.com/prasanga/ai-gateway/pkg/vision"

// VisionRegistry holds the set of named vision engine clients used by the
// vision fallback pipeline. Built once at startup from config.
type VisionRegistry struct {
	clients map[string]*vision.Client
}

// NewVisionRegistry creates a registry with the given name-to-client map.
func NewVisionRegistry(clients map[string]*vision.Client) *VisionRegistry {
	return &VisionRegistry{clients: clients}
}

// Get returns the vision client for name and whether it was found.
func (r *VisionRegistry) Get(name string) (*vision.Client, bool) {
	c, ok := r.clients[name]
	return c, ok
}
