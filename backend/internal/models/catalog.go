package models

import "time"

// Provider is an AI provider catalog row (admin management).
type Provider struct {
	ID           string    `json:"id"`
	Slug         string    `json:"slug"`
	DisplayName  string    `json:"display_name"`
	Enabled      bool      `json:"enabled"`
	Priority     int       `json:"priority"`
	Region       *string   `json:"region,omitempty"`
	HealthStatus string    `json:"health_status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Model is an AI model catalog row (admin management).
type Model struct {
	ID              string    `json:"id"`
	ProviderID      string    `json:"provider_id"`
	ProviderSlug    string    `json:"provider_slug"`
	Slug            string    `json:"slug"`
	DisplayName     string    `json:"display_name"`
	SupportsStream  bool      `json:"supports_stream"`
	SupportsTools   bool      `json:"supports_tools"`
	SupportsImages  bool      `json:"supports_images"`
	SupportsReason  bool      `json:"supports_reasoning"`
	FallbackVision  *string   `json:"fallback_vision,omitempty"`
	UpstreamModelID *string   `json:"upstream_model_id,omitempty"`
	ContextWindow   *int      `json:"context_window,omitempty"`
	Enabled         bool      `json:"enabled"`
	ProviderEnabled bool      `json:"provider_enabled"`
	InputCost       *float64  `json:"input_cost,omitempty"`
	OutputCost      *float64  `json:"output_cost,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
