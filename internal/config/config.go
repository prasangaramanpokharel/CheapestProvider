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
	JWTSecret         string
	OxaPayAPIKey      string
	OxaPayBaseURL     string // optional override (tests point at a mock)
	KhaltiSecretKey   string
	KhaltiBaseURL     string // sandbox by default; prod is https://khalti.com/api/v2
	PublicBaseURL     string // where the gateway is reachable (webhook callback URL)
	FrontendBaseURL   string // where the web app is served (payment return URL)
	CORSAllowedOrigins []string // browser origins allowed to call the API
}

// Load reads configuration from environment variables, applying defaults.
func Load() Config {
	return Config{
		Port:              env("PORT", "8080"),
		Env:               env("ENV", "development"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		DatabaseURLPooled: os.Getenv("DATABASE_URL_POOLED"),
		RedisURL:          os.Getenv("REDIS_URL"),
		CacheTTL:          envDuration("CACHE_TTL", 5*time.Minute),
		GPTAPIKey:         os.Getenv("GPT_API_KEY"),
		OpenAIBaseURL:     os.Getenv("OPENAI_BASE_URL"),
		AnthropicAPIKey:   os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicBaseURL:  os.Getenv("ANTHROPIC_BASE_URL"),
		JWTSecret:         env("GATEWAY_SECRET", "dev-insecure-secret-change-me"),
		OxaPayAPIKey:      os.Getenv("OXAPAY_API_KEY"),
		OxaPayBaseURL:     os.Getenv("OXAPAY_BASE_URL"),
		KhaltiSecretKey:   os.Getenv("KHALTI_SECRET_KEY"),
		KhaltiBaseURL:     env("KHALTI_BASE_URL", "https://dev.khalti.com/api/v2"),
		PublicBaseURL:     env("PUBLIC_BASE_URL", "http://localhost:8080"),
		FrontendBaseURL:   env("FRONTEND_BASE_URL", "http://localhost:3000"),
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
