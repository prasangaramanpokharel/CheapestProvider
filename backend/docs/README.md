# AI Gateway — system map

Start here. This page is written to be read **top to bottom by an AI agent** with no
prior context: it maps every folder, names every module, and traces a request end to
end. Once you know which area you are touching, jump to the linked skill or doc.

The gateway is a **multi-tenant reseller of LLM inference**. Users buy credits, get an
API key, and point any agent CLI (Claude Code, Codex, Kimi, Cline, Cursor) at it. The
gateway authenticates, picks a model, calls the cheapest capable upstream provider,
bills `provider_cost × margin`, and translates the reply back into whichever wire
format the client speaks.

- Module: `github.com/prasanga/ai-gateway` · Go 1.26 · stdlib `net/http`, no framework
- Store: PostgreSQL 18 (Neon) via `pgxpool` — **never** `database/sql`
- Cache/queue: Upstash Redis; in-process worker pool (no broker)
- Public API: `/api/v1` (native) plus `/v1` (vendor wire-compat)

---

## 1. Folder map

```
backend/
├── cmd/gateway/main.go        entrypoint: config → logger → db → redis → registry
│                              → workers → router → http.Server (graceful shutdown).
│                              Also `gateway migrate [up|down|status]`, which applies
│                              the embedded schema and exits.
├── internal/                  private to this binary
│   ├── api/v1/                the HTTP surface — one subpackage per resource
│   │   ├── server.go          builds the mux, the 4 registration planes, middleware
│   │   ├── store.go           registerRoutes(): every module's Register() call
│   │   ├── core/              Router + Deps (what every handler receives)
│   │   ├── messages/          THE DATA PLANE. All 4 wire formats live here.
│   │   ├── chat/              model resolution, provider failover, billing
│   │   ├── auth/ apikeys/     credentials
│   │   ├── wallet/ payments/ creditpackages/ redeem/ referrals/   money
│   │   ├── usage/ logs/ dashboard/ plans/                          reporting
│   │   ├── admin/             control plane (JWT + admin role)
│   │   ├── health/            probes + provider health sync
│   │   ├── support/ webhooks/
│   ├── provider/              upstream adapters (see §4)
│   │   ├── provider.go        the Provider interface + ChatRequest/ChatResponse
│   │   ├── openai/            OpenAI-compatible adapter — backs the whole open pool
│   │   ├── anthropic/         native Anthropic adapter
│   │   └── registry/          slug → adapter lookup
│   ├── store/                 the ONLY package containing SQL
│   ├── migrate/migrations/    goose SQL, //go:embed'd into the binary
│   ├── config/                env loading + the open-provider pool table
│   ├── middleware/            RequireJWT, RequireAPIKey, RequireRole, CORS,
│   │                          RequestID, Logger, Recover
│   ├── cache/ queue/ worker/  Redis client; job pool; scheduled jobs
│   ├── pipeline/              vision fallback + vision engine registry
│   ├── database/ models/ payment/ observability/ storage/ usage/
├── pkg/                       generic, reusable; must NOT import internal/
│   ├── retry/                 retrying HTTP client + NewRequest (see §4 trap)
│   ├── httpx/                 PooledTransport (connection reuse)
│   ├── auth/ crypto/          JWT, bcrypt, sha256, random
│   ├── vision/                external vision engine client
│   ├── errors/ response/ validator/ pagination/ ratelimit/ logx/ upstash/ config/
├── test/                      unit/ integration/ benchmark/ live/ helpers/ fixtures/
└── docs/                      you are here
```

Rule of thumb: **`pkg/` is generic and never imports `internal/`.** If a helper knows
about wallets, models, or providers, it belongs in `internal/`.

---

## 2. Request flow (the one thing to understand)

An agent CLI sends a request. Whichever of the four endpoints it hits, everything
converges on one normalized path:

```
  Claude Code            Codex / Cursor         newer OpenAI SDKs      our own SDK
  POST /v1/messages      POST /v1/chat/         POST /v1/responses     POST /api/v1/
                              completions                              messages[/stream]
        │                       │                       │                    │
        └───────────────────────┴───────────┬───────────┴────────────────────┘
                                            ▼
        internal/api/v1/messages/  — decode the vendor wire format,
        {anthropic,openai,responses,native}.go   normalize → provider.ChatRequest
                                            │
                                            ▼
                     middleware.RequireAPIKey  (the Keyed plane)
                                            │
                                            ▼
                     chat.Process   internal/api/v1/chat/chat.go
                       1. resolve the caller's effective plan (once)
                       2. build the model chain:
                            "auto"        → cheapest-first open chain
                            in allowlist  → requested model, then the rest
                            not allowed   → transparent DOWNGRADE (never a 403)
                       3. fail closed: wallet exists and balance > 0
                       4. enforce rolling spend limits (5-hour, 7-day)
                       5. for each model in the chain → chat.attempt(...)
                                            │
                                            ▼
                     chat.attempt   internal/api/v1/chat/route.go
                       resolveModel → providerChain → createMessage
                       (singleflight dedupe; lazy fallbackProvider resolution)
                                            │
                                            ▼
                     provider.Provider.CreateMessage    internal/provider/...
                       translate to the vendor format, POST upstream,
                       translate the reply back to provider.ChatResponse
                                            │
                                            ▼
                     bill / logUsage   internal/api/v1/chat/billing.go
                       cost = provider_cost;  charged = cost × margin
                       debit the wallet, write usage_logs
                       CREDITS ARE CHARGED ONLY AFTER A SUCCESS
                                            │
                                            ▼
        messages/{anthropic,openai,responses,native}.go — encode the response
        in the SAME wire format the client used; messages/sse.go if streaming
```

Two failover layers, easy to confuse:

| Layer | Where | Retries across |
|---|---|---|
| **Model** failover | `chat.Process` loop | the next model in the chain (matters for `auto`) |
| **Provider** failover | `chat.attempt` + `fallbackProvider` | the same model on an aggregator that also hosts it |

Only `provider_error` triggers failover. Client and billing errors are terminal.

---

## 3. The four wire formats

All four live in `internal/api/v1/messages/` and share one normalizer, so a fix
applies everywhere at once. This is what makes every agent CLI work.

| Endpoint | File | Speaks to | Tool shape |
|---|---|---|---|
| `POST /v1/messages` | `anthropic.go` | Claude Code, Cline, Anthropic SDK | `tools[].input_schema`, `tool_use`, `tool_result` |
| `POST /v1/chat/completions` | `openai.go` | Codex, Cursor, Kimi, OpenAI SDK | `tools[].function`, `tool_calls`, `tool_call_id` |
| `POST /v1/responses` | `responses.go`, `responses_stream.go` | newer OpenAI SDKs | `function_call`, `call_id`, `function_call_output` |
| `POST /api/v1/messages[/stream]` | `native.go` | our own clients | Anthropic-shaped |

Shared pieces you must reuse rather than reimplement:

- `content.go` — `textFrom`, `toProviderMessages`: collapse string-or-block content
- `sse.go` — `prepareSSE`, `sseEvent`, `sseData`, `wordChunks`, and the two
  normalizers below

**`toolCallID(id, i)`** synthesizes `call_gw_<i>` when upstream leaves the ID blank.
**`toolArgs(args)`** returns `{}` unless the arguments are a valid JSON object.

Both exist because agents treat a malformed tool call as a hard failure. Skipping
them has already caused three real defects: a 0-byte 200 response on Anthropic
non-stream, a missing `id` that broke `tool_result` correlation, and raw upstream
error text leaking to the client. **Any new response encoder must call both.**

`tool_choice` mapping: Anthropic `any` → `required`, `tool` → the tool name,
`auto`/`none` pass through. Sending `tool_choice` without `tools` is a 400 upstream,
so the adapter drops it.

### Known feature gaps

Accepted with a 200 but currently **not forwarded** upstream: `stop_sequences`,
`top_k`, `top_p` (echoed on `/v1/responses` only), `thinking`, `response_format`,
`parallel_tool_calls`, `reasoning_effort`. Closing these means widening
`provider.ChatRequest`. `POST /v1/messages/count_tokens` is **not mounted** (404).

---

## 4. Adding a provider

Full step-by-step: **[provider/newadd/add.md](provider/newadd/add.md)**.

Short version: most providers are OpenAI-compatible, so you add a row to
`openProviderDefaults` in `internal/config/config.go`, seed a catalog migration, and
write **no Go code**. Only a genuinely non-compatible API needs a new adapter
implementing `provider.Provider` (plus the optional `Pinger` for real health status).

If you do write an adapter, build the upstream request with **`pkg/retry.NewRequest`**,
not `http.NewRequestWithContext`. The latter hides the body behind a wrapper the retry
layer cannot seek, so it re-reads the entire body into a second buffer — 384× slower
on a 512 KB request.

---

## 5. Money

Immutable ledger; `wallets.balance` is a cached projection of the transaction log
(`CHECK balance >= 0`). Pricing is credits per 1M tokens; 1 credit = 1 USD.

- `providerCost` — what we actually spend upstream
- `meteredCost` — what the user pays = `providerCost × margin_multiplier`
- the spread is platform revenue; see [business/costs.md](business/costs.md),
  [business/profit.md](business/profit.md), and
  [business/cache_revenue.md](business/cache_revenue.md) for the cache-hit revenue
  and credit-discount math.

Plans gate model access. **No `plan_models` rows = unrestricted.** A user requesting a
model outside their plan is silently served their plan's cheapest allowed model — the
gateway prefers a downgrade over an error, so agents never see a 403 mid-session.

---

## 6. Skills index — read before editing a domain

`.claude/skills/<name>/skill.md` (repo root) holds this project's actual conventions
per domain. **Read the relevant one instead of re-scanning the codebase.**

| Skill | Read when |
|---|---|
| `architecture` | any cross-cutting change; orientation |
| `go` | writing Go — style, errors, HTTP mux, build/verify |
| `api` | adding or changing an `/api/v1` endpoint |
| `provider` | adding or using an upstream provider |
| `anthropic` | Messages API compatibility |
| `auth`, `neon-auth`, `rbac` | JWT, passwords, API keys, roles |
| `billing` | wallets, ledger, pricing, usage |
| `database`, `postgres`, `migrations` | SQL, pgx, Neon, schema changes |
| `redis`, `cache`, `queue` | caching strategy, background jobs |
| `testing` | tests, helpers, load/bench |
| `security`, `logging` | secrets, authz, input handling, request IDs |
| `oxapay` | crypto credit top-ups |

Convention change → update the matching `skill.md` in the same PR.

---

## 7. Doc index

| Doc | Contents |
|---|---|
| [api/v1/README.md](api/v1/README.md) | endpoint reference index, auth, error envelope |
| [api/v1/messages.md](api/v1/messages.md) | the data plane in detail |
| [clients.md](clients.md) | pointing Claude Code / Codex / Cursor at the gateway |
| [provider/newadd/add.md](provider/newadd/add.md) | **adding a provider — the canonical flow** |
| [business/costs.md](business/costs.md), [business/profit.md](business/profit.md), [business/cache_revenue.md](business/cache_revenue.md) | pricing, margin, and cache-hit revenue model |
| [architecture/architecture.txt](architecture/architecture.txt) | original architecture notes |
| [postman/collection.json](postman/collection.json) | every endpoint, importable |
| `test/README.md` | test layout and how to run each layer |

---

## 8. Verify before you claim done

```bash
go build ./... && go vet ./... && go test ./... 2>&1 | tail -50
```

Wire compatibility is exercised over real HTTP without touching a real database or a
real provider — `test/live` boots the router on `127.0.0.1:8099` against the in-memory
store (`GW_LIVE=1`, plus `GW_TOOLS`/`GW_TOOL_ID`/`GW_TOOL_ARGS` to force the empty and
malformed tool-call cases). `.env` holds **production** Neon and Upstash credentials —
never boot the gateway against it for testing.
