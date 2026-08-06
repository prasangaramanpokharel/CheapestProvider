# Messages (AI data plane)

Anthropic Messages API-compatible. Authenticated with **`x-api-key`** (not JWT). Point any
Anthropic-compatible client (Claude Code, Cline, …) at the base URL + your gateway key.

## POST /api/v1/messages
**Headers:** `x-api-key: sk-gw-…`
**Body:**
```json
{ "model": "gpt-4o-mini",
  "max_tokens": 1024,
  "system": "optional string or [{type:text,text}]",
  "messages": [ { "role": "user", "content": "Hello" } ],
  "temperature": 0.7 }
```
`content` may be a string or an array of `{type:"text",text}` blocks.

### `model: "auto"` routing
Send `"model": "auto"` to let the gateway pick the model for you. **Free-tier** callers are
routed to the cheapest available **open-weight** model (DeepSeek, GLM, Qwen, MiniMax, Kimi,
Llama); **paid** callers may also be routed to premium models. The gateway only routes to a
provider whose API key is configured, and billing/usage are recorded against the concrete
model chosen. If no eligible provider is configured, the call returns `503 no_auto_model`.

**200 →** (Anthropic shape)
```json
{ "id":"…","type":"message","role":"assistant","model":"gpt-4o-mini-2024-07-18",
  "content":[{"type":"text","text":"…"}],"stop_reason":"end_turn",
  "usage":{"input_tokens":18,"output_tokens":6} }
```

## Request lifecycle
authenticate key → resolve the caller's plan → build the model chain → **verify credit** →
enforce rolling spend limits → call provider (failing over on `provider_error`) →
compute cost → **debit wallet** (`provider_cost × margin`) → log usage → respond.
Credits are charged **only after a successful response**. Full trace:
[../../README.md](../../README.md).

## Wire formats
The same pipeline is exposed in four request/response shapes, so any agent CLI works by
changing only its base URL and key. See [../../clients.md](../../clients.md).

| Endpoint | Client |
|---|---|
| `POST /api/v1/messages`, `POST /api/v1/messages/stream` | native (Anthropic-shaped) |
| `POST /v1/messages` | Claude Code, Cline, Anthropic SDK |
| `POST /v1/chat/completions` | Codex, Cursor, Kimi, OpenAI SDK |
| `POST /v1/responses` | newer OpenAI SDKs |
| `GET /v1/models`, `GET /v1/models/{id}` | catalog discovery |

Streaming is SSE on every shape (`"stream": true`; OpenAI-style shapes terminate with
`data: [DONE]`). Tool calling is supported on all of them; tool-call IDs are identical
across shapes, so a tool result can be replayed on any endpoint.

## Errors
- `401 unauthorized` — missing/invalid/disabled API key.
- `400 bad_request` — missing `model`/`messages`, or malformed JSON.
- `402 insufficient_funds` — no credit balance (checked before the provider call) or the exact
  charge exceeds the balance.
- `403 model_disabled` — the model exists but is disabled.
- `429 usage_limit_reached` — the plan's 5-hour or 7-day rolling spend cap is exhausted.
- `502 provider_error` / `provider_unavailable` — upstream failed (no charge applied).
- `503 no_auto_model` — `model:"auto"` but no eligible provider is configured for the caller's tier.
- `503 no_plan_model` — every model in the caller's plan is currently unroutable.

## Not implemented
`POST /v1/messages/count_tokens` — not mounted (404). These parameters are accepted with
a `200` but not forwarded upstream: `stop_sequences`, `top_k`, `top_p`, `thinking`,
`response_format`, `parallel_tool_calls`, `reasoning_effort`.
