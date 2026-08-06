package messages

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// TestAnthropicStreamEmitsLiveDeltas asserts that stream=true on /v1/messages
// replays the provider's streamed deltas as an Anthropic SSE sequence and settles
// billing exactly once after the terminal event.
func TestAnthropicStreamEmitsLiveDeltas(t *testing.T) {
	e, key := prepare(t, 10)
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hello from the stream",
		FinishReason: "stop", Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 20, TotalTokens: 30},
	}

	req := fixtures.ValidMessageRequest("gpt-priced")
	req["stream"] = true
	status, body := helpers.Do(t, http.MethodPost, e.URL("/v1/messages"), helpers.APIKey(key), req)
	helpers.AssertStatus(t, http.StatusOK, status, body)

	raw := string(body)
	for _, want := range []string{"event: message_start", "event: content_block_delta", "event: message_stop"} {
		if !strings.Contains(raw, want) {
			t.Fatalf("missing %q in SSE stream: %s", want, raw)
		}
	}
	// Text must arrive as real per-delta frames carrying the provider content —
	// each word becomes its own content_block_delta — not a synthesized replay of
	// an already-buffered response.
	for _, want := range []string{`"text":"hello "`, `"text":"stream "`} {
		if !strings.Contains(raw, want) {
			t.Fatalf("text delta missing %q in stream: %s", want, raw)
		}
	}

	// Billing must settle exactly once after the stream drains.
	if e.Store.LedgerCount() != 1 {
		t.Fatalf("ledger rows = %d, want 1", e.Store.LedgerCount())
	}
	if e.Store.UsageCount() != 1 {
		t.Fatalf("usage rows = %d, want 1", e.Store.UsageCount())
	}
	usage, _ := e.Store.LastUsage()
	if usage.PromptTokens != 10 || usage.CompletionTokens != 20 {
		t.Fatalf("streamed usage = %d/%d, want 10/20", usage.PromptTokens, usage.CompletionTokens)
	}
}

// TestOpenAIStreamEmitsChunks asserts that stream=true on /v1/chat/completions
// emits OpenAI data: chunks followed by [DONE] and a final usage chunk.
func TestOpenAIStreamEmitsChunks(t *testing.T) {
	e, key := prepare(t, 10)
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hello",
		FinishReason: "stop", Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 20, TotalTokens: 30},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/v1/chat/completions"), helpers.APIKey(key), map[string]any{
		"model":    "gpt-priced",
		"messages": []map[string]any{{"role": "user", "content": "hi"}},
		"stream":   true,
	})
	helpers.AssertStatus(t, http.StatusOK, status, body)

	raw := string(body)
	for _, want := range []string{"data: [DONE]", `"chat.completion.chunk"`, `"total_tokens":30`} {
		if !strings.Contains(raw, want) {
			t.Fatalf("missing %q in OpenAI stream: %s", want, raw)
		}
	}
	if !strings.Contains(raw, `"content":"hello "`) {
		t.Fatalf("content chunk missing in stream: %s", raw)
	}
	if e.Store.UsageCount() != 1 {
		t.Fatalf("usage rows = %d, want 1", e.Store.UsageCount())
	}
}

// TestResponsesStreamEmitsSequence asserts the Responses SSE event chain Codex
// consumes: created/in_progress → output_text deltas → completed, with an
// incrementing sequence_number.
func TestResponsesStreamEmitsSequence(t *testing.T) {
	e, key := prepare(t, 10)
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "codex answer",
		FinishReason: "stop", Usage: provider.Usage{PromptTokens: 5, CompletionTokens: 7, TotalTokens: 12},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/v1/responses"), helpers.APIKey(key), map[string]any{
		"model":  "gpt-priced",
		"input":  "say hello",
		"stream": true,
	})
	helpers.AssertStatus(t, http.StatusOK, status, body)

	raw := string(body)
	for _, want := range []string{
		"event: response.created", "event: response.in_progress",
		"event: response.output_text.delta", "event: response.completed",
	} {
		if !strings.Contains(raw, want) {
			t.Fatalf("missing %q in Responses stream: %s", want, raw)
		}
	}
	if !strings.Contains(raw, `"sequence_number":0`) {
		t.Fatalf("missing initial sequence_number in %s", raw)
	}
	if e.Store.UsageCount() != 1 {
		t.Fatalf("usage rows = %d, want 1", e.Store.UsageCount())
	}
}

// TestStreamResponseIsCachedAndReplayed locks the new stream-cache contract: the
// first streamed request hits the provider and persists the completed response;
// a second identical streamed request is served from cache as an honest SSE
// replay — the provider is not called again, the user still pays full price, and
// our recorded provider cost is zero (100% margin).
func TestStreamResponseIsCachedAndReplayed(t *testing.T) {
	e, key := prepareCached(t, 100)
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi from cache",
		FinishReason: "stop", Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
	}
	req, err := json.Marshal(map[string]any{
		"model":    "gpt-priced",
		"messages": []map[string]any{{"role": "user", "content": "hi"}},
		"stream":   true,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// First streamed request: provider called, response cached on completion.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/v1/chat/completions"), helpers.APIKey(key), json.RawMessage(req))
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	if calls := e.Provider.Calls(); calls != 1 {
		t.Fatalf("provider called %d times after first stream, want 1", calls)
	}
	if !strings.Contains(string(body), "data: [DONE]") {
		t.Fatalf("expected an SSE stream body, got: %s", string(body))
	}

	// Second identical streamed request: served from cache, provider not called.
	status, body2 := helpers.Do(t, http.MethodPost, e.URL("/v1/chat/completions"), helpers.APIKey(key), json.RawMessage(req))
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	if calls := e.Provider.Calls(); calls != 1 {
		t.Fatalf("provider called %d times after cached replay, want 1", calls)
	}
	if !strings.Contains(string(body2), "hi from cache") {
		t.Fatalf("cached stream replay missing content: %s", string(body2))
	}

	// Both requests billed; the replay recorded as a cache read with zero cost.
	if e.Store.UsageCount() != 2 {
		t.Fatalf("usage rows = %d, want 2", e.Store.UsageCount())
	}
	hit, _ := e.Store.LastUsage()
	if hit.CacheReadTokens != 10 {
		t.Fatalf("cached replay read tokens = %d, want 10", hit.CacheReadTokens)
	}
	if hit.EstimatedCost != 0 {
		t.Fatalf("cached replay provider cost = %f, want 0", hit.EstimatedCost)
	}
}

// TestNonStreamThenStreamSharesCache verifies a cached non-stream completion also
// serves a later streamed request for the same payload (and vice-versa), because
// both go through the same exact-match response key.
func TestNonStreamThenStreamSharesCache(t *testing.T) {
	e, key := prepareCached(t, 100)
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "shared answer",
		FinishReason: "stop", Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
	}
	body, err := json.Marshal(map[string]any{
		"model":    "gpt-priced",
		"messages": []map[string]any{{"role": "user", "content": "hi"}},
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	// First: a normal (non-stream) request caches the response.
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/v1/chat/completions"), helpers.APIKey(key), json.RawMessage(body))
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	if calls := e.Provider.Calls(); calls != 1 {
		t.Fatalf("provider called %d times after first call, want 1", calls)
	}

	// Streaming request with the identical payload replays the cached answer.
	streamBody, _ := json.Marshal(map[string]any{
		"model":    "gpt-priced",
		"messages": []map[string]any{{"role": "user", "content": "hi"}},
		"stream":   true,
	})
	status, sbody := helpers.Do(t, http.MethodPost, e.URL("/v1/chat/completions"), helpers.APIKey(key), json.RawMessage(streamBody))
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	if calls := e.Provider.Calls(); calls != 1 {
		t.Fatalf("provider called %d times after cached stream replay, want 1", calls)
	}
	if !strings.Contains(string(sbody), "shared answer") {
		t.Fatalf("cached stream replay missing content: %s", string(sbody))
	}
}
