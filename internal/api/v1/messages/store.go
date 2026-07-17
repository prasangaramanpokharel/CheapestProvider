package messages

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the AI data plane (API-key authenticated): the native
// /api/v1/messages endpoints plus the root-level wire-compatible endpoints that
// let Anthropic- and OpenAI-shaped clients point their base URL at the gateway.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)

	rt.Keyed("POST /api/v1/messages", h.Create)
	rt.Keyed("POST /api/v1/messages/stream", h.CreateStream)

	// Wire-compatible endpoints at the root (API key):
	// Claude Code / Anthropic SDK → ANTHROPIC_BASE_URL=http://host:8080
	// Codex / Cursor / OpenAI SDK → OPENAI_BASE_URL=http://host:8080/v1
	rt.Keyed("POST /v1/messages", h.Anthropic)
	rt.Keyed("POST /v1/chat/completions", h.ChatCompletions)
	rt.Keyed("POST /v1/responses", h.Responses)
	rt.Keyed("GET /v1/models", h.Models)
	rt.Keyed("GET /v1/models/{id}", h.Model)
}
