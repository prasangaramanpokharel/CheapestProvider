// Package config loads gateway configuration from the environment.
package config

import (
	"os"
	"strings"
	"time"

	env "github.com/prasanga/ai-gateway/pkg/config"
)

// Config holds runtime configuration.
type Config struct {
	Host              string // interface to bind (empty = all interfaces)
	Port              string
	Env               string
	DatabaseURL       string // direct endpoint (migrations, workers)
	DatabaseURLPooled string // -pooler endpoint (app server)
	RedisURL          string
	CacheTTL          time.Duration // response cache TTL (0 = 5m default)
	// StreamingTimeout bounds how long a single streaming request may take
	// request-context deadline around the upstream stream; 0 disables the timeout.
	StreamingTimeout time.Duration
	GPTAPIKey        string
	OpenAIBaseURL    string // optional override (tests point at a mock)
	AnthropicAPIKey  string
	AnthropicBaseURL string // optional override (tests point at a mock)
	// Open-model pool (all OpenAI-compatible). Each provider registers only when
	// its API key is set; base URLs default to the provider's public host.
	OpenProviders []OpenProviderConfig
	// FallbackProvider is the OpenAI-compatible aggregator slug tried when a
	// model's native provider fails. Same model, different upstream. Empty disables.
	FallbackProvider   string
	JWTSecret          string
	NeonAuthURL        string // Managed Better Auth base URL; empty disables Neon sign-in
	OxaPayAPIKey       string
	OxaPayBaseURL      string // optional override (tests point at a mock)
	KhaltiSecretKey    string
	KhaltiBaseURL      string   // sandbox by default; prod is https://khalti.com/api/v2
	PublicBaseURL      string   // where the gateway is reachable (webhook callback URL)
	FrontendBaseURL    string   // where the web app is served (payment return URL)
	CORSAllowedOrigins []string // browser origins allowed to call the API
	ResendAPIKey       string   // transactional email; empty disables outbound mail
	ResendFromEmail    string   // verified "From" address, e.g. "App <noreply@domain>"
	QStashURL          string   // QStash host; empty disables the email queue (inline send used)
	QStashToken        string   // QStash publish auth token
	QStashCurrentKey   string   // QStash callback signing key (current)
	QStashNextKey      string   // QStash callback signing key (rotation)
	RateLimitRPS       float64  // per-API-key sustained rate; <=0 (default) disables rate limiting
	RateLimitBurst     int      // per-API-key burst allowance
	VisionEngineURL    string   // OpenAI-compatible vision API base URL (e.g. MuleRouter)
	VisionEngineKey    string   // API key for the vision engine
	QueueWorkers       int      // background worker pool count; default 8
	QueueBuffer        int      // background worker channel buffer; default 4096
	DBMaxConns         int32    // database connection pool max connections; default 20
	DBMinConns         int32    // database connection pool min warm connections; default 2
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
// keyEnv overrides the API-key var name when it differs from the slug (llama is
// hosted by Groq, so it reads GROQ_API_KEY).
var openProviderDefaults = []struct {
	slug            string
	defaultBaseURL  string
	completionsPath string
	keyEnv          string
}{
	{"opencodezen", "https://opencode.ai/zen", "", "OPENCODE_ZEN_API_KEY"},
	{"deepseek", "https://api.deepseek.com", "", ""},
	{"kimi", "https://api.moonshot.ai", "", ""},
	{"qwen", "https://dashscope.aliyuncs.com/compatible-mode", "", ""},
	{"llama", "https://api.groq.com/openai", "", "GROQ_API_KEY"},
	{"minimax", "https://api.minimaxi.chat", "", ""},
	{"glm", "https://open.bigmodel.cn", "/api/paas/v4/chat/completions", ""},
	{"comet", "https://api.cometapi.com", "", ""},
	{"openrouter", "https://openrouter.ai/api", "", ""},
}

// loadOpenProviders reads the open-model pool from the environment. A provider is
// included only when its API key is set.
func loadOpenProviders() []OpenProviderConfig {
	out := make([]OpenProviderConfig, 0, len(openProviderDefaults))
	for _, d := range openProviderDefaults {
		keyEnv := d.keyEnv
		if keyEnv == "" {
			keyEnv = strings.ToUpper(d.slug) + "_API_KEY"
		}
		key := os.Getenv(keyEnv)
		if key == "" {
			continue
		}
		out = append(out, OpenProviderConfig{
			Slug:            d.slug,
			APIKey:          key,
			BaseURL:         env.String(strings.ToUpper(d.slug)+"_BASE_URL", d.defaultBaseURL),
			CompletionsPath: d.completionsPath,
		})
	}
	return out
}

// Load reads configuration from environment variables, applying defaults.
func Load() Config {
	return Config{
		Host:               env.String("HOST", "0.0.0.0"),
		Port:               env.String("PORT", "8080"),
		Env:                env.String("ENV", "development"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		DatabaseURLPooled:  os.Getenv("DATABASE_URL_POOLED"),
		RedisURL:           os.Getenv("REDIS_URL"),
		CacheTTL:           env.Duration("CACHE_TTL", 1*time.Hour),
		StreamingTimeout:   env.Duration("STREAMING_TIMEOUT_SECONDS", 0),
		GPTAPIKey:          os.Getenv("GPT_API_KEY"),
		OpenAIBaseURL:      os.Getenv("OPENAI_BASE_URL"),
		AnthropicAPIKey:    os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicBaseURL:   os.Getenv("ANTHROPIC_BASE_URL"),
		OpenProviders:      loadOpenProviders(),
		FallbackProvider:   env.String("FALLBACK_PROVIDER", "comet"),
		JWTSecret:          env.String("GATEWAY_SECRET", "dev-insecure-secret-change-me"),
		NeonAuthURL:        os.Getenv("NEON_AUTH_BASE_URL"),
		OxaPayAPIKey:       os.Getenv("OXAPAY_API_KEY"),
		OxaPayBaseURL:      os.Getenv("OXAPAY_BASE_URL"),
		KhaltiSecretKey:    os.Getenv("KHALTI_SECRET_KEY"),
		KhaltiBaseURL:      env.String("KHALTI_BASE_URL", "https://dev.khalti.com/api/v2"),
		PublicBaseURL:      env.String("PUBLIC_BASE_URL", "http://localhost:8080"),
		FrontendBaseURL:    env.String("FRONTEND_BASE_URL", "http://localhost:3000"),
		CORSAllowedOrigins: env.SplitCSV(env.String("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		ResendAPIKey:       os.Getenv("RESEND_API_KEY"),
		ResendFromEmail:    env.String("RESEND_FROM_EMAIL", "CheapestModel <onboarding@resend.dev>"),
		QStashURL:          os.Getenv("QSTASH_URL"),
		QStashToken:        os.Getenv("QSTASH_TOKEN"),
		QStashCurrentKey:   os.Getenv("QSTASH_CURRENT_SIGNING_KEY"),
		QStashNextKey:      os.Getenv("QSTASH_NEXT_SIGNING_KEY"),
		RateLimitRPS:       env.Float("RATE_LIMIT_RPS", 0),
		RateLimitBurst:     env.Int("RATE_LIMIT_BURST", 40),
		VisionEngineURL:    env.String("VISION_ENGINE_URL", "https://api.mulerouter.ai/vendors/openai/v1"),
		VisionEngineKey:    os.Getenv("VISION_ENGINE_KEY"),
		QueueWorkers:       env.Int("QUEUE_WORKERS", 8),
		QueueBuffer:        env.Int("QUEUE_BUFFER", 4096),
		DBMaxConns:         int32(env.Int("DATABASE_MAX_CONNS", 20)),
		DBMinConns:         int32(env.Int("DATABASE_MIN_CONNS", 2)),
	}
}

// AppDatabaseURL returns the pooled endpoint when available, else the direct one.
func (c Config) AppDatabaseURL() string {
	if c.DatabaseURLPooled != "" {
		return c.DatabaseURLPooled
	}
	return c.DatabaseURL
}
