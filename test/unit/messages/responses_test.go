package messages

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/helpers"
)

// A Codex tool-loop turn carries only reasoning + function_call + function_call_output
// items (no plain user message). It must still route, respond 200, and log usage —
// the tool output is folded in as a user turn.
func TestResponsesToolOutputTurnLogs(t *testing.T) {
	e, key := prepare(t, 10)
	body := map[string]any{
		"model":        "gpt-priced",
		"instructions": "You are Codex.",
		"input": []map[string]any{
			{"type": "reasoning", "summary": []any{}},
			{"type": "function_call", "name": "shell", "arguments": "{}", "call_id": "c1"},
			{"type": "function_call_output", "call_id": "c1", "output": "2026-07-16 12:27:52"},
		},
		"stream": false,
	}
	status, resp := helpers.Do(t, http.MethodPost, e.URL("/v1/responses"), helpers.APIKey(key), body)
	helpers.AssertStatus(t, http.StatusOK, status, resp)
	if e.Store.UsageCount() != 1 {
		t.Fatalf("usage rows = %d, want 1 (tool-result turn must be logged)", e.Store.UsageCount())
	}
}

// A turn with no message text and no tool output is genuinely empty and rejected.
func TestResponsesEmptyInputRejected(t *testing.T) {
	e, key := prepare(t, 10)
	body := map[string]any{
		"model":  "gpt-priced",
		"input":  []map[string]any{{"type": "reasoning", "summary": []any{}}},
		"stream": false,
	}
	status, resp := helpers.Do(t, http.MethodPost, e.URL("/v1/responses"), helpers.APIKey(key), body)
	helpers.AssertStatus(t, http.StatusBadRequest, status, resp)
	if e.Store.UsageCount() != 0 {
		t.Fatalf("usage rows = %d, want 0", e.Store.UsageCount())
	}
}
