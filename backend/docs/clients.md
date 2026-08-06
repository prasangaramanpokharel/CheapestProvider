# Connecting AI clients (Claude Code, Codex, Cursor, Cline…)

The gateway exposes **client-compatible endpoints at the root**, so tools that speak the
Anthropic or OpenAI wire format work with only a **base URL + API key** change — no other config.

1. Create a gateway API key in the dashboard (**API Keys → Create**) — it looks like `sk-gw-…`.
2. Make sure your wallet has credit (top up under **Billing**).
3. Point your client at the gateway using the format below.

Base host (local dev): `http://localhost:8080`

---

## Claude Code / Cline / Anthropic SDK

Anthropic clients call `{ANTHROPIC_BASE_URL}/v1/messages`. Set the base URL to the gateway host
(**no `/api/v1`**) and use your gateway key as the Anthropic key.

`~/.claude/settings.json`:
```json
{
  "env": {
    "ANTHROPIC_API_KEY": "sk-gw-your-gateway-key",
    "ANTHROPIC_BASE_URL": "http://localhost:8080",
    "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1"
  }
}
```

Raw check:
```bash
curl -X POST http://localhost:8080/v1/messages \
  -H "x-api-key: sk-gw-your-gateway-key" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{"model":"claude-3-5-sonnet","max_tokens":64,"messages":[{"role":"user","content":"Hello"}]}'
```

Supports non-streaming and SSE streaming (`"stream": true`). Auth via `x-api-key` **or**
`Authorization: Bearer sk-gw-…`.

## Codex / Cursor / ChatGPT SDK / OpenAI-ecosystem tools

OpenAI clients call `{OPENAI_BASE_URL}/chat/completions`. Set the base URL to the gateway host
**with `/v1`**:

```bash
export OPENAI_BASE_URL="http://localhost:8080/v1"
export OPENAI_API_KEY="sk-gw-your-gateway-key"
```

Raw check:
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer sk-gw-your-gateway-key" \
  -H "content-type: application/json" \
  -d '{"model":"gpt-4o-mini","messages":[{"role":"user","content":"Hello"}]}'
```

Supports non-streaming and SSE streaming (`"stream": true`, terminated with `data: [DONE]`).
`GET /v1/models` lists the enabled catalog.

---

## Model routing & the GPT fallback

- The `model` you request is resolved against the catalog; the gateway forwards to that model's
  provider, then bills `provider_cost × margin`.
- **If the requested model's provider isn't configured** (e.g. `ANTHROPIC_API_KEY` is empty), the
  gateway transparently falls back to **`DEFAULT_MODEL`** (default `gpt-4o-mini`) so any client can
  be tested end-to-end against GPT. Set `DEFAULT_MODEL` in the backend env to change it.
- To enable native Claude, set `ANTHROPIC_API_KEY` on the backend — then `claude-*` models route
  to Anthropic instead of falling back.

## Endpoint summary

| Client | Set base URL to | Calls | Auth |
|---|---|---|---|
| Claude Code / Cline / Anthropic SDK | `http://localhost:8080` | `POST /v1/messages` | `x-api-key` or Bearer |
| Codex / Cursor / Kimi / OpenAI SDK | `http://localhost:8080/v1` | `POST /v1/chat/completions` | Bearer or `x-api-key` |
| Newer OpenAI SDKs (Responses API) | `http://localhost:8080/v1` | `POST /v1/responses` | Bearer or `x-api-key` |
| Our own clients | `http://localhost:8080/api/v1` | `POST /api/v1/messages[/stream]` | `x-api-key` |

All of these share the gateway's auth → credit-check → routing → billing → usage-logging
pipeline. Streaming and tool calling work on every one, and tool-call IDs are identical
across shapes, so a tool result can be replayed on any endpoint.
