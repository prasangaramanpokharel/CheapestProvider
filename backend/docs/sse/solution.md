# Streaming Fix — Root Cause & Solution

**Project:** IcProvider (`ai-gateway`) — Anthropic-compatible gateway over a cheap model pool.
**Problem:** Streaming works in Kimi Code but **not in Claude Code** through the same gateway.

---

## 1. TL;DR

The gateway does **not actually stream**. Every request is fully buffered upstream, and only
*after* the complete answer arrives does the gateway "replay" it word-by-word over SSE.

- **Claude Code** hits the Anthropic SSE handler and waits for the *sequence* of events
  (`message_start` → … → `message_stop`). With a slow cheap model it renders **nothing for a
  long time**, which reads as "streaming not working".
- **Kimi Code** (or any OpenAI-compatible client) hits the OpenAI handler and still gets a
  final deluge of `data:` frames — its client is more lenient, so it *looks* like it streams.

It is the same buffering for both. The visible difference is client strictness + latency.

The fix is to make the whole path **pull deltas from upstream and forward them live**, not to
reshape the already-buffered answer (which is what the current code does).

---

## 2. Evidence (exact locations)

| # | What | Where |
| --- | --- | --- |
| 1 | `Provider` interface exposes **only** `CreateMessage` — no streaming method | `internal/provider/provider.go:95-100` |
| 2 | `CreateMessage` hard-codes **`Stream: false`** | `internal/provider/openai/openai.go:263` (same for `internal/provider/anthropic`) |
| 3 | Every protocol handler calls the buffered pipeline | `internal/api/v1/messages/anthropic.go:28` and `openai.go:121` → `chat.Process` |
| 4 | `Process` → `attempt` → `createMessage` → `prov.CreateMessage` (**blocks**) | `chat.go:126` → `route.go:197-208` → `provider.go:99` |
| 5 | The "stream" is a **replay of the finished text** | `anthropic.go:138` (`wordChunks`), `openai.go:260`, `responses_stream.go:41` |
| 6 | `stream` only disables caching; it does **not** change provider behavior | `route.go:51` |

`sse.go:21-26` (`wordChunks`) is the smoking gun: splitting *already-complete* text into word
chunks to "simulate" a token stream. True streaming must split as chunks arrive, from the
upstream SSE connection.

---

## 3. Why Kimi Code "works" but Claude Code "doesn't"

**Reality:** neither is truly streaming. The gateway buffers, then replays.

Scenario: cold prompt on a slow cheap model (DeepSeek/Qwen/etc.) → 20–60 s of generation.

- **Claude Code** (Anthropic path): its SDK waits for the `message_delta`/`message_stop` and
  renders the tool UI / first token. Claude Code is particularly strict: it requires a well-formed
  `message_start` upfront and shows a spinner/blank until the first real delta. It does **not**
  tolerate long gaps or out-of-order events. Result: user sees dead air → "streaming broken."
- **Kimi Code** (OpenAI path): OpenAI SDKs are lenient; they accumulate `delta.content` and print
  as frames arrive. Even a clamped-together replay prints fast enough to look like streaming.

**Secondary real bugs that specifically break Claude Code** (independent of buffering):

1. `message_start` is emitted with the initial usage, but later `content_block_start` events and
   the `message_delta` usage **may not match** what Claude Code's SDK validates
   (e.g. `output_tokens` monotonically increasing). A mismatch can make the client abort.
2. Word-chunked deltas can exceed Claude's expected chunk cadence if the provider returns one
   giant block — an SSE frame with an oversized `data:` payload can be dropped/truncated.
3. No buffering/flush discipline: `sseEvent` flushes per event (good), but the *source* is one
   delayed blob, so flush timing means nothing until the blob exists.

---

## 4. The correct fix — make it a real pipeline

### 4.0 Required change to the core contract

Add a streaming method to the `Provider` interface and implement it for each adapter:

```go
// internal/provider/provider.go
type Provider interface {
    Name() string
    CreateMessage(ctx, ChatRequest) (ChatResponse, error)

    // CreateStream pulls deltas from the upstream, transting to ChatStreamDelta.
    // Callers must drain the channel to EOF; ctx cancellation aborts upstream.
    CreateStream(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error)
}

// One normalized delta type every protocol handler consumes.
type StreamEvent struct {
    Text      string   // accumulated or partial text of a content block
    Reasoning string   // thinking tokens (DeepSeek/Kimi reasoning_content)
    ToolCall  *ToolCall // partial? use ToolCallChunk below for true streaming
    Done      bool
    FinishReason string
    Usage     Usage
}
```

### 4.1 Upstream adapters (must actually open an SSE request)

- `internal/provider/openai/openai.go` — set `Stream: true`, then loop over the SSE stream
  reading `choices[0].delta`:
  - `delta.content` → text
  - `delta.reasoning_content` → reasoning (DeepSeek, Kimi thinking)
  - `delta.tool_calls[i].function.arguments` → accumulate into the tool-call frame
  - `choices[0].finish_reason` → when set, emit `Done`
  - `data: [DONE]` → close
- `internal/provider/anthropic/anthropic.go` — loop over events: `content_block_delta` yields
  text/tool args; `message_delta`/`message_stop` finishes.

### 4.2 `chat.Process` must expose two paths

Keep `Process` for buffered (it feeds the response cache). Add `ProcessStream` that:
1. Runs the same **model routing + plan + billing checks** (so auto-routing, spend limits, and
   wallet checks still happen) **before** anything is written,
2. Skips the response cache (streams are never cached),
3. Returns a channel of `StreamEvent` instead of one `ChatResponse`.

Routing/failover does **not** work after the first byte is sent (headers are committed), so
failover on streaming is limited to: pick one provider and stream it; on a *pre-first-event*
failure you may retry the next model; once the first event/flush has been written you cannot
fail over — document that.

### 4.3 Protocol handlers forward live deltas

- **Anthropic** (`writeAnthropicStream`): emit `message_start` (with real `usage.input_tokens`
  if known), `content_block_start(text)`, then **one `content_block_delta` per upstream event**,
  then `content_block_stop`, `message_delta`, `message_stop`. Make `output_tokens` grow
  monotonically (count as deltas arrive).
- **OpenAI** (`writeOpenAIStream`): one `chat.completion.chunk` per delta + `[DONE]`.
- **Responses** (`writeResponsesStream`): `response.output_text.delta` per upstream delta.

Delete the `wordChunks` replay in all three — replaced by the real delta loop.

### 4.4 Streaming + billing/caching

- Billing: reuse the existing `bill`/`billLatency` path but pass **final usage** from the last
  `StreamEvent.Usage`. Keep the detached-context logging.
- Cache: leave disabled for streams (already the case at `route.go:51`).
- Timeouts: enforce `STREAMING_TIMEOUT_SECONDS` via the request `context` (not a blocking call).

---

## 5. Minimal-risk sequencing (do this order)

1. **Provider interface + OpenAI adapter streaming** (largest, self-contained).
2. **Anthropic adapter streaming** (same shape).
3. **`ProcessStream`** in `chat` — reuse routing/billing from `Process`, skip cache.
4. **Rewrite the three `write*Stream` handlers** to consume `StreamEvent`s.
5. **Tests** — add streaming tests using an `httptest` upstream that emits SSE in chunks; assert
   the Anthropic event order and that each delta is forwarded live (check bytes written before
   the upstream finishes, not after).

---

## 6. What to verify after the change

```bash
# stream a slow prompt against the gateway and confirm FIRST byte arrives fast:
curl -N http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $KEY" \
  -d '{"model":"deepseek-chat","max_tokens":200,
       "messages":[{"role":"user","content":"write a 500-word story"}],
       "stream":true}' | while IFS= read -r l; do \
    [[ "$l" == data:* ]] && printf '[%s] %s\n' "$(date +%T)" "${l:5}" | cut -c1-80; \
    [[ "$l" == "data: [DONE]" ]] && break; done
```

- Timestamps should advance **before** the provider returns — i.e. you see tokens arrive over
  several seconds, not one lump.
- Confirm in Claude Code that text types out live and tool calls stream their JSON.
- Confirm Kimi Code still works (regression).

---

## 7. Common gotchas

- **Never** write the HTTP status/headers before routing+billing pass. Once `WriteHeader`/first
  flush happens, failover and error shapes are locked.
- Keep `X-Accel-Buffering: no` and `Cache-Control: no-cache` (already in `prepareSSE`).
- Set a per-connection read deadline on the upstream stream so a stalled provider doesn't hang
  the client's connection.
- Tool-call arguments: forward **incremental** `input_json_delta`/`arguments` deltas rather than
  one final blob, or Claude Code tool-call UX won't feel live.
- Reasoning models (DeepSeek/Kimi): forward `reasoning_content` as its own deltas if you want
  "thinking…" to render live; otherwise drop it but still **emit regular heartbeats/ping** so
  Claude Code doesn't time out the gap.
