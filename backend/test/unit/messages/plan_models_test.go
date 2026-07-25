package messages

import (
	"net/http"
	"testing"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// TestPlanModelAllowlist: once a plan restricts its models, a request for an
// excluded model is transparently downgraded to an allowed one (not rejected),
// an included model succeeds, and an empty allowlist leaves the plan unrestricted.
func TestPlanModelAllowlist(t *testing.T) {
	var anthropic *helpers.MockProvider
	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		anthropic = mockNamed("anthropic")
		s.Registry.Register(anthropic)
	})
	userID, access := helpers.RegisterUser(t, e, "plan-models@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)
	enrollPaid(t, e, userID)

	e.Store.AddModel("claude-haiku", "anthropic", 0.20, 0.40)
	e.Store.AddModel("claude-opus", "anthropic", 1.00, 5.00)

	plan, _ := e.Store.GetActiveEnrollment(t.Context(), userID)
	included, _ := e.Store.GetModelBySlug(t.Context(), "claude-haiku")

	// Unrestricted: excluded model still works before any allowlist is set.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("claude-opus"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	if err := e.Store.SetPlanModels(t.Context(), plan.PlanID, []string{included.ModelID}); err != nil {
		t.Fatalf("set plan models: %v", err)
	}

	// Restricted: an excluded model is downgraded to the plan's allowed model and
	// still succeeds — the caller gets an answer instead of a 403.
	status, body = helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("claude-opus"))
	helpers.AssertStatus(t, http.StatusOK, status, body)
	if u, ok := e.Store.LastUsage(); !ok || u.ModelID == nil || *u.ModelID != included.ModelID {
		t.Fatalf("downgrade served model = %v, want claude-haiku id %q", u.ModelID, included.ModelID)
	}

	// Restricted: the included model still succeeds directly.
	status, body = helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("claude-haiku"))
	helpers.AssertStatus(t, http.StatusOK, status, body)
}

// TestPlanAllowlistOverridesOpenGate: a closed-provider model (is_open=false, so
// outside the free auto pool) granted to a free plan must be routable. The
// explicit assignment is authoritative — the free-tier open-pool gate must not
// downgrade it away or report "no model in your plan".
func TestPlanAllowlistOverridesOpenGate(t *testing.T) {
	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		s.Registry.Register(mockNamed("anthropic"))
	})
	userID, access := helpers.RegisterUser(t, e, "plan-closed@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)

	// Closed model (AddModel leaves is_open unset) plus an open pool member, so the
	// open-pool downgrade has somewhere else to go if the gate wrongly applies.
	e.Store.AddModel("claude-closed", "anthropic", 0.50, 1.00)
	e.Store.AddOpenModel("open-cheap", "anthropic", 0.10, 0.20)

	// Free tier: a price-0 plan the user is enrolled in, so the open-pool gate
	// applies (includePremium=false) — the condition that used to hide the model.
	free, err := e.Store.CreatePlan(t.Context(), store.PlanParams{
		Name: "free-closed-test", Price: 0, DurationDays: 30, Status: "active",
	})
	if err != nil {
		t.Fatalf("create free plan: %v", err)
	}
	if _, err := e.Store.EnrollUser(t.Context(), userID, free.ID); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	closed, _ := e.Store.GetModelBySlug(t.Context(), "claude-closed")
	if err := e.Store.SetPlanModels(t.Context(), free.ID, []string{closed.ModelID}); err != nil {
		t.Fatalf("set plan models: %v", err)
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("claude-closed"))
	helpers.AssertStatus(t, http.StatusOK, status, body)
	if u, ok := e.Store.LastUsage(); !ok || u.ModelID == nil || *u.ModelID != closed.ModelID {
		t.Fatalf("served model = %v, want the granted closed model %q", u.ModelID, closed.ModelID)
	}
}
