# Adding an AI Provider

How to add a new LLM provider to the gateway, end to end: code wiring, catalog
seeding, verification, and the traps that have actually bitten us. Follow the
steps in order — each one is verifiable before you move on.

Two kinds of provider exist:

| Kind | When | Work required |
|---|---|---|
| **OpenAI-compatible** (99% of cases) | Provider exposes `POST /v1/chat/completions` with `Authorization: Bearer` | **One line of config** + a data migration. No new Go code. |
| **Native SDK** | Provider has its own wire format (e.g. Anthropic Messages API) | New adapter package implementing `provider.Provider`. |

Most providers — DeepSeek, Kimi, Qwen, Groq, GLM, MiniMax, Comet, OpenRouter,
OpenCode Zen — are OpenAI-compatible and need **no Go code at all**. Start by
assuming yours is too, and prove it with step 0.

---

## 0. Prove the API works before writing anything

Never seed a model you haven't called. Model IDs get deprecated and renamed
constantly, and a wrong ID fails at request time, not at boot.

```bash
# 1. Does it list models?
curl -s "https://api.example.com/v1/models" \
  -H "Authorization: Bearer $YOUR_KEY" | head -c 400

# 2. Does a chat completion work? (This exact shape is what the adapter sends.)
curl -s -X POST "https://api.example.com/v1/chat/completions" \
  -H "Authorization: Bearer $YOUR_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"their-model-id","messages":[{"role":"user","content":"hi"}],"max_tokens":10}'
```

Record for each model you plan to seed:

- **exact model ID** (the string the provider accepts on the wire)
- **input / output price** per 1M tokens
- **cached-input price**, if any (this becomes margin — see step 3)
- **context window**, and whether it supports tools / images / reasoning
- **rate limits** (critical — see the Groq trap below)

If step 2 fails, the provider is not OpenAI-compatible; jump to
[section 7](#7-native-sdk-providers).

---

## 1. Register the provider (one line)

`internal/config/config.go` → `openProviderDefaults`:

```go
var openProviderDefaults = []struct {
	slug            string
	defaultBaseURL  string
	completionsPath string
	keyEnv          string
}{
	{"deepseek", "https://api.deepseek.com", "", ""},
	{"llama", "https://api.groq.com/openai", "", "GROQ_API_KEY"},
	{"glm", "https://open.bigmodel.cn", "/api/paas/v4/chat/completions", ""},
	{"openrouter", "https://openrouter.ai/api", "", ""},
	// your provider here
}
```

| Field | Meaning |
|---|---|
| `slug` | Registry + catalog key. Must match the `providers.slug` you seed in step 3. |
| `defaultBaseURL` | Host **root**, no `/v1`. The adapter appends `completionsPath`. |
| `completionsPath` | Leave `""` for the standard `/v1/chat/completions`. Only set it for non-standard hosts (GLM uses `/api/paas/v4/chat/completions`). |
| `keyEnv` | Leave `""` to derive `{SLUG}_API_KEY`. **Set it whenever the env var name differs from the slug.** |

Then add the key to `.env` (real value) and `.env.example` (blank placeholder):

```bash
# .env.example — placeholder only, never a real key
EXAMPLE_API_KEY=

# .env — the real key (gitignored)
EXAMPLE_API_KEY=sk-...
```

A provider with an empty key is simply skipped at boot — it stays dormant, no
error. That is how `anthropic`, `qwen`, `gemini` and `grok` sit in the catalog
today without keys.

### ⚠️ Trap #1: the env-var name mismatch

This has broken **three** providers so far. `loadOpenProviders` derives the env
var from the slug by upper-casing it:

```go
keyEnv := d.keyEnv
if keyEnv == "" {
    keyEnv = strings.ToUpper(d.slug) + "_API_KEY"   // "opencodezen" -> OPENCODEZEN_API_KEY
}
```

So the derived name has **no extra underscores**. Real cases:

| Slug | Derived env var | If your `.env` says… | Result |
|---|---|---|---|
| `llama` | `LLAMA_API_KEY` | `GROQ_API_KEY` | ❌ never registered → fixed with `keyEnv: "GROQ_API_KEY"` |
| `opencodezen` | `OPENCODEZEN_API_KEY` | `OPENCODE_ZEN_API_KEY` | ❌ never registered |

Fix either by renaming the `.env` var to the derived name, **or** by setting
`keyEnv` explicitly. Prefer `keyEnv` when the vendor's conventional name differs
(e.g. Groq hosts the `llama` slug, so `keyEnv: "GROQ_API_KEY"` is clearer).

**Always verify registration** (step 5) rather than assuming.

---

## 2. Decide `is_open` — this controls auto-routing

`providers.is_open` decides whether the provider joins the **free-tier auto
pool** (`model="auto"` for price-0 plans):

- **`is_open = true`** — joins the auto pool. Use for cheap, high-limit
  providers you're happy to route blind traffic to.
- **`is_open = false`** — excluded from the auto pool. Still reachable by
  **explicit model slug** and via **plan assignment**. Use when rate limits are
  tight or the models are premium.

Choose `false` if the provider has shared/low rate limits. OpenRouter's free
models cap around 20 req/min, so blind auto traffic would 429 them; they're
`is_open=false` and exposed through plan assignment instead.

> An explicit **plan assignment always wins over `is_open`**. A model granted to
> a plan is routable even from a closed provider — see `Store.PlanModelRoutes`
> and `Deps.PlanAllowedChain`. So `is_open=false` never blocks a model you
> deliberately granted.

---

## 3. Seed the catalog (migration)

Pick the next free number in `internal/migrate/migrations/` — check with
`ls internal/migrate/migrations/ | tail -3`, since numbers must be unique and
are applied in order. Migrations are **embedded at build time**
(`//go:embed migrations/*.sql`), so you must rebuild the binary before a new
migration is visible (Trap #3).

Every seed must be **idempotent** (`ON CONFLICT DO NOTHING` / `WHERE NOT EXISTS`)
and have a working `-- +goose Down`.

```sql
-- +goose Up
-- 000048_example_provider (up)
-- Example: an OpenAI-compatible provider. Costs are credits per 1,000,000 tokens
-- (1 credit = 1 USD). Model ids verified live before seeding.

INSERT INTO providers (slug, display_name, priority, enabled, is_open)
VALUES ('example', 'Example AI', 120, true, false)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO models (provider_id, slug, display_name, upstream_model_id,
                    supports_stream, supports_tools, supports_images,
                    supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.upstream, v.stream, v.tools, v.images,
       v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('example-fast', 'Example Fast', 'vendor/example-fast-v2', true, true, false, false, false, 131072),
    ('example-pro',  'Example Pro',  'vendor/example-pro-v2',  true, true, true,  true,  false, 262144)
) AS v(slug, display_name, upstream, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = 'example'
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost,
                           cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, 0, 0
FROM (VALUES
    ('example-fast', 0.075, 0.30, 0.0375),   -- cached input at 50% off
    ('example-pro',  0.60,  3.00, 0.0)       -- no cache discount offered
) AS v(slug, input_cost, output_cost, cache_read)
JOIN models m ON m.slug = v.slug
JOIN providers p ON p.id = m.provider_id AND p.slug = 'example'
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000048_example_provider (down)
DELETE FROM model_pricing pr USING models m, providers p
 WHERE pr.model_id = m.id AND m.provider_id = p.id AND p.slug = 'example';
DELETE FROM models m USING providers p
 WHERE m.provider_id = p.id AND p.slug = 'example';
DELETE FROM providers WHERE slug = 'example';
```

### `upstream_model_id` — the #1 seeding bug

`models.slug` is what **your users** request. `upstream_model_id` is what gets
sent **on the wire**. Set it whenever they differ; `NULL` means "same as slug".

Real failure: `llama-3.3-70b` was seeded with `upstream_model_id = NULL`, but
Groq's real ID is `llama-3.3-70b-versatile`. Health checks passed (they only ping
`/v1/models`) while **every chat call failed** with `model_not_found`. Verify
with step 0, and prefer a short public slug + explicit upstream ID.

### `cache_read_cost` is your margin

The user is always charged the **full input rate**; `cache_read_cost` only lowers
**our** recorded cost, so the spread becomes profit (`billing.go`, the
`discountEligible` branch).

- Provider offers a cached-input discount → set `cache_read_cost` to their cached
  rate (e.g. half of input for a 50% discount).
- Provider offers no discount → leave it `0`, and no discount is applied.

Set this **only** if the provider genuinely returns cached-token counts
(`prompt_tokens_details.cached_tokens`), otherwise you'd under-record cost.

### Pricing units

`input_cost` / `output_cost` are **credits per 1,000,000 tokens**, and
1 credit = 1 USD. Copy the vendor's per-1M USD price directly. Free models get
`0` — infinite margin, ideal for the free plan tier.

---

## 4. Apply the migration

```bash
cd backend
go build -o gateway ./cmd/gateway     # REQUIRED: migrations are embedded
set -a && . ./.env && set +a
./gateway migrate up
./gateway migrate status | tail -3    # confirm yours is "applied"
```

### ⚠️ Trap #3: stale binary hides your migration

`migrate up` reporting **"up to date"** while your migration is clearly missing
means you ran an **old binary**. Migrations are compiled in via `//go:embed`.
Always `go build -o gateway ./cmd/gateway` first.

---

## 5. Verify registration and health

```bash
# Restart so the new config + migration are live
set -a && . ./.env && set +a && ./gateway &

# Is the adapter registered? (This catches Trap #1.)
curl -s localhost:8080/api/v1/health | python3 -m json.tool
```

Your slug **must** appear in `providers`. If it doesn't, the API key wasn't
found — recheck the env var name (Trap #1).

Then run the real health probe, which pings each provider's models endpoint:

```bash
curl -s -X POST localhost:8080/api/v1/admin/providers/sync \
  -H "Authorization: Bearer $ADMIN_JWT" | python3 -m json.tool
```

| Status | Meaning |
|---|---|
| `healthy` | Registered and the ping succeeded. |
| `degraded` | Registered but the ping failed — bad key, wrong base URL, or slow host. |
| `unhealthy` | No adapter registered (missing/blank key). |

The admin UI **Providers → Sync Providers** button does the same thing.

> `Ping` derives the models URL from `completionsPath`, so a non-standard host is
> probed correctly (GLM's `/api/paas/v4/models` rather than `/v1/models`).

---

## 6. Test real inference through the gateway

Health only proves reachability. Prove **generation** works and bills correctly.

```bash
B=http://localhost:8080/api/v1
# Create a user, give balance, mint a key
EMAIL="ptest+$(date +%s)@test.local"
REG=$(curl -s -X POST $B/auth/register -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"password123\"}")
U=$(echo "$REG" | python3 -c "import sys,json;print(json.load(sys.stdin)['user']['id'])")
TK=$(echo "$REG" | python3 -c "import sys,json;print(json.load(sys.stdin)['access_token'])")
psql "$DATABASE_URL" -c "UPDATE wallets SET balance=10 WHERE user_id='$U';"
KEY=$(curl -s -X POST $B/api-keys -H "Authorization: Bearer $TK" \
  -H 'Content-Type: application/json' -d '{"name":"t"}' \
  | python3 -c "import sys,json;print(json.load(sys.stdin)['plain'])")

# Call each seeded model
curl -s -X POST $B/messages -H "x-api-key: $KEY" -H 'Content-Type: application/json' \
  -d '{"model":"example-fast","messages":[{"role":"user","content":"say hi"}],"max_tokens":20}'
```

Check the **`model`** field in the response. If it differs from what you
requested, the request was **downgraded** — the caller's plan doesn't include
your model, or its provider had no adapter. That is correct behaviour, not a bug.

Confirm billing recorded a profit:

```sql
SELECT m.slug, p.slug AS provider, u.prompt_tokens, u.completion_tokens,
       u.estimated_cost AS our_cost, u.credits_charged AS user_paid,
       u.credits_charged - u.estimated_cost AS profit, u.request_status
  FROM usage_logs u
  JOIN models m ON m.id = u.model_id
  JOIN providers p ON p.id = u.provider_id
 WHERE p.slug = 'example'
 ORDER BY u.created_at DESC LIMIT 5;
```

`provider` must be your slug and `profit` must be > 0.

### Benchmark latency (recommended)

Free/shared tiers can be slow and spiky. Measure with a **unique prompt per
run**, or the response cache will return in ~0.5s and flatter your numbers:

```bash
for i in 1 2 3 4 5; do
  s=$(date +%s.%N)
  curl -s -o /dev/null -X POST $B/messages -H "x-api-key: $KEY" \
    -H 'Content-Type: application/json' \
    -d "{\"model\":\"example-fast\",\"messages\":[{\"role\":\"user\",\"content\":\"Describe Go. nonce=$(date +%s%N)\"}],\"max_tokens\":64}"
  echo "run $i: $(echo "$(date +%s.%N) - $s" | bc)s"
done
```

Median matters more than min; watch the **max** for tail latency. Disable any
model that can't complete reliably — a model that always fails still burns
failover latency on every request.

---

## 7. Native SDK providers

Only if step 0 proved the provider is **not** OpenAI-compatible. Create
`internal/provider/<name>/<name>.go` implementing:

```go
type Provider interface {
	Name() string                                                        // stable slug
	CreateMessage(ctx context.Context, req ChatRequest) (ChatResponse, error)
	// CreateStream opens a live SSE stream. It is REQUIRED: every handler
	// (Claude Code /v1/messages, Cursor /v1/chat/completions, Codex
	// /v1/responses, /api/v1/messages) routes stream=true requests through it.
	CreateStream(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error)
}

// Optional but recommended — enables real health status.
type Pinger interface {
	Ping(ctx context.Context) error
}
```

Requirements:

- Translate `provider.ChatRequest` → the vendor wire format and back.
- `CreateStream` is **mandatory**, not optional. Implement it by looping over the
  vendor's SSE frames and emitting one `StreamEvent{Text: ...}` per text delta,
  accumulating partial `Reasoning` and tool `Argument` fragments across frames
  (match the shape in `internal/provider/openai/openai.go` and the Anthropic
  adapter in `internal/provider/anthropic/anthropic.go`). Terminate with a single
  `StreamEvent{Done: true, FinishReason: ..., Usage: ...}` after the vendor's
  terminal frame, then close the channel. Honor `ctx` cancellation — abort the
  stream when it fires. A provider registered without `CreateStream` will **fail
  to compile** against this interface, which is the intended compile-time guard.
- Populate `Usage` fully — both in `CreateMessage` **and** in the terminal
  `Done` event of `CreateStream`: `PromptTokens`, `CompletionTokens`,
  `TotalTokens`, and `CacheReadTokens` when the vendor reports cached tokens
  (billing depends on it). The streamed final usage is what bills the user, so a
  missing field here **undercounts revenue**.
- Cap the response body with `io.LimitReader` — never buffer unbounded.
- Use `pkg/retry.NewClient` for retries plus `httpx.PooledTransport`.
- Build the request with **`pkg/retry.NewRequest`**, not `http.NewRequestWithContext`.

  ```go
  httpReq, err := retry.NewRequest(ctx, http.MethodPost, c.baseURL+c.completionsPath, body)
  ```

  `http.NewRequestWithContext` hides a plain reader behind a wrapper the retry layer
  cannot seek, so it re-reads the whole body into a second buffer. On a 512 KB request
  (a normal Claude Code turn: big system prompt plus tool schemas) that is 136µs and
  1 MB per call versus 354ns and 608 B. `NewRequest` also sets `ContentLength`
  explicitly, which `http.NewRequest` only infers for its own known types — get it
  wrong and the request silently switches to chunked transfer encoding.
- Preserve tool-call identity. Copy `ID`, `Name`, and `Arguments` verbatim into
  `provider.ToolCall`; do not synthesize or rewrite them here. Normalization is the
  response encoder's job (`toolCallID`/`toolArgs` in `internal/api/v1/messages/sse.go`)
  so one fix covers all four wire formats.
- Wrap errors as `fmt.Errorf("<slug>: doing x: %w", err)`. Never surface raw upstream
  error text to the caller — agent CLIs render it as a tool failure.

Register it in `cmd/gateway/main.go` next to the others:

```go
if cfg.ExampleAPIKey != "" {
	reg.Register(example.New(cfg.ExampleAPIKey, cfg.ExampleBaseURL))
}
```

Add the config fields in `internal/config/config.go` (struct + `Load()`), then
follow steps 3–6 unchanged. Use `internal/provider/anthropic/anthropic.go` as
the reference.

---

## 8. Expose models to users (plans)

A seeded, healthy model still needs to be reachable by a plan:

- **Unrestricted plan** (no `plan_models` rows) → all models allowed, including
  anything you add later. This is how `max` works.
- **Restricted plan** → only its assigned models. Assign via **Admin → Plans →
  Models**, or `PUT /api/v1/admin/plans/{id}/models` with `{"model_ids":[...]}`.

A user requesting a model outside their plan is **transparently downgraded** to
their plan's cheapest allowed model (never a 403), so they always get an answer.

---

## 9. Checklist

- [ ] Model IDs + prices verified with live `curl` (step 0)
- [ ] `openProviderDefaults` entry added; `keyEnv` set if the name differs
- [ ] Key in `.env`; **blank** placeholder in `.env.example`
- [ ] `is_open` chosen deliberately (rate limits considered)
- [ ] Migration is idempotent, has a working `Down`, uses the next free number
- [ ] `upstream_model_id` set wherever slug ≠ wire name
- [ ] `cache_read_cost` set only if the provider truly discounts cached input
- [ ] Binary rebuilt, migration applied, `migrate status` shows `applied`
- [ ] Slug appears in `/api/v1/health` **providers**
- [ ] `providers/sync` reports `healthy`
- [ ] Real inference returns 200 and serves the **requested** model
- [ ] `usage_logs` shows correct provider and `profit > 0`
- [ ] Latency benchmarked; unreliable models disabled
- [ ] `CreateStream` implemented (native providers) with **full** final `Usage` in the `Done` event
- [ ] All four wire formats verified **streaming and not**: SSE deltas live, `[DONE]` terminal, billing settles once (steps 6, 7, 11)
- [ ] Tool calls verified on all four wire formats, streaming and not (step 11)
- [ ] `go build ./... && go vet ./... && make test` all clean

---

## 10. Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| Slug missing from `/health` | API key env name mismatch (Trap #1) | Rename the `.env` var or set `keyEnv` |
| `migrate up` says "up to date", migration missing | Stale binary (Trap #3) | `go build -o gateway ./cmd/gateway` first |
| Health `healthy`, chat fails `model_not_found` | Wrong `upstream_model_id` | Set the exact wire ID from step 0 |
| Health `degraded` | Ping failed: bad key, wrong base URL, or slow host | Re-run step 0's `curl`; check `defaultBaseURL` has no `/v1` |
| Response `model` ≠ requested | Plan downgrade (model not in caller's plan) | Assign it to the plan, or use an unrestricted plan |
| `503 no model in your plan` | Every model in the plan is unroutable (no adapter) | Check the provider registered; verify the key |
| `413 request too large` | Provider's TPM limit below the request size | Don't seed it for coding clients, or raise the tier |
| `429` on free models | Shared free-tier rate limit | Set `is_open=false` so auto traffic can't stampede it |
| Model always fails over | Model is rate-limited or retired upstream | Disable it in the catalog (`models.enabled = false`) |
| Agent reports "tool use failed" | Upstream returned a blank tool `id` or non-JSON `arguments` | The encoder normalizes both; if you wrote an adapter, confirm it copies `ID`/`Arguments` verbatim (step 7) |
| `400` when the agent declares no tools | `tool_choice` sent without `tools` | The adapter must drop `tool_choice` when the tool list is empty |
| Streaming terminals/deadlocks, or billing shows 0 output tokens | `CreateStream` missing, or the `Done` event omits the full final `Usage` | Implement `CreateStream` and pass **all** of `PromptTokens`/`CompletionTokens`/`TotalTokens`/`CacheReadTokens` in the terminal event; drain the channel to EOF, then settle exactly once (see `chat.ProcessStream`) |

---

## 11. Verify tool compatibility

A provider is only "done" when every agent CLI can call tools through it. Boot the
live harness (no real DB, no real provider) and exercise all four wire formats:

```bash
GW_LIVE=1 go test ./test/live -run TestServeLive -timeout 120m   # 127.0.0.1:8099
```

Force the two cases agents cannot recover from on their own:

```bash
GW_LIVE=1 GW_TOOLS=1 GW_TOOL_ID= GW_TOOL_ARGS=          go test ./test/live -run TestServeLive  # blank id, empty args
GW_LIVE=1 GW_TOOLS=1 GW_TOOL_ID=call_abc GW_TOOL_ARGS='{' go test ./test/live -run TestServeLive  # malformed args
```

For each of `/v1/messages`, `/v1/chat/completions`, `/v1/responses`, and
`/api/v1/messages`, streaming and not, assert: HTTP 200 with a **non-empty** body, a
present tool-call `id`, and `arguments` that parse as JSON. A blank `id` breaks
`tool_result` correlation on the next turn, and invalid `arguments` surface to the user
as a tool failure. Also check all four `tool_choice` values (`auto`, `any`/`required`,
a named tool, `none`) plus `tool_choice` with no `tools`.

---

## Related

- `internal/config/config.go` — provider pool + env loading
- `internal/provider/openai/openai.go` — the shared OpenAI-compatible adapter
- `internal/provider/registry/registry.go` — slug → adapter lookup
- `internal/api/v1/core/health.go` — `SyncProviderHealth`
- `internal/api/v1/chat/` — routing (`chat.go`), model resolution (`route.go`), billing (`billing.go`)
- `internal/api/v1/messages/sse.go` — `toolCallID`/`toolArgs`, the shared tool normalizers
- [business/costs.md](../../business/costs.md) · [business/profit.md](../../business/profit.md) — pricing and margin model
- [../../README.md](../../README.md) — system map: folder layout, request flow, skills index
