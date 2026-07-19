package admin

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/config"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// Provider settings expose configured upstream keys masked, never in full, and
// only to admins.
func TestAdminProviderSettingsMasksKeys(t *testing.T) {
	const secret = "sk-supersecretvalue1234"
	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		s.Config = config.Config{GPTAPIKey: secret, OpenAIBaseURL: "https://api.openai.com"}
	})
	adminAccess := makeAdmin(t, e, "admin@test.local")

	// Non-admin is forbidden.
	_, plain := helpers.RegisterUser(t, e, "plain@test.local", "password123")
	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/provider-settings"), helpers.Bearer(plain), nil)
	helpers.AssertStatus(t, http.StatusForbidden, status, body)

	// Admin sees the masked settings.
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/provider-settings"), helpers.Bearer(adminAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)

	// The full secret must never appear in the response.
	if strings.Contains(string(body), secret) {
		t.Fatalf("full secret leaked in response: %s", body)
	}

	var res struct {
		Readonly bool `json:"readonly"`
		Data     []struct {
			Slug       string `json:"slug"`
			Configured bool   `json:"configured"`
			KeyPreview string `json:"key_preview"`
			EnvVar     string `json:"env_var"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !res.Readonly {
		t.Fatal("expected readonly=true")
	}

	var openai *struct {
		Slug       string `json:"slug"`
		Configured bool   `json:"configured"`
		KeyPreview string `json:"key_preview"`
		EnvVar     string `json:"env_var"`
	}
	for i := range res.Data {
		if res.Data[i].Slug == "openai" {
			openai = &res.Data[i]
		}
	}
	if openai == nil {
		t.Fatalf("openai not in settings: %s", body)
	}
	if !openai.Configured || openai.EnvVar != "GPT_API_KEY" {
		t.Fatalf("openai setting = %+v, want configured with GPT_API_KEY", *openai)
	}
	// Preview reveals only the prefix + last 4, with an ellipsis in between.
	if !strings.HasPrefix(openai.KeyPreview, "sk-su") || !strings.HasSuffix(openai.KeyPreview, "1234") || !strings.Contains(openai.KeyPreview, "…") {
		t.Fatalf("key_preview = %q, want masked sk-su…1234", openai.KeyPreview)
	}
}
