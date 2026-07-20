package messages

import (
	"net/http"
	"testing"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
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
