package admin

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func TestAdminRevenue(t *testing.T) {
	e := helpers.NewTestEnv(t)
	access := makeAdmin(t, e, "admin@test.local")
	userID, _ := helpers.RegisterUser(t, e, "user@test.local", "password123")

	// One live request (cost 1.0, charged 1.3) and one cache hit (cost 0, charged 0.5).
	for _, p := range []store.UsageParams{
		{UserID: userID, PromptTokens: 100, CompletionTokens: 50, EstimatedCost: 1.0, CreditsCharged: 1.3, RequestStatus: "success"},
		{UserID: userID, PromptTokens: 100, CacheReadTokens: 100, EstimatedCost: 0, CreditsCharged: 0.5, RequestStatus: "success"},
	} {
		if _, err := e.Store.InsertUsageLog(t.Context(), p); err != nil {
			t.Fatalf("seed usage: %v", err)
		}
	}

	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/revenue"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)

	var out struct {
		Revenue struct {
			Requests     int64   `json:"requests"`
			TotalCharged float64 `json:"total_charged"`
			TotalCost    float64 `json:"total_cost"`
			GrossRevenue float64 `json:"gross_revenue"`
			CacheHits    int64   `json:"cache_hits"`
			CacheSavings float64 `json:"cache_savings"`
		} `json:"revenue"`
		MarginPct       float64 `json:"margin_pct"`
		CacheHitRatePct float64 `json:"cache_hit_rate_pct"`
		CacheSavingPct  float64 `json:"cache_saving_pct"`
	}
	helpers.Decode(t, body, &out)

	if out.Revenue.Requests != 2 || out.Revenue.CacheHits != 1 {
		t.Fatalf("counts wrong: %+v", out.Revenue)
	}
	if out.Revenue.CacheSavings != 0.5 {
		t.Fatalf("cache savings = %v, want 0.5", out.Revenue.CacheSavings)
	}
	// margin = (1.8 - 1.0) / 1.8 ≈ 44.4%; hit rate = 50%; saving = 0.5/(1.0+0.5) ≈ 33.3%
	if out.MarginPct < 44 || out.MarginPct > 45 {
		t.Fatalf("margin_pct = %v", out.MarginPct)
	}
	if out.CacheHitRatePct != 50 {
		t.Fatalf("cache_hit_rate_pct = %v", out.CacheHitRatePct)
	}
	if out.CacheSavingPct < 33 || out.CacheSavingPct > 34 {
		t.Fatalf("cache_saving_pct = %v", out.CacheSavingPct)
	}
}

func TestAdminRevenueForbiddenForUsers(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, access := helpers.RegisterUser(t, e, "user@test.local", "password123")
	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/revenue"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusForbidden, status, body)
}
