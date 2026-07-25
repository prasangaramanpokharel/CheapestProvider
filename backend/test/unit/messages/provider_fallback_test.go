package messages

import (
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

// newFallbackDeps registers the given providers and points FallbackProvider at
// the aggregator slug so a model's native provider fails over to it.
func newFallbackDeps(t testing.TB, st *helpers.MemStore, fallback string, provs ...provider.Provider) *core.Deps {
	t.Helper()
	reg := registry.New()
	for _, p := range provs {
		reg.Register(p)
	}
	if fallback != "" {
		st.Aggregators = map[string]bool{fallback: true}
	}
	return &core.Deps{
		Store:            st,
		Registry:         reg,
		Logger:           slog.New(slog.NewTextHandler(io.Discard, nil)),
		DefaultProvider:  provs[0].Name(),
		FallbackProvider: fallback,
	}
}

func newPaidUser(t *testing.T, st *helpers.MemStore, email string) string {
	t.Helper()
	userID := newFundedUser(t, st, email)
	plan, err := st.CreatePlan(t.Context(), store.PlanParams{
		Name: "pro", Price: 20, DurationDays: 30, Status: "active",
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if _, err := st.EnrollUser(t.Context(), userID, plan.ID); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	return userID
}

// TestProviderFallbackToComet: a model whose native provider fails is retried on
// the fallback aggregator with the SAME model, and the response is served.
func TestProviderFallbackToComet(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newPaidUser(t, st, "provider-fallback@test.local")
	st.AddModel("deepseek-v4", "deepseek", 100, 200)

	native := &recordingProvider{name: "deepseek", fail: map[string]bool{"deepseek-v4": true}}
	comet := &recordingProvider{name: "comet"}
	d := newFallbackDeps(t, st, "comet", native, comet)

	resp, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "deepseek-v4", MaxTokens: 64}, chat.Meta{})
	if cerr != nil {
		t.Fatalf("process: %v", cerr)
	}
	if resp.Model != "deepseek-v4" {
		t.Fatalf("expected same model served, got %q", resp.Model)
	}
	if len(native.called) != 1 || native.called[0] != "deepseek-v4" {
		t.Fatalf("expected native tried first with same model, calls: %v", native.called)
	}
	if len(comet.called) != 1 || comet.called[0] != "deepseek-v4" {
		t.Fatalf("expected comet retried with same model, calls: %v", comet.called)
	}
}

// TestProviderFallbackNativeFirst: when the native provider succeeds, the
// fallback aggregator is never called.
func TestProviderFallbackNativeFirst(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newPaidUser(t, st, "provider-native@test.local")
	st.AddModel("deepseek-v4", "deepseek", 100, 200)

	native := &recordingProvider{name: "deepseek"}
	comet := &recordingProvider{name: "comet"}
	d := newFallbackDeps(t, st, "comet", native, comet)

	if _, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "deepseek-v4", MaxTokens: 64}, chat.Meta{}); cerr != nil {
		t.Fatalf("process: %v", cerr)
	}
	if len(native.called) != 1 {
		t.Fatalf("expected native called once, calls: %v", native.called)
	}
	if len(comet.called) != 0 {
		t.Fatalf("expected comet untouched, calls: %v", comet.called)
	}
}

// TestProviderFallbackDisabled: with no fallback configured, a failing native
// provider surfaces provider_error (the outer model-swap loop then applies).
func TestProviderFallbackDisabled(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newPaidUser(t, st, "provider-nofallback@test.local")
	st.AddModel("deepseek-v4", "deepseek", 100, 200)

	native := &recordingProvider{name: "deepseek", fail: map[string]bool{"deepseek-v4": true}}
	d := newFallbackDeps(t, st, "", native)

	_, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "deepseek-v4", MaxTokens: 64}, chat.Meta{})
	if cerr == nil {
		t.Fatal("expected provider_error with no fallback")
	}
	if cerr.Code != "provider_error" {
		t.Fatalf("expected provider_error, got %q", cerr.Code)
	}
}
