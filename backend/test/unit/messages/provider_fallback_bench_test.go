package messages

import (
	"context"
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

// streamReplayProvider emits its stream asynchronously, the way real provider
// adapters do: CreateStream returns the channel immediately (after spawning a
// producer goroutine) so streamAttempt can hand it back before the frames are
// consumed. A synchronous emit would deadlock — the producer would fill its
// buffer before the SSE drainer ever starts (recordingProvider is safe for the
// non-stream Process path but not for a drain-you-don't-own bench loop).
type streamReplayProvider struct {
	name string
}

func (p *streamReplayProvider) Name() string { return p.name }

func (p *streamReplayProvider) CreateMessage(_ context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	return provider.ChatResponse{
		ID: "r", Model: req.Model, Content: "ok",
		Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 10, TotalTokens: 20},
	}, nil
}

func (p *streamReplayProvider) CreateStream(_ context.Context, req provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	ch := make(chan provider.StreamEvent, 2)
	go func() {
		defer close(ch)
		ch <- provider.StreamEvent{Text: "ok"}
		ch <- provider.StreamEvent{Done: true, FinishReason: "stop",
			Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 10, TotalTokens: 20}}
	}()
	return ch, nil
}

// BenchmarkProcessStream measures the live streaming path end to end: the same
// routing/wallet/spend-limit gates as Process, but returning a live event channel
// that must be drained to EOF and settled exactly once with the final usage. It
// is the direct streaming counterpart of BenchmarkProcessNativeUpstream — the gap
// between the two is the streaming machinery's per-request overhead.
func BenchmarkProcessStream(b *testing.B) {
	st := helpers.NewMemStore()
	userID := newFundedUser(b, st, "bench-stream@test.local")
	st.SetBalance(userID, 1e12)
	st.AddModel("deepseek-v4-flash", "deepseek", 120, 240)
	st.SetModelUpstream("deepseek-v4-flash", "deepseek-chat")

	native := &streamReplayProvider{name: "deepseek"}
	comet := &streamReplayProvider{name: "comet"}
	d := newFallbackDeps(b, st, "comet", native, comet)
	req := provider.ChatRequest{Model: "deepseek-v4-flash", MaxTokens: 64}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, cerr := chat.ProcessStream(b.Context(), d, userID, req, chat.Meta{})
		if cerr != nil {
			b.Fatalf("process stream: %v", cerr)
		}
		// Drain to EOF, collecting the final usage just like the SSE handlers do,
		// then settle exactly once so billing+usage logging runs per iteration.
		var usage provider.Usage
		for ev := range s.Events {
			if ev.Done {
				usage = ev.Usage
			}
		}
		if serr := s.Settle(b.Context(), provider.ChatResponse{Model: req.Model, Usage: usage}); serr != nil {
			b.Fatalf("settle: %v", serr)
		}
	}
}
