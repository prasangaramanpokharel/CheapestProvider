package admin

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// TestAdminCreateModel: an admin can create a catalog model with pricing, and
// the created slug becomes routable through the store.
func TestAdminCreateModel(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "catalog-admin@test.local")

	body := map[string]any{
		"provider_slug":     "deepseek",
		"slug":              "deepseek-v4-flash",
		"display_name":      "DeepSeek V4 Flash",
		"upstream_model_id": "deepseek-chat",
		"input_cost":        0.12,
		"output_cost":       0.24,
		"enabled":           true,
	}
	status, resp := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/models"), helpers.Bearer(adminAccess), body)
	helpers.AssertStatus(t, http.StatusCreated, status, resp)

	var created struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(resp, &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.ID == "" || created.Status != "created" {
		t.Fatalf("unexpected create response: %s", resp)
	}

	route, err := e.Store.GetModelBySlug(t.Context(), "deepseek-v4-flash")
	if err != nil {
		t.Fatalf("created model not routable: %v", err)
	}
	if route.UpstreamModelID != "deepseek-chat" || route.ProviderSlug != "deepseek" {
		t.Fatalf("route mismatch: %+v", route)
	}
}

// TestAdminCreateModelDuplicate: a repeated slug returns 409 Conflict.
func TestAdminCreateModelDuplicate(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "catalog-dup@test.local")

	body := map[string]any{
		"provider_slug": "deepseek", "slug": "dupe-model",
		"display_name": "Dupe", "input_cost": 1, "output_cost": 2,
	}
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/models"), helpers.Bearer(adminAccess), body)
	helpers.AssertStatus(t, http.StatusCreated, status, nil)

	status, resp := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/models"), helpers.Bearer(adminAccess), body)
	helpers.AssertStatus(t, http.StatusConflict, status, resp)
}

// TestAdminCreateModelValidation: missing required fields return 400.
func TestAdminCreateModelValidation(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "catalog-invalid@test.local")

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/models"), helpers.Bearer(adminAccess),
		map[string]any{"slug": "no-provider"})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
}

// TestAdminModelCapabilities: capability flags, context window and cache pricing
// are settable on create and changeable afterwards. A PATCH that omits a field
// must leave it alone, so existing clients sending only {"enabled":...} are safe.
func TestAdminModelCapabilities(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "caps-admin@test.local")

	create := map[string]any{
		"provider_slug":      "deepseek",
		"slug":               "caps-model",
		"display_name":       "Caps Model",
		"input_cost":         0.5,
		"output_cost":        1.5,
		"cache_read_cost":    0.05,
		"context_window":     131072,
		"enabled":            true,
		"supports_tools":     true,
		"supports_stream":    true,
		"supports_images":    true,
		"supports_reasoning": true,
	}
	status, resp := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/models"), helpers.Bearer(adminAccess), create)
	helpers.AssertStatus(t, http.StatusCreated, status, resp)
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	got := modelBySlug(t, e, adminAccess, "caps-model")
	if !got.SupportsTools || !got.SupportsStream || !got.SupportsImages || !got.SupportsReason {
		t.Fatalf("capabilities not persisted: %+v", got)
	}
	if got.ContextWindow == nil || *got.ContextWindow != 131072 {
		t.Fatalf("context window not persisted: %+v", got.ContextWindow)
	}

	// Partial update: only images changes; the rest must survive.
	status, resp = helpers.Do(t, http.MethodPatch, e.URL("/api/v1/admin/models/"+created.ID),
		helpers.Bearer(adminAccess), map[string]any{"supports_images": false})
	helpers.AssertStatus(t, http.StatusOK, status, resp)

	got = modelBySlug(t, e, adminAccess, "caps-model")
	if got.SupportsImages {
		t.Fatal("supports_images should be false after the update")
	}
	if !got.SupportsTools || !got.SupportsReason {
		t.Fatalf("omitted fields were clobbered: %+v", got)
	}
	if got.ContextWindow == nil || *got.ContextWindow != 131072 {
		t.Fatalf("omitted context window was clobbered: %+v", got.ContextWindow)
	}
}

// modelBySlug reads one model back through the admin list endpoint.
func modelBySlug(t *testing.T, e *helpers.TestEnv, access, slug string) models.Model {
	t.Helper()
	status, resp := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/models"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, resp)
	var out struct {
		Data []models.Model `json:"data"`
	}
	if err := json.Unmarshal(resp, &out); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	for _, m := range out.Data {
		if m.Slug == slug {
			return m
		}
	}
	t.Fatalf("model %q not in list", slug)
	return models.Model{}
}
