package messages

import (
	"encoding/json"
	"testing"
)

// Parallel tool calls arrive as consecutive function_call items; chat/completions
// requires them in one assistant message so the tool results that follow answer
// calls in the latest turn (else DeepSeek rejects with "insufficient tool messages").
func TestParseResponsesInputMergesParallelToolCalls(t *testing.T) {
	raw, _ := json.Marshal([]map[string]any{
		{"type": "function_call", "name": "shell", "arguments": "{}", "call_id": "c1"},
		{"type": "function_call", "name": "read", "arguments": "{}", "call_id": "c2"},
		{"type": "function_call_output", "call_id": "c1", "output": "out1"},
		{"type": "function_call_output", "call_id": "c2", "output": "out2"},
	})

	msgs, _ := parseResponsesInput(raw)

	if len(msgs) != 3 {
		t.Fatalf("messages = %d, want 3 (1 assistant + 2 tool)", len(msgs))
	}
	if msgs[0].Role != "assistant" || len(msgs[0].ToolCalls) != 2 {
		t.Fatalf("first message must be one assistant turn with 2 tool_calls, got role=%q calls=%d", msgs[0].Role, len(msgs[0].ToolCalls))
	}
	if msgs[0].ToolCalls[0].ID != "c1" || msgs[0].ToolCalls[1].ID != "c2" {
		t.Fatalf("tool call ids = %q,%q, want c1,c2", msgs[0].ToolCalls[0].ID, msgs[0].ToolCalls[1].ID)
	}
	if msgs[1].Role != "tool" || msgs[1].ToolCallID != "c1" {
		t.Fatalf("second message = role %q id %q, want tool/c1", msgs[1].Role, msgs[1].ToolCallID)
	}
	if msgs[2].Role != "tool" || msgs[2].ToolCallID != "c2" {
		t.Fatalf("third message = role %q id %q, want tool/c2", msgs[2].Role, msgs[2].ToolCallID)
	}
}

// A tool result following its call must not be swallowed into the assistant turn.
func TestParseResponsesInputSingleToolCall(t *testing.T) {
	raw, _ := json.Marshal([]map[string]any{
		{"type": "function_call", "name": "shell", "arguments": "{}", "call_id": "c1"},
		{"type": "function_call_output", "call_id": "c1", "output": "out1"},
	})

	msgs, _ := parseResponsesInput(raw)

	if len(msgs) != 2 {
		t.Fatalf("messages = %d, want 2", len(msgs))
	}
	if msgs[0].Role != "assistant" || len(msgs[0].ToolCalls) != 1 {
		t.Fatalf("first = role %q calls %d, want assistant/1", msgs[0].Role, len(msgs[0].ToolCalls))
	}
	if msgs[1].Role != "tool" || msgs[1].ToolCallID != "c1" {
		t.Fatalf("second = role %q id %q, want tool/c1", msgs[1].Role, msgs[1].ToolCallID)
	}
}

func TestParseResponsesInputWithImages(t *testing.T) {
	raw, _ := json.Marshal([]map[string]any{
		{
			"type": "message",
			"role": "user",
			"content": []map[string]any{
				{"type": "input_text", "text": "What is in this image?"},
				{"type": "input_image", "image_url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="},
			},
		},
	})

	msgs, images := parseResponsesInput(raw)
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}
	if msgs[0].Content != "What is in this image?" {
		t.Fatalf("expected text 'What is in this image?', got %q", msgs[0].Content)
	}
	if len(images) != 1 {
		t.Fatalf("expected 1 image, got %d", len(images))
	}
	if images[0].MediaType != "image/png" {
		t.Fatalf("expected media type 'image/png', got %q", images[0].MediaType)
	}
}
