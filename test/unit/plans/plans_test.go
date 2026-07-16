package plans

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func makeAdmin(t *testing.T, e *helpers.TestEnv, email string) string {
	t.Helper()
	userID, access := helpers.RegisterUser(t, e, email, "password123")
	if err := e.Store.AssignRole(t.Context(), userID, "admin"); err != nil {
		t.Fatalf("assign admin: %v", err)
	}
	return access
}

func TestAdminCreateAndUserEnroll(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "admin@test.local")

	// Admin creates a plan.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/plans"), helpers.Bearer(adminAccess),
		map[string]any{"name": "pro", "price": 8, "duration_days": 30, "limit_5h_usd": 8, "limit_7d_usd": 50})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var plan models.Plan
	helpers.Decode(t, body, &plan)
	if plan.ID == "" || plan.Name != "pro" {
		t.Fatalf("unexpected plan: %+v", plan)
	}

	// A regular user sees it in the catalog.
	_, access := helpers.RegisterUser(t, e, "user@test.local", "password123")
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/plans"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)

	// User enrolls.
	status, body = helpers.Do(t, http.MethodPost, e.URL("/api/v1/plans/enroll"), helpers.Bearer(access),
		map[string]any{"plan_id": plan.ID})
	helpers.AssertStatus(t, http.StatusCreated, status, body)

	// Current returns the active enrollment with the plan joined.
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/plans/current"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var enr models.PlanEnrollment
	helpers.Decode(t, body, &enr)
	if enr.Plan == nil || enr.Plan.Name != "pro" {
		t.Fatalf("current enrollment missing plan: %+v", enr)
	}
}

func TestNonAdminCannotCreatePlan(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, access := helpers.RegisterUser(t, e, "user@test.local", "password123")
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/plans"), helpers.Bearer(access),
		map[string]any{"name": "x", "price": 1, "duration_days": 30, "limit_5h_usd": 1, "limit_7d_usd": 1})
	helpers.AssertStatus(t, http.StatusForbidden, status, body)
}

func TestUsageLimitsReflectPlan(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "user@test.local", "password123")
	plan := e.Store.SeedPlan(models.Plan{Name: "pro", Price: 8, DurationDays: 30, Limit5hUSD: 8, Limit7dUSD: 50})
	if _, err := e.Store.EnrollUser(t.Context(), userID, plan.ID); err != nil {
		t.Fatalf("enroll: %v", err)
	}

	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/usage/limits"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var lim models.UsageLimits
	helpers.Decode(t, body, &lim)
	if lim.Plan != "pro" || len(lim.Windows) != 2 {
		t.Fatalf("unexpected limits: %+v", lim)
	}
	if lim.Windows[0].LimitUSD != 8 || lim.Windows[1].LimitUSD != 50 {
		t.Fatalf("window caps wrong: %+v", lim.Windows)
	}
}

func TestChatBlockedWhenOverLimit(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "user@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.AddModel("gpt-priced", "openai", 1000, 2000)
	e.Store.SetBalance(userID, 1000)

	// Tiny 5-hour cap so a single request pushes the user over.
	plan := e.Store.SeedPlan(models.Plan{Name: "tiny", Price: 0, DurationDays: 30, Limit5hUSD: 0.0001, Limit7dUSD: 100})
	if _, err := e.Store.EnrollUser(t.Context(), userID, plan.ID); err != nil {
		t.Fatalf("enroll: %v", err)
	}

	// First request succeeds and records spend.
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	// Second request is rejected: cumulative spend now meets/exceeds the cap.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusTooManyRequests, status, body)
	helpers.AssertErrorCode(t, body, "rate_limit_exceeded")
}
