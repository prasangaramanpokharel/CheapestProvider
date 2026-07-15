package dashboard

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func TestDashboard(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "dash@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.AddModel("gpt-priced", "openai", 1000, 2000)
	e.Store.SetBalance(userID, 100)

	// Make a request so usage/top-models/recent populate.
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/dashboard"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)

	var d struct {
		Wallet        struct{ Balance float64 } `json:"wallet"`
		Usage         struct{ Requests int64 }  `json:"usage"`
		ActiveAPIKeys int64                      `json:"active_api_keys"`
		TopModels     []any                      `json:"top_models"`
		Recent        []any                      `json:"recent_requests"`
	}
	helpers.Decode(t, body, &d)
	if d.Usage.Requests != 1 {
		t.Fatalf("usage.requests = %d, want 1", d.Usage.Requests)
	}
	if d.ActiveAPIKeys != 1 {
		t.Fatalf("active_api_keys = %d, want 1", d.ActiveAPIKeys)
	}
	if len(d.TopModels) == 0 || len(d.Recent) == 0 {
		t.Fatalf("expected top_models and recent_requests populated: %s", body)
	}
}

func TestDashboardRequiresAuth(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/dashboard"), nil, nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}
