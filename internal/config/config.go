// Package config loads gateway configuration from the environment.
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration.
type Config struct {
	Port              string
	Env               string
	DatabaseURL       string // direct endpoint (migrations, workers)
	DatabaseURLPooled string // -pooler endpoint (app server)
	RedisURL          string
	CacheTTL          time.Duration // response cache TTL (0 = 5m default)
	GPTAPIKey         string
	OpenAIBaseURL     string // optional override (tests point at a mock)
	AnthropicAPIKey   string
	AnthropicBaseURL  string // optional override (tests point at a mock)
	// Open-model pool (all OpenAI-compatible). Each provider registers only when
	// its API key is set; base URLs default to the provider's public host.
	OpenProviders      []OpenProviderConfig
	JWTSecret          string
	NeonAuthURL        string // Managed Better Auth base URL; empty disables Neon sign-in
	OxaPayAPIKey       string
	OxaPayBaseURL      string // optional override (tests point at a mock)
	KhaltiSecretKey    string
	KhaltiBaseURL      string   // sandbox by default; prod is https://khalti.com/api/v2
	PublicBaseURL      string   // where the gateway is reachable (webhook callback URL)
	FrontendBaseURL    string   // where the web app is served (payment return URL)
	CORSAllowedOrigins []string // browser origins allowed to call the API
}

// OpenProviderConfig describes one OpenAI-compatible open-model provider. Slug is
// the registry/catalog key; CompletionsPath is empty for the standard
// /v1/chat/completions endpoint. Only providers with a non-empty APIKey are
// registered at startup.
type OpenProviderConfig struct {
	Slug            string
	APIKey          string
	BaseURL         string
	CompletionsPath string
}

// openProviderDefaults lists the pool and each host's default OpenAI-compatible
// endpoint. Env overrides: {SLUG}_API_KEY (required to enable) and {SLUG}_BASE_URL.
var openProviderDefaults = []struct {
	slug            string
	defaultBaseURL  string
	completionsPath string
}{
	{"deepseek", "https://api.deepseek.com", ""},
	{"kimi", "https://api.moonshot.ai", ""},
	{"qwen", "https://dashscope.aliyuncs.com/compatible-mode", ""},
	{"llama", "https://api.groq.com/openai", ""},
	{"minimax", "https://api.minimaxi.chat", ""},
	{"glm", "https://open.bigmodel.cn", "/api/paas/v4/chat/completions"},
	{"comet", "https://api.cometapi.com", ""},
}

// loadOpenProviders reads the open-model pool from the environment. A provider is
// included only when its {SLUG}_API_KEY is set.
func loadOpenProviders() []OpenProviderConfig {
	out := make([]OpenProviderConfig, 0, len(openProviderDefaults))
	for _, d := range openProviderDefaults {
		key := os.Getenv(strings.ToUpper(d.slug) + "_API_KEY")
		if key == "" {
			continue
		}
		out = append(out, OpenProviderConfig{
			Slug:            d.slug,
			APIKey:          key,
			BaseURL:         env(strings.ToUpper(d.slug)+"_BASE_URL", d.defaultBaseURL),
			CompletionsPath: d.completionsPath,
		})
	}
	return out
}

// Load reads configuration from environment variables, applying defaults.
func Load() Config {
	return Config{
		Port:               env("PORT", "8080"),
		Env:                env("ENV", "development"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		DatabaseURLPooled:  os.Getenv("DATABASE_URL_POOLED"),
		RedisURL:           os.Getenv("REDIS_URL"),
		CacheTTL:           envDuration("CACHE_TTL", 5*time.Minute),
		GPTAPIKey:          os.Getenv("GPT_API_KEY"),
		OpenAIBaseURL:      os.Getenv("OPENAI_BASE_URL"),
		AnthropicAPIKey:    os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicBaseURL:   os.Getenv("ANTHROPIC_BASE_URL"),
		OpenProviders:      loadOpenProviders(),
		JWTSecret:          env("GATEWAY_SECRET", "dev-insecure-secret-change-me"),
		NeonAuthURL:        os.Getenv("NEON_AUTH_BASE_URL"),
		OxaPayAPIKey:       os.Getenv("OXAPAY_API_KEY"),
		OxaPayBaseURL:      os.Getenv("OXAPAY_BASE_URL"),
		KhaltiSecretKey:    os.Getenv("KHALTI_SECRET_KEY"),
		KhaltiBaseURL:      env("KHALTI_BASE_URL", "https://dev.khalti.com/api/v2"),
		PublicBaseURL:      env("PUBLIC_BASE_URL", "http://localhost:8080"),
		FrontendBaseURL:    env("FRONTEND_BASE_URL", "http://localhost:3000"),
		CORSAllowedOrigins: splitCSV(env("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
	}
}

// splitCSV splits a comma-separated list, trimming spaces and dropping empties.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// AppDatabaseURL returns the pooled endpoint when available, else the direct one.
func (c Config) AppDatabaseURL() string {
	if c.DatabaseURLPooled != "" {
		return c.DatabaseURLPooled
	}
	return c.DatabaseURL
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// envDuration reads a duration setting. It accepts a Go duration string
// (e.g. "5m", "30s") or a bare integer meaning seconds; falls back to def.
func envDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	if d, err := time.ParseDuration(v); err == nil {
		return d
	}
	if n, err := strconv.Atoi(v); err == nil {
		return time.Duration(n) * time.Second
	}
	return def
}
