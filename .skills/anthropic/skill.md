# Skill: Anthropic Messages compatibility

The gateway's public `/api/v1/messages` speaks the **Anthropic Messages API**, so Claude Code / Cline / Anthropic SDKs work by only changing Base URL + API key.

## Request (accepted subset)
```json
{ "model": "...", "max_tokens": 1024, "system": "...",
  "messages": [{"role":"user","content":"..."}], "temperature": 0.7, "stream": false }
```
- `content` may be a **string** or an **array of blocks** `[{"type":"text","text":"..."}]` → `extractText` concatenates.
- Auth header: `x-api-key` (also accepts `Authorization: Bearer`).

## Response
```json
{ "id":"...", "type":"message", "role":"assistant", "model":"...",
  "content":[{"type":"text","text":"..."}], "stop_reason":"end_turn",
  "usage":{"input_tokens":N,"output_tokens":M} }
```

## Translation
`message_handlers.go` maps Anthropic ⇆ normalized `provider.ChatRequest`/`ChatResponse`; each provider adapter maps normalized ⇆ its own wire format (e.g. OpenAI chat completions). Keep the edge Anthropic-shaped regardless of the downstream provider.

## TODO
- Streaming SSE (`/messages/stream`) — currently 501.
- Vision/image blocks, tool_use/tool_result blocks — not yet mapped.

## Using the Claude API from app code
If writing code that calls Claude/Anthropic directly, consult the `claude-api` skill for current model IDs/pricing — don't hardcode from memory.

## Related
[[api]] [[provider]] [[stream-notes]]
