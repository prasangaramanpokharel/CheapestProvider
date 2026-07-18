package messages

import (
	"testing"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// BenchmarkProcessNativeUpstream measures the hot path: route lookup, native
// provider call under its upstream wire name, and billing — no fallback hop.
func BenchmarkProcessNativeUpstream(b *testing.B) {
	st := helpers.NewMemStore()
	userID := newFundedUser(b, st, "bench-native@test.local")
	st.SetBalance(userID, 1e12)
	st.AddModel("deepseek-v4-flash", "deepseek", 120, 240)
	st.SetModelUpstream("deepseek-v4-flash", "deepseek-chat")

	native := &recordingProvider{name: "deepseek"}
	comet := &recordingProvider{name: "comet"}
	d := newFallbackDeps(b, st, "comet", native, comet)
	req := provider.ChatRequest{Model: "deepseek-v4-flash", MaxTokens: 64}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		native.called = native.called[:0]
		if _, cerr := chat.Process(b.Context(), d, userID, req, chat.Meta{}); cerr != nil {
			b.Fatalf("process: %v", cerr)
		}
	}
}

// BenchmarkProcessFallbackHop measures the cost of a native failure that falls
// back to the aggregator on the same requested model.
func BenchmarkProcessFallbackHop(b *testing.B) {
	st := helpers.NewMemStore()
	userID := newFundedUser(b, st, "bench-fallback@test.local")
	st.SetBalance(userID, 1e12)
	st.AddModel("deepseek-v4-flash", "deepseek", 120, 240)
	st.SetModelUpstream("deepseek-v4-flash", "deepseek-chat")

	native := &recordingProvider{name: "deepseek", fail: map[string]bool{"deepseek-chat": true}}
	comet := &recordingProvider{name: "comet"}
	d := newFallbackDeps(b, st, "comet", native, comet)
	req := provider.ChatRequest{Model: "deepseek-v4-flash", MaxTokens: 64}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		native.called = native.called[:0]
		comet.called = comet.called[:0]
		if _, cerr := chat.Process(b.Context(), d, userID, req, chat.Meta{}); cerr != nil {
			b.Fatalf("process: %v", cerr)
		}
	}
}
