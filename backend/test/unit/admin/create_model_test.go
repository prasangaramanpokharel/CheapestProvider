package admin

import (
	"encoding/json"
	"net/http"
	"testing"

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
