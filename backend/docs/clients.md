# Connecting AI Clients (Kimi Code, Codex CLI, Cursor, Claude Code, Cline, OpenCode…)

The gateway exposes **client-compatible endpoints at the root**, so tools that speak the Anthropic, OpenAI Chat Completions, or OpenAI Responses wire formats work with only a **Base URL + API Key** change — no code modifications or custom adapters needed.

1. Create a gateway API key in the dashboard (**API Keys → Create**) — starts with `sk-gw-…`.
2. Ensure your wallet has credits (or an active plan enrollment).
3. Configure your client using the exact settings below.

---

## 1. Kimi Code

Kimi Code supports Anthropic Messages API or OpenAI-compatible backends.

### Via Anthropic Protocol:
* **Base URL**: `https://your-gateway.domain` (or `http://localhost:8080`)
* **API Key**: `sk-gw-your-gateway-key`
* **Model**: `claude-3-5-sonnet` / `auto` / `deepseek-chat`

### Via OpenAI Protocol:
* **Base URL**: `https://your-gateway.domain/v1` (or `http://localhost:8080/v1`)
* **API Key**: `sk-gw-your-gateway-key`
* **Model**: `auto` / `gpt-4o` / `deepseek-chat`

---

## 2. OpenAI Codex CLI

Codex CLI uses the **OpenAI Responses API** (`POST /v1/responses`).

Configure `~/.codex/config.json` or export environment variables:
```bash
export OPENAI_BASE_URL="http://localhost:8080/v1"
export OPENAI_API_KEY="sk-gw-your-gateway-key"
```

To run with auto-routing:
```bash
codex --model auto "Refactor the database queries"
```
* Supports multi-turn conversation and function calls (`function_call` / `function_call_output`).
* Inlined and clipboard images (`[Image #1]`) are automatically parsed and passed through the Vision Fallback Pipeline.

---

## 3. Cursor IDE

Configure Cursor to use the AI Gateway for all inline completions, chat, and composer agents:

1. Open **Cursor Settings** (`Ctrl+,` or `Cmd+,`) → **Models**.
2. Under **OpenAI API Key**, paste your gateway key: `sk-gw-your-gateway-key`.
3. Enable **Override OpenAI Base URL** and set:
   ```
   http://localhost:8080/v1
   ```
   *(or your production gateway URL `https://your-gateway.domain/v1`)*
4. Under **Model Names**, add any models you want to use (e.g. `claude-3-5-sonnet`, `gpt-4o`, `deepseek-chat`, `auto`).
5. Cursor will discover available models via `GET /v1/models`.

---

## 4. Claude Code / OpenCode / Cline / Roo Code / Continue

Anthropic-native agentic tools call `{ANTHROPIC_BASE_URL}/v1/messages`.

### Claude Code (`~/.claude/settings.json`):
```json
{
  "env": {
    "ANTHROPIC_API_KEY": "sk-gw-your-gateway-key",
    "ANTHROPIC_BASE_URL": "http://localhost:8080",
    "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1"
  }
}
```

### OpenCode / Continue / Cline:
* **Anthropic Base URL**: `http://localhost:8080` (no `/api/v1`)
* **Anthropic API Key**: `sk-gw-your-gateway-key`
* **Model**: `claude-3-5-sonnet` / `auto` / `deepseek-coder`

---

## Endpoint Compatibility Matrix

| Client | Protocol Wire | Gateway Base URL | Mount Endpoint | Supported Features |
|---|---|---|---|---|
| **Claude Code / OpenCode / Cline** | Anthropic Messages | `http://localhost:8080` | `POST /v1/messages` | Tool use, SSE streams, inlined images, vision fallback |
| **Cursor / Kimi Code / OpenAI SDK** | OpenAI Chat Completions | `http://localhost:8080/v1` | `POST /v1/chat/completions` | Function calling, SSE streaming (`[DONE]`), model list |
| **Codex CLI** | OpenAI Responses | `http://localhost:8080/v1` | `POST /v1/responses` | Responses SSE sequence, tool calls, image input parts |
| **Custom / Internal SDKs** | Gateway Native | `http://localhost:8080/api/v1` | `POST /api/v1/messages` | Native gateway routing, usage metadata, auth |
