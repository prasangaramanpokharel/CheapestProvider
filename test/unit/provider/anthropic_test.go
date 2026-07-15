package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	prov "github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/provider/anthropic"
)

// TestAnthropicCreateMessage verifies request translation, prompt-cache wiring,
// and response parsing against a mock Anthropic server (no live key required).
func TestAnthropicCreateMessage(t *testing.T) {
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/v1/messages") {
			t.Errorf("path = %q, want .../v1/messages", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "msg_123",
			"type": "message",
			"role": "assistant",
			"model": "claude-opus-4-8",
			"content": [{"type": "text", "text": "Hello from Claude"}],
			"stop_reason": "end_turn",
			"usage": {"input_tokens": 10, "output_tokens": 4, "cache_read_input_tokens": 90, "cache_creation_input_tokens": 0}
		}`))
	}))
	defer srv.Close()

	client := anthropic.New("test-key", srv.URL)
	resp, err := client.CreateMessage(context.Background(), prov.ChatRequest{
		Model:     "claude-opus-4-8",
		System:    "You are a terse assistant.",
		Messages:  []prov.Message{{Role: "user", Content: "hi"}},
		MaxTokens: 64,
	})
	if err != nil {
		t.Fatalf("CreateMessage: %v", err)
	}

	if resp.Content != "Hello from Claude" {
		t.Fatalf("content = %q", resp.Content)
	}
	// Input tokens should include cache reads (10 + 90).
	if resp.Usage.PromptTokens != 100 || resp.Usage.CompletionTokens != 4 {
		t.Fatalf("usage = %+v, want prompt=100 completion=4", resp.Usage)
	}
	if resp.FinishReason != "end_turn" {
		t.Fatalf("finish reason = %q", resp.FinishReason)
	}

	// The system prompt must be sent with an ephemeral cache_control breakpoint.
	sysRaw, _ := json.Marshal(gotBody["system"])
	if !strings.Contains(string(sysRaw), "cache_control") || !strings.Contains(string(sysRaw), "ephemeral") {
		t.Fatalf("system prompt missing cache_control: %s", sysRaw)
	}
	if gotBody["model"] != "claude-opus-4-8" {
		t.Fatalf("model = %v", gotBody["model"])
	}
}

func TestAnthropicNameAndInterface(t *testing.T) {
	var _ prov.Provider = anthropic.New("k", "")
	if anthropic.New("k", "").Name() != "anthropic" {
		t.Fatal("Name() should be 'anthropic'")
	}
}
