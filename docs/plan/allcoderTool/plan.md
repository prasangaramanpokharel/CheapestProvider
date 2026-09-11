# Multi-Client Tool Calling, SSE Streaming & Error Compatibility Plan

## 1. Executive Summary & Vision

The AI Gateway provides a single universal endpoint that abstracts away heterogeneous backend providers (Anthropic, OpenAI, DeepSeek, Qwen, Kimi, Comet, etc.) while maintaining 100% native wire compatibility for leading AI coding agents and IDE extensions:

1. **Claude Code & Anthropic SDKs** (`POST /v1/messages`, `POST /api/v1/messages`)
2. **Codex CLI / Responses API** (`POST /v1/responses`)
3. **Cursor, Cline, Roo Code, Continue & OpenAI SDKs** (`POST /v1/chat/completions`)
4. **Kimi Code, OpenCode & DeepSeek Tools** (`/v1/messages` or `/v1/chat/completions`)

This specification maps the exact request/response lifecycles, tool invocation protocols, SSE streaming events, low-balance / payment error handling, and concrete roadmap improvements to maximize power, speed, and cross-client reliability.

---

## 2. Protocol & Tool Calling Comparison Matrix

| Feature / Client | Claude Code (Anthropic) | Codex (OpenAI Responses) | Cursor / Cline / Roo Code (Chat Completions) | Kimi / OpenCode |
|---|---|---|---|---|
| **Primary Route** | `/v1/messages` | `/v1/responses` | `/v1/chat/completions` | `/v1/chat/completions` or `/v1/messages` |
| **Auth Headers** | `x-api-key: sk-gw-...` or `Authorization: Bearer` | `Authorization: Bearer sk-gw-...` | `Authorization: Bearer sk-gw-...` | `Authorization: Bearer sk-gw-...` |
| **Tool Declaration** | `tools: [{name, description, input_schema}]` | `tools: [{type: "function", name, description, parameters}]` (flat) | `tools: [{type: "function", function: {name, description, parameters}}]` | Matches OpenAI or Anthropic format |
| **Assistant Tool Call** | Content block `{type: "tool_use", id, name, input}` | Item `{type: "function_call", call_id, name, arguments}` | `tool_calls: [{id, type: "function", function: {name, arguments}}]` | `tool_calls` or `tool_use` |
| **Client Tool Response** | Content block `{type: "tool_result", tool_use_id, content, is_error}` | Item `{type: "function_call_output", call_id, output}` | Message `{role: "tool", tool_call_id, content}` | Role `tool` or block `tool_result` |
| **Stop / Finish Reason** | `tool_use` (or `end_turn`, `max_tokens`) | `completed` (with `function_call` items) | `tool_calls` (or `stop`, `length`) | `tool_calls` or `stop` |
| **Thinking / Reasoning** | Extended thinking blocks `thinking` & `redacted_thinking` | `instructions` or reasoning tokens in usage | `delta.reasoning_content` (DeepSeek-R1, QwQ) | `reasoning_content` / `thought` |

---

## 3. Client-by-Client Wire Specifications

### A. Claude Code & Anthropic Messages Protocol (`POST /v1/messages`)

#### 1. Tool Declaration (Request)
```json
{
  "model": "claude-3-7-sonnet-20250219",
  "max_tokens": 4096,
  "system": "You are Claude Code, an expert CLI assistant.",
  "messages": [
    {
      "role": "user",
      "content": "List files in the current directory"
    }
  ],
  "tools": [
    {
      "name": "bash",
      "description": "Execute a bash command in the terminal",
      "input_schema": {
        "type": "object",
        "properties": {
          "command": { "type": "string", "description": "The command to run" }
        },
        "required": ["command"]
      }
    }
  ],
  "tool_choice": { "type": "auto" }
}
```

#### 2. Assistant Tool Call (Non-Streaming Response)
```json
{
  "id": "msg_01X9b...",
  "type": "message",
  "role": "assistant",
  "model": "claude-3-7-sonnet-20250219",
  "content": [
    {
      "type": "text",
      "text": "Let me inspect the workspace directory."
    },
    {
      "type": "tool_use",
      "id": "toolu_01A09q90...",
      "name": "bash",
      "input": { "command": "ls -la" }
    }
  ],
  "stop_reason": "tool_use",
  "stop_sequence": null,
  "usage": { "input_tokens": 284, "output_tokens": 48 }
}
```

#### 3. Client Tool Execution Result (Subsequent Turn Request)
```json
{
  "role": "user",
  "content": [
    {
      "type": "tool_result",
      "tool_use_id": "toolu_01A09q90...",
      "content": "total 32\ndrwxr-xr-x  5 user staff  160 Mar 11 10:00 .\n-rw-r--r--  1 user staff 1204 Mar 11 10:00 go.mod",
      "is_error": false
    }
  ]
}
```

#### 4. Streaming SSE Event Sequence (Tool Call)
```http
event: message_start
data: {"type":"message_start","message":{"id":"msg_gw","type":"message","role":"assistant","model":"claude-3-7-sonnet-20250219","content":[],"stop_reason":null,"usage":{"input_tokens":284,"output_tokens":0}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Let me list the files."}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: content_block_start
data: {"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"toolu_01A...","name":"bash","input":{}}}

event: content_block_delta
data: {"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{\"command\": \"ls -la\"}"}}

event: content_block_stop
data: {"type":"content_block_stop","index":1}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"tool_use","stop_sequence":null},"usage":{"output_tokens":48}}

event: message_stop
data: {"type":"message_stop"}
```

---

### B. Codex CLI / Responses Protocol (`POST /v1/responses`)

Codex uses OpenAI's stateful Responses API with an incrementing `sequence_number` across all SSE events.

#### 1. Tool Declaration (Request)
```json
{
  "model": "gpt-5-codex",
  "instructions": "You are Codex, an autonomous coding agent.",
  "input": [
    {
      "type": "message",
      "role": "user",
      "content": "Run the tests"
    }
  ],
  "tools": [
    {
      "type": "function",
      "name": "exec_cmd",
      "description": "Run shell command",
      "parameters": {
        "type": "object",
        "properties": { "cmd": { "type": "string" } },
        "required": ["cmd"]
      }
    }
  ]
}
```

#### 2. Streaming SSE Event Sequence (Codex Tool Call)
```http
event: response.created
data: {"type":"response.created","sequence_number":0,"response":{"id":"resp_gw","status":"in_progress"}}

event: response.in_progress
data: {"type":"response.in_progress","sequence_number":1,"response":{"id":"resp_gw","status":"in_progress"}}

event: response.output_item.added
data: {"type":"response.output_item.added","sequence_number":2,"output_index":0,"item":{"type":"function_call","id":"fc_gw_0","call_id":"call_01...","name":"exec_cmd","arguments":""}}

event: response.function_call_arguments.delta
data: {"type":"response.function_call_arguments.delta","sequence_number":3,"item_id":"fc_gw_0","output_index":0,"delta":"{\"cmd\": \"go test ./...\"}"}

event: response.function_call_arguments.done
data: {"type":"response.function_call_arguments.done","sequence_number":4,"item_id":"fc_gw_0","output_index":0,"arguments":"{\"cmd\": \"go test ./...\"}"}

event: response.output_item.done
data: {"type":"response.output_item.done","sequence_number":5,"output_index":0,"item":{"type":"function_call","id":"fc_gw_0","status":"completed","call_id":"call_01...","name":"exec_cmd","arguments":"{\"cmd\": \"go test ./...\"}"}}

event: response.completed
data: {"type":"response.completed","sequence_number":6,"response":{"id":"resp_gw","status":"completed","output":[{"type":"function_call","call_id":"call_01...","name":"exec_cmd","arguments":"{\"cmd\": \"go test ./...\"}"}],"usage":{"total_tokens":120}}}
```

#### 3. Client Tool Result Input (Subsequent Turn)
```json
{
  "type": "function_call_output",
  "call_id": "call_01...",
  "output": "PASS\nok  github.com/prasanga/ai-gateway/pkg/errors 0.012s"
}
```

---

### C. Cursor / Cline / Roo Code / OpenAI SDK (`POST /v1/chat/completions`)

#### 1. Tool Declaration & Multi-Turn Message Array
```json
{
  "model": "deepseek-v3",
  "messages": [
    { "role": "system", "content": "You are Cursor AI." },
    { "role": "user", "content": "Read the config file." },
    {
      "role": "assistant",
      "content": null,
      "tool_calls": [
        {
          "id": "call_abc123",
          "type": "function",
          "function": { "name": "read_file", "arguments": "{\"path\":\"config.json\"}" }
        }
      ]
    },
    {
      "role": "tool",
      "tool_call_id": "call_abc123",
      "content": "{\"port\": 8080, \"env\": \"production\"}"
    }
  ],
  "tools": [
    {
      "type": "function",
      "function": {
        "name": "read_file",
        "description": "Reads file contents",
        "parameters": {
          "type": "object",
          "properties": { "path": { "type": "string" } },
          "required": ["path"]
        }
      }
    }
  ]
}
```

#### 2. Streaming SSE Event Sequence (`chat.completion.chunk`)
```http
data: {"id":"chatcmpl-gw","object":"chat.completion.chunk","created":1741670000,"model":"deepseek-v3","choices":[{"index":0,"delta":{"role":"assistant","content":""},"finish_reason":null}]}

data: {"id":"chatcmpl-gw","object":"chat.completion.chunk","created":1741670000,"model":"deepseek-v3","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_abc123","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"config.json\"}"}}]},"finish_reason":null}]}

data: {"id":"chatcmpl-gw","object":"chat.completion.chunk","created":1741670000,"model":"deepseek-v3","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":150,"completion_tokens":22,"total_tokens":172}}

data: [DONE]
```

---

## 4. Error Handling & Low-Balance Compatibility

When a user has low/zero credits, an expired token, or exceeds spend caps, each AI client requires its specific error format to render actionable UI prompts instead of crashing or showing raw JSON parse failures.

### Error Mapping Rules

| Error Scenario | HTTP Status | Gateway Code | Anthropic Wire Format (`/v1/messages`) | OpenAI Wire Format (`/v1/chat/completions`) | Codex Responses (`/v1/responses`) |
|---|---|---|---|---|---|
| **Insufficient Credits (Balance $\le$ 0)** | `402 Payment Required` | `insufficient_funds` | `{"type":"error","error":{"type":"billing_error","message":"Your credit balance is too low..."}}` | `{"error":{"message":"Your credit balance is too low...","type":"insufficient_quota","param":null,"code":"insufficient_funds"}}` | `402` with OpenAI error payload |
| **Spend Window Cap Exceeded** | `429 Too Many Requests` | `usage_limit_reached` | `{"type":"error","error":{"type":"rate_limit_error","message":"Your 5-hour usage limit has been reached..."}}` | `{"error":{"message":"Your 5-hour usage limit has been reached...","type":"rate_limit_error","param":null,"code":"usage_limit_reached"}}` | `429` with rate limit payload |
| **Invalid API Key** | `401 Unauthorized` | `unauthorized` | `{"type":"error","error":{"type":"authentication_error","message":"Invalid or revoked API key"}}` | `{"error":{"message":"Invalid or revoked API key","type":"invalid_request_error","param":null,"code":"invalid_api_key"}}` | `401` with auth payload |
| **Model Disabled / Unavailable** | `503 Service Unavailable` | `provider_error` | `{"type":"error","error":{"type":"api_error","message":"Model is temporarily unavailable"}}` | `{"error":{"message":"Model is temporarily unavailable","type":"server_error","param":null,"code":"provider_unavailable"}}` | `503` with server error payload |
| **Mid-Stream Provider Disconnect** | `200 OK` (SSE ongoing) | `stream_interrupted` | Emits non-normal `message_delta` `stop_reason: "max_tokens"` and closes cleanly | Emits final chunk `finish_reason: "length"` + `data: [DONE]` | Emits `response.failed` or `response.output_item.done` with status `incomplete` |

---

## 5. Current Implementation vs. Identified Gaps

### Current Gateway Strengths
- **Protocol Normalization**: `toProviderMessages()` and `toProviderTools()` in `internal/api/v1/messages/content.go` seamlessly bridge Anthropic content blocks to provider `ChatRequest`.
- **Codex Responses Engine**: Full bi-directional conversion of `function_call` / `function_call_output` in `responses.go` and `responses_stream.go`.
- **Fail-Closed Safety**: Pre-flight wallet balance checks and spend limit enforcement in `chat.go` prevent unpaid upstream API calls.
- **Singleflight & Response Caching**: Dedupes identical concurrent non-streaming requests.

### Identified Gaps & High-Power Upgrades

1. **Reasoning / Thinking Token Streaming**:
   - *Claude 3.7 Sonnet* supports extended thinking (`type: "thinking"` content block with `thinking_delta` SSE events).
   - *DeepSeek R1 / Kimi K2* emit `reasoning_content` deltas in OpenAI format.
   - *Upgrade*: Normalize `ReasoningContent` / `Thinking` across `provider.ChatEvent` and stream native thinking blocks for Claude Code and `reasoning_content` for Cursor.

2. **Incremental Tool Argument Streaming**:
   - When an upstream provider emits partial tool JSON fragments over multiple chunks, the gateway currently buffers or forwards the single item.
   - *Upgrade*: Forward `input_json_delta` (Anthropic) and `function_call_arguments.delta` (Codex) chunk-by-chunk for faster interactive latency.

3. **Tool Result `is_error` Flag Mapping**:
   - Claude Code sends `{type: "tool_result", is_error: true, content: "command not found"}`.
   - *Upgrade*: Preserve the `IsError` flag through `provider.Message` so downstream reasoning models recognize tool failures explicitly.

4. **Prompt Caching Metadata in Stream Usage**:
   - Providers (Anthropic, DeepSeek) return `cache_read_input_tokens` / `cache_creation_input_tokens`.
   - *Upgrade*: Include `cache_creation_input_tokens` and `cache_read_input_tokens` in final Anthropic `message_delta` usage and OpenAI `prompt_tokens_details.cached_tokens`.

---

## 6. Implementation Action Plan

### Step 1: Enhanced Wire Error Formatting
- Update `internal/api/v1/messages/anthropic.go` and `openai.go` to ensure error responses precisely follow SDK expectations:
  - Anthropic: map `insufficient_funds` $\rightarrow$ `billing_error`, `usage_limit_reached` $\rightarrow$ `rate_limit_error`.
  - OpenAI: include standard fields `{"error": {"message": ..., "type": ..., "param": null, "code": ...}}`.

### Step 2: Reasoning & Extended Thinking Pipeline
- Add `Thinking` string / `ReasoningContent` to `provider.ChatResponse` and `provider.ChatEvent`.
- Stream `thinking` content blocks in `writeAnthropicStream` for models supporting thinking.
- Stream `delta.reasoning_content` in `writeOpenAIStream` for reasoning models.

### Step 3: Tool Result `is_error` & Multi-Part Result Handling
- Extend `provider.Message` with `IsError bool` and `ToolCallID string`.
- Pass tool error flags to OpenAI adapters using standard system cues or native error envelopes.

### Step 4: Verification & Test Suite
- Add end-to-end integration tests for:
  - Claude Code tool calling turn $\rightarrow$ tool result $\rightarrow$ final answer.
  - Codex `/v1/responses` streaming function call $\rightarrow$ function call output.
  - Cursor `/v1/chat/completions` multi-tool streaming.
  - Insufficient funds (HTTP 402) simulation across all three protocols.
