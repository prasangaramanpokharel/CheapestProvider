// Package providersettings exposes a read-only, masked view of the provider API
// keys configured via environment variables. Admins can confirm which upstream
// providers are wired up without ever seeing a full secret — only a masked
// preview (e.g. "sk-…a1b2") plus whether the key is set.
package providersettings

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// providerSetting is one upstream provider's configuration, secret-masked.
type providerSetting struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`        // "llm" | "payment" | "email"
	EnvVar     string `json:"env_var"`     // the environment variable that holds the key
	Configured bool   `json:"configured"`  // whether a key is present
	KeyPreview string `json:"key_preview"` // masked key, empty when unset
	BaseURL    string `json:"base_url,omitempty"`
	Registered bool   `json:"registered"` // present in the live provider registry
}

// mask returns a masked preview of a secret: the leading prefix (up to 5 chars)
// and the last 4, joined by an ellipsis. Never returns more than a few real
// characters, so the full secret is never exposed.
func mask(secret string) string {
	if secret == "" {
		return ""
	}
	n := len(secret)
	if n <= 8 {
		return "…"
	}
	prefix := secret[:5]
	if n < 10 {
		prefix = secret[:2]
	}
	return prefix + "…" + secret[n-4:]
}

// List returns every known provider slot with a masked key preview. Read-only:
// keys are set through the environment (Render/Docker/K8s), never here.
func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	cfg := h.Config
	registered := map[string]bool{}
	for _, slug := range h.Registry.List() {
		registered[slug] = true
	}

	out := []providerSetting{
		{
			Slug: "openai", Name: "OpenAI", Kind: "llm", EnvVar: "GPT_API_KEY",
			Configured: cfg.GPTAPIKey != "", KeyPreview: mask(cfg.GPTAPIKey),
			BaseURL: cfg.OpenAIBaseURL, Registered: registered["openai"],
		},
		{
			Slug: "anthropic", Name: "Anthropic", Kind: "llm", EnvVar: "ANTHROPIC_API_KEY",
			Configured: cfg.AnthropicAPIKey != "", KeyPreview: mask(cfg.AnthropicAPIKey),
			BaseURL: cfg.AnthropicBaseURL, Registered: registered["anthropic"],
		},
	}

	// Open-model pool (DeepSeek, Kimi, Qwen, Llama, MiniMax, GLM, Comet). Env var
	// per provider is {SLUG}_API_KEY.
	for _, op := range cfg.OpenProviders {
		out = append(out, providerSetting{
			Slug: op.Slug, Name: op.Slug, Kind: "llm",
			EnvVar: upper(op.Slug) + "_API_KEY", Configured: op.APIKey != "",
			KeyPreview: mask(op.APIKey), BaseURL: op.BaseURL, Registered: registered[op.Slug],
		})
	}

	// Payment + email providers.
	out = append(out,
		providerSetting{
			Slug: "oxapay", Name: "OxaPay", Kind: "payment", EnvVar: "OXAPAY_API_KEY",
			Configured: cfg.OxaPayAPIKey != "", KeyPreview: mask(cfg.OxaPayAPIKey), BaseURL: cfg.OxaPayBaseURL,
		},
		providerSetting{
			Slug: "khalti", Name: "Khalti", Kind: "payment", EnvVar: "KHALTI_SECRET_KEY",
			Configured: cfg.KhaltiSecretKey != "", KeyPreview: mask(cfg.KhaltiSecretKey), BaseURL: cfg.KhaltiBaseURL,
		},
		providerSetting{
			Slug: "resend", Name: "Resend", Kind: "email", EnvVar: "RESEND_API_KEY",
			Configured: cfg.ResendAPIKey != "", KeyPreview: mask(cfg.ResendAPIKey),
		},
	)

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"data":     out,
		"readonly": true,
		"note":     "Keys are configured via environment variables (Render / Docker / Kubernetes) and shown masked.",
	})
}

// upper uppercases an ASCII slug for building the {SLUG}_API_KEY env var name.
func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}
