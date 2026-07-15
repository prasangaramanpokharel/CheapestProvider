package usage

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func TestUsageSummaryEndpoint(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "sum@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.AddModel("gpt-priced", "openai", 1000, 2000)
	e.Store.SetBalance(userID, 1000)

	// Two successful requests → usage should aggregate.
	for i := 0; i < 2; i++ {
		status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
			fixtures.ValidMessageRequest("gpt-priced"))
		helpers.AssertStatus(t, http.StatusOK, status, nil)
	}

	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/usage/summary"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var s struct {
		Requests     int64   `json:"requests"`
		TotalTokens  int64   `json:"total_tokens"`
		CreditsSpent float64 `json:"credits_spent"`
	}
	helpers.Decode(t, body, &s)
	if s.Requests != 2 {
		t.Fatalf("requests = %d, want 2", s.Requests)
	}
	if s.TotalTokens != 30 { // 2 × (10 in + 5 out) from the mock provider
		t.Fatalf("total_tokens = %d, want 30", s.TotalTokens)
	}
	if s.CreditsSpent <= 0 {
		t.Fatalf("credits_spent = %f, want > 0", s.CreditsSpent)
	}
}

func TestUsageSummaryRequiresAuth(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/usage/summary"), nil, nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}
