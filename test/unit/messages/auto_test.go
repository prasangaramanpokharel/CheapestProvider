package messages

import (
	"net/http"
	"testing"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// mockNamed builds a MockProvider identified by slug that echoes some usage, so
// tests can register a distinct upstream per provider and assert which one auto
// routing selected.
func mockNamed(slug string) *helpers.MockProvider {
	return &helpers.MockProvider{
		NameStr: slug,
		Resp: provider.ChatResponse{
			ID: "r", Model: slug, Content: "ok", FinishReason: "stop",
			Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
		},
	}
}

// enrollPaid creates a priced plan and enrolls the user, making them a paid
// caller so auto routing may include premium providers.
func enrollPaid(t *testing.T, e *helpers.TestEnv, userID string) {
	t.Helper()
	plan, err := e.Store.CreatePlan(t.Context(), store.PlanParams{
		Name: "pro-auto", Price: 8, DurationDays: 30, Status: "active",
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if _, err := e.Store.EnrollUser(t.Context(), userID, plan.ID); err != nil {
		t.Fatalf("enroll: %v", err)
	}
}

// TestAutoFreeRoutesToOpenPool: a free user's model="auto" resolves to the
// cheapest open model, bills at the platform margin, and logs that model.
func TestAutoFreeRoutesToOpenPool(t *testing.T) {
	var deepseek *helpers.MockProvider
	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		deepseek = mockNamed("deepseek")
		s.Registry.Register(deepseek)
	})
	userID, access := helpers.RegisterUser(t, e, "auto-free@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)

	// Cheapest open model wins; a pricier open model and a premium model exist too.
	e.Store.AddOpenModel("deepseek-chat", "deepseek", 0.27, 1.10) // blended 1.37 (cheapest)
	e.Store.AddOpenModel("qwen-max", "qwen", 1.60, 6.40)          // blended 8.00
	e.Store.AddModel("gpt-4o", "openai", 2.50, 10.00)             // premium, blended 12.5

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("auto"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	if deepseek.Calls() != 1 {
		t.Fatalf("deepseek calls = %d, want 1 (auto should pick cheapest open)", deepseek.Calls())
	}
	if e.Provider.Calls() != 0 {
		t.Fatalf("premium openai called %d times; free auto must stay in open pool", e.Provider.Calls())
	}

	// Usage is logged against the chosen open model, and the wallet was debited.
	route, _ := e.Store.GetModelBySlug(t.Context(), "deepseek-chat")
	u, ok := e.Store.LastUsage()
	if !ok || u.ModelID == nil || *u.ModelID != route.ModelID {
		t.Fatalf("usage model = %v, want deepseek-chat id %s", u.ModelID, route.ModelID)
	}
	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance >= 100 {
		t.Fatalf("wallet not debited: balance %f", w.Balance)
	}
}

// TestAutoPaidIncludesPremium: a paid user's auto may pick a premium model when
// it is the cheapest registered candidate overall.
func TestAutoPaidIncludesPremium(t *testing.T) {
	var premium *helpers.MockProvider
	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		premium = mockNamed("anthropic")
		s.Registry.Register(premium)
	})
	userID, access := helpers.RegisterUser(t, e, "auto-paid@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)
	enrollPaid(t, e, userID)

	// Premium model is cheapest overall; open pool exists but is pricier.
	e.Store.AddModel("claude-haiku", "anthropic", 0.20, 0.40) // blended 0.60 (cheapest)
	e.Store.AddOpenModel("qwen-max", "qwen", 1.60, 6.40)      // blended 8.00

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("auto"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	if premium.Calls() != 1 {
		t.Fatalf("premium calls = %d, want 1 (paid auto may pick cheapest premium)", premium.Calls())
	}
}

// TestAutoNoRegisteredProviderReturns503: a free user whose only open candidate
// has no registered adapter gets a clean 503 rather than a crash.
func TestAutoNoRegisteredProviderReturns503(t *testing.T) {
	e := helpers.NewTestEnv(t) // only "openai" (premium) registered
	userID, access := helpers.RegisterUser(t, e, "auto-none@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)

	// Open candidate exists in the catalog but its provider has no adapter.
	e.Store.AddOpenModel("deepseek-chat", "deepseek", 0.27, 1.10)

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("auto"))
	helpers.AssertStatus(t, http.StatusServiceUnavailable, status, body)
}

// TestAutoSkipsUnregisteredCandidate: auto skips a cheaper open model whose
// provider is not registered and lands on the next registered candidate.
func TestAutoSkipsUnregisteredCandidate(t *testing.T) {
	var kimi *helpers.MockProvider
	e := helpers.NewTestEnv(t, func(s *v1.Server) {
		kimi = mockNamed("kimi")
		s.Registry.Register(kimi)
	})
	userID, access := helpers.RegisterUser(t, e, "auto-skip@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.SetBalance(userID, 100)

	// Cheapest open model's provider (glm) is NOT registered; kimi is. Auto must
	// skip the cheaper unregistered candidate and land on the registered one.
	e.Store.AddOpenModel("glm-cheap", "glm", 0.05, 0.05)       // blended 0.10 (cheapest, unregistered)
	e.Store.AddOpenModel("moonshot-v1-8k", "kimi", 0.20, 0.20) // blended 0.40 (registered)

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("auto"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	if kimi.Calls() != 1 {
		t.Fatalf("kimi calls = %d, want 1 (auto should skip unregistered cheaper glm)", kimi.Calls())
	}
}
