package messages

import (
	"testing"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// TestUpstreamModelNativeWireName: a branded slug with an upstream_model_id is
// sent to the native provider under its wire name, while the client still sees
// the requested slug.
func TestUpstreamModelNativeWireName(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newPaidUser(t, st, "upstream-native@test.local")
	st.AddModel("deepseek-v4-flash", "deepseek", 120, 240)
	st.SetModelUpstream("deepseek-v4-flash", "deepseek-chat")

	native := &recordingProvider{name: "deepseek"}
	comet := &recordingProvider{name: "comet"}
	d := newFallbackDeps(t, st, "comet", native, comet)

	resp, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "deepseek-v4-flash", MaxTokens: 64}, chat.Meta{})
	if cerr != nil {
		t.Fatalf("process: %v", cerr)
	}
	if resp.Model != "deepseek-v4-flash" {
		t.Fatalf("client must see requested slug, got %q", resp.Model)
	}
	if len(native.called) != 1 || native.called[0] != "deepseek-chat" {
		t.Fatalf("native must receive upstream wire name, calls: %v", native.called)
	}
	if len(comet.called) != 0 {
		t.Fatalf("comet must be untouched when native succeeds, calls: %v", comet.called)
	}
}

// TestUpstreamModelFallbackKeepsSlug: when the native provider fails, the
// fallback aggregator receives the branded slug (not the native wire name),
// because upstream_model_id is native-only.
func TestUpstreamModelFallbackKeepsSlug(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newPaidUser(t, st, "upstream-fallback@test.local")
	st.AddModel("deepseek-v4-flash", "deepseek", 120, 240)
	st.SetModelUpstream("deepseek-v4-flash", "deepseek-chat")

	native := &recordingProvider{name: "deepseek", fail: map[string]bool{"deepseek-chat": true}}
	comet := &recordingProvider{name: "comet"}
	d := newFallbackDeps(t, st, "comet", native, comet)

	resp, cerr := chat.Process(t.Context(), d, userID,
		provider.ChatRequest{Model: "deepseek-v4-flash", MaxTokens: 64}, chat.Meta{})
	if cerr != nil {
		t.Fatalf("process: %v", cerr)
	}
	if resp.Model != "deepseek-v4-flash" {
		t.Fatalf("client must see requested slug, got %q", resp.Model)
	}
	if len(native.called) != 1 || native.called[0] != "deepseek-chat" {
		t.Fatalf("native tried with wire name, calls: %v", native.called)
	}
	if len(comet.called) != 1 || comet.called[0] != "deepseek-v4-flash" {
		t.Fatalf("comet must receive branded slug, calls: %v", comet.called)
	}
}
