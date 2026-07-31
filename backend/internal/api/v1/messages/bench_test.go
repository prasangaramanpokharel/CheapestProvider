package messages

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// textFromOld is the pre-optimization implementation, kept here so the A/B is
// measured in one process on identical input.
func textFromOld(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return str
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return ""
	}
	var sb string
	for _, p := range parts {
		sb += p.Text
	}
	return sb
}

// blockContent builds an n-part text content array, the shape agent CLIs send
// for a system prompt or a tool result.
func blockContent(n int) json.RawMessage {
	parts := make([]map[string]string, n)
	for i := range parts {
		parts[i] = map[string]string{"type": "text", "text": fmt.Sprintf("segment %d of the prompt. ", i)}
	}
	raw, _ := json.Marshal(parts)
	return raw
}

func BenchmarkTextFrom(b *testing.B) {
	for _, n := range []int{4, 16, 64} {
		raw := blockContent(n)
		b.Run(fmt.Sprintf("old/%dblocks", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = textFromOld(raw)
			}
		})
		b.Run(fmt.Sprintf("new/%dblocks", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = textFrom(raw)
			}
		})
	}
}

// toolArgs guards the response encoder against malformed upstream arguments.
// It runs once per tool call, so its cost must stay negligible.
func BenchmarkToolArgs(b *testing.B) {
	args := `{"city":"Paris","units":"c"}`
	b.ReportAllocs()
	for b.Loop() {
		_ = toolArgs(args)
	}
}

// A Claude Code turn: a multi-block user message plus a replayed tool result.
func BenchmarkToProviderMessages(b *testing.B) {
	msgs := []anthropicMessage{
		{Role: "user", Content: blockContent(8)},
		{Role: "assistant", Content: json.RawMessage(
			`[{"type":"tool_use","id":"toolu_1","name":"read","input":{"path":"a.go"}}]`)},
		{Role: "user", Content: json.RawMessage(
			`[{"type":"tool_result","tool_use_id":"toolu_1","content":[{"type":"text","text":"file body"}]}]`)},
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = toProviderMessages(msgs)
	}
}

// wordChunks materializes the full word slice before the first flush; this
// records its cost on a short reply so the streaming refactor has a baseline.
func BenchmarkWordChunks(b *testing.B) {
	text := strings.Repeat("the quick brown fox ", 12)
	b.ReportAllocs()
	for b.Loop() {
		_ = wordChunks(text)
	}
}
