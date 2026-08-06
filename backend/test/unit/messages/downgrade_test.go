package messages

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// recordingProvider answers every call and records the model slugs it was
// asked for; slugs in failFirst error once each before succeeding.
type recordingProvider struct {
	name   string
	called []string
	fail   map[string]bool
}

func (p *recordingProvider) Name() string { return p.name }

func (p *recordingProvider) CreateMessage(_ context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	p.called = append(p.called, req.Model)
	if p.fail[req.Model] {
		return provider.ChatResponse{}, context.DeadlineExceeded
	}
	return provider.ChatResponse{
		ID: "r", Model: req.Model, Content: "ok",
		Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 10, TotalTokens: 20},
	}, nil
}

func (p *recordingProvider) CreateStream(ctx context.Context, req provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	p.called = append(p.called, req.Model)
	if p.fail[req.Model] {
		return nil, context.DeadlineExceeded
	}
	ch := make(chan provider.StreamEvent, 1)
	ch <- provider.StreamEvent{Text: "ok"}
	ch <- provider.StreamEvent{Done: true, FinishReason: "stop",
		Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 10, TotalTokens: 20}}
	close(ch)
	return ch, nil
}

func newDowngradeDeps(t *testing.T, st *helpers.MemStore, prov provider.Provider) *core.Deps {
	t.Helper()
	reg := registry.New()
	reg.Register(prov)
	return &core.Deps{
		Store:           st,
		Registry:        reg,
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		DefaultProvider: prov.Name(),
	}
}

func newFundedUser(t testing.TB, st *helpers.MemStore, email string) string {
	t.Helper()
	user, err := st.CreateUser(t.Context(), email, "hash", nil)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	st.SetBalance(user.ID, 100)
	return user.ID
}

// TestFreePlanPremiumModelDowngrades: a free user explicitly requesting a
// premium (non-open) model is transparently routed to the open pool.
func TestFreePlanPremiumModelDowngrades(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newFundedUser(t, st, "free-downgrade@test.local")
	st.AddModel("claude-opus-premium", "openai", 4000, 20000)
	st.AddOpenModel("cheap-open", "openai", 100, 200)

	prov := &recordingProvider{name: "openai"}
	d := newDowngradeDeps(t, st, prov)

	resp, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "claude-opus-premium", MaxTokens: 64}, chat.Meta{})
	if cerr != nil {
		t.Fatalf("process: %v", cerr)
	}
	if resp.Model != "cheap-open" {
		t.Fatalf("expected downgrade to cheap-open, served %q", resp.Model)
	}
}

// TestFreePlanOpenModelFailsOver: a free user's explicit open-pool model that
// hits a provider error fails over to the next open model instead of erroring.
func TestFreePlanOpenModelFailsOver(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newFundedUser(t, st, "free-failover@test.local")
	st.AddOpenModel("open-a", "openai", 100, 200)
	st.AddOpenModel("open-b", "openai", 300, 600)

	prov := &recordingProvider{name: "openai", fail: map[string]bool{"open-a": true}}
	d := newDowngradeDeps(t, st, prov)

	resp, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "open-a", MaxTokens: 64}, chat.Meta{})
	if cerr != nil {
		t.Fatalf("process: %v", cerr)
	}
	if resp.Model != "open-b" {
		t.Fatalf("expected failover to open-b, served %q", resp.Model)
	}
	if len(prov.called) != 2 || prov.called[0] != "open-a" {
		t.Fatalf("expected open-a attempted first, calls: %v", prov.called)
	}
}

// TestPaidPlanRoutesVerbatim: a paid user keeps exactly the requested model.
func TestPaidPlanRoutesVerbatim(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newFundedUser(t, st, "paid-verbatim@test.local")
	st.AddModel("claude-opus-premium", "openai", 4000, 20000)
	st.AddOpenModel("cheap-open", "openai", 100, 200)

	plan, err := st.CreatePlan(t.Context(), store.PlanParams{
		Name: "pro", Price: 20, DurationDays: 30, Status: "active",
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if _, err := st.EnrollUser(t.Context(), userID, plan.ID); err != nil {
		t.Fatalf("enroll: %v", err)
	}

	prov := &recordingProvider{name: "openai"}
	d := newDowngradeDeps(t, st, prov)

	resp, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "claude-opus-premium", MaxTokens: 64}, chat.Meta{})
	if cerr != nil {
		t.Fatalf("process: %v", cerr)
	}
	if resp.Model != "claude-opus-premium" {
		t.Fatalf("expected verbatim routing, served %q", resp.Model)
	}
}

// TestFreePlanEmptyPoolRoutesVerbatim: with no open pool the premium request
// is forwarded unchanged (no regression).
func TestFreePlanEmptyPoolRoutesVerbatim(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newFundedUser(t, st, "free-emptypool@test.local")
	st.AddModel("claude-opus-premium", "openai", 4000, 20000)

	prov := &recordingProvider{name: "openai"}
	d := newDowngradeDeps(t, st, prov)

	resp, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "claude-opus-premium", MaxTokens: 64}, chat.Meta{})
	if cerr != nil {
		t.Fatalf("process: %v", cerr)
	}
	if resp.Model != "claude-opus-premium" {
		t.Fatalf("expected verbatim routing, served %q", resp.Model)
	}
}
