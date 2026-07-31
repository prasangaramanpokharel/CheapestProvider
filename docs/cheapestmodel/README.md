# CheapestModel

> One API for every frontier model. The cheapest route, every time.

CheapestModel is a production-grade AI Gateway that provides a single, unified API compatible with the Anthropic Messages API, OpenAI Chat Completions API, and OpenAI Responses API. Point any AI client (Claude Code, Cursor, Cline, OpenCode, etc.) at one Base URL with one API Key — the gateway handles authentication, billing, intelligent routing, caching, failover, and observability behind the scenes.

---

## Table of Contents

- [The Problem](#the-problem)
- [The Solution](#the-solution)
- [How It Works](#how-it-works)
- [Key Features](#key-features)
- [Supported Clients](#supported-clients)
- [Supported Providers & Models](#supported-providers--models)
- [Architecture](#architecture)
- [Business Model](#business-model)
- [Pricing](#pricing)
- [Getting Started](#getting-started)
- [API Reference](#api-reference)
- [Roadmap](#roadmap)
- [Company](#company)

---

## The Problem

Developers building with large language models face a fractured ecosystem:

- Every provider has a **different API** (Anthropic, OpenAI, Google, DeepSeek, etc.)
- Model pricing varies wildly — the cheapest model that can do the job is often **unknown** to the client
- Premium models (GPT-4, Claude) charge **10–50x** more than open-weight alternatives for the same task
- Provider **outages and rate limits** disrupt applications
- Managing **multiple API keys**, billing accounts, and usage dashboards across providers is a maintenance burden
- **Vision, tool calling, and streaming** support differs per model — clients must know which model supports which capability

## The Solution

CheapestModel solves all of this with a **single gateway** that sits between your application and every major AI provider:

```
Your App / AI Client
        │
        ▼
  ┌──────────────────────────────┐
  │       CheapestModel          │
  │  ┌────────────────────────┐  │
  │  │  Unified API (Anthropic) │  │
  │  │  Intelligent Router     │  │
  │  │  Auth + Billing        │  │
  │  │  Cache + Failover      │  │
  │  │  Usage + Analytics     │  │
  │  └────────────────────────┘  │
  └──────────────────────────────┘
        │
        ├──► Anthropic          (Claude Opus, Sonnet, Haiku)
        ├──► OpenAI             (GPT-4o, GPT-4o-mini, o-series)
        ├──► DeepSeek           (DeepSeek V4, R1)
        ├──► Qwen               (Qwen Max, Qwen VL)
        ├──► Gemini             (Gemini 2.5 Pro, Flash)
        ├──► Grok               (Grok-3)
        ├──► Kimi               (Kimi K2)
        ├──► GLM                (GLM-5)
        ├──► Groq/Llama         (Llama 4)
        ├──► MiniMax            (MiniMax T1)
        ├──► CometAPI           (Open-model aggregator)
        ├──► OpenRouter         (Multi-provider fallback)
        └──► OpenCode Zen       (Free-tier open models)
```

**One integration. Every model. Zero configuration changes when switching providers.**

---

## How It Works

### The Request Lifecycle

```
Client (Anthropic SDK / Claude Code / OpenAI SDK / Cursor / etc.)
        │
        │  POST /v1/messages  │  x-api-key: sk-gw-...
        │  { model: "auto" | "claude-sonnet-4" | "gpt-4o-mini", ... }
        ▼
┌──────────────────────────────────────────────────────────┐
│                     CheapestModel                         │
│                                                           │
│  1. Authenticate API key (SHA256 → lookup → check quota)  │
│  2. Resolve plan tier (free or paid)                      │
│  3. Check spend limits (5h + 7d rolling windows)          │
│  4. Build model chain:                                    │
│       "auto"         → cheapest capable model             │
│       "claude-4"     → direct + failover chain            │
│       premium/free   → transparent downgrade warning      │
│  5. Apply vision fallback (text-only models get           │
│     image analysis injected as text)                      │
│  6. Check response cache (SHA256 key → Redis hit)         │
│  7. Call provider (native → fallback aggregator)          │
│  8. Bill wallet (synchronous debit)                       │
│  9. Queue usage log (async, survives disconnect)          │
│ 10. Stream response (SSE, word-level synthetic chunks)    │
│                                                           │
└──────────────────────────────────────────────────────────┘
        │
        ▼
Client receives SSE stream or JSON response
     ✓ All models appear as token-by-token streaming
     ✓ Consistent Anthropic/OpenAI wire format
     ✓ One billing charge per request
```

### Intelligent Routing

When a client sends `"model": "auto"`, the gateway:

1. **Determines eligibile models** based on the user's plan tier (free/open vs paid/premium)
2. **Calculates blended cost** for each model: `(input_cost + output_cost) / 2`
3. **Filters by capability** (supports streaming, tools, images, reasoning as needed)
4. **Sorts by cost** ascending, then provider priority
5. **Returns the cheapest** capable model

When a specific model is requested (e.g., `"claude-sonnet-4-20250514"`), the gateway:

1. Looks up the model in the catalog
2. Checks the user's plan allows it (or transparently downgrades)
3. Maps to the upstream provider's wire name
4. Tries the native provider first, then a fallback aggregator
5. If the model fails, failover to the next cheapest allowed model

### Streaming Architecture

All streaming is **synthetic** — the upstream provider always returns a full, non-streaming response. The gateway then:

1. **Splits the text into word-level chunks** (via regex `\S+\s*`)
2. **Emits one SSE event per chunk** with a flush after each
3. **Every model consistently** appears as token-by-token

This means even models that don't support `stream: true` at the API level (e.g., free-tier open models) still produce a natural streaming experience.

---

## Key Features

### Core Platform

| Feature | Description |
|---|---|
| **Unified API** | Anthropic `/v1/messages`, OpenAI `/v1/chat/completions`, Responses `/v1/responses` — all on one endpoint |
| **Auto Mode** | Send `"model": "auto"` and get the cheapest capable model routed automatically |
| **Token-by-Token Streaming** | Consistent SSE streaming across every model, even non-streaming upstreams |
| **Vision Support** | Automatic image analysis fallback for text-only models — they see descriptions, not pixels |
| **Tool/Function Calling** | Full agentic loop support via tools and tool_choice |
| **Prompt Caching** | Transparent Anthropic-style cache control on supported providers |

### Reliability

| Feature | Description |
|---|---|
| **Automatic Failover** | Native provider fails → falls back to aggregator → falls back to next model in chain |
| **Response Caching** | Redis-backed exact-match cache (SHA256 key) — cache hits cost zero, 100% margin |
| **Provider Health Monitoring** | Pings all providers periodically; excludes unhealthy providers from routes |
| **Rate Limiting** | Per-API-key token-bucket rate limiter |

### Billing & Usage

| Feature | Description |
|---|---|
| **Wallet System** | Pre-paid credit balance (1 credit = $1 USD) |
| **Pay-as-You-Go** | Per-request debit from wallet with transparent cost breakdown |
| **Spend Limits** | Rolling 5-hour and 7-day caps per plan; per-API-key spend limits |
| **Multiple Payment Gateways** | Crypto (OxaPay), Nepali Rupee (Khalti) |
| **Usage Logs** | Full searchable request history with cost, latency, and token counts |
| **Daily Analytics** | Pre-aggregated daily rollups for dashboard and billing |

### Management

| Feature | Description |
|---|---|
| **Dashboard** | Balance, usage, API keys, logs, wallet, billing, plans, support |
| **Admin Panel** | Users, providers, models, plans, pricing, revenue, audit log, RBAC |
| **API Key Management** | Create, rotate, revoke, set spend limits, set expiry |
| **Multi-Tenant** | Team workspaces with role-based access control |
| **Referral Program** | Invite friends → both earn credits on first top-up |

---

## Supported Clients

CheapestModel works with any client that speaks Anthropic Messages API or OpenAI Chat Completions API:

| Client | Wire Format | Configuration |
|---|---|---|
| **Claude Code** | Anthropic `/v1/messages` | Set `ANTHROPIC_BASE_URL` and `ANTHROPIC_API_KEY` |
| **OpenCode** | Anthropic `/v1/messages` | Set base URL and API key |
| **Cursor** | OpenAI `/v1/chat/completions` | Set `OPENAI_BASE_URL` and API key |
| **Cline** | Anthropic `/v1/messages` | Set API provider URL and key |
| **Codex CLI** | OpenAI `/v1/responses` | Set `CODEX_BASE_URL` and API key |
| **Continue** | Anthropic `/v1/messages` | Configure in `config.json` |
| **Aider** | OpenAI `/v1/chat/completions` | Set `--openai-base-url` and `--openai-api-key` |
| **Goose** | Anthropic `/v1/messages` | Set provider to `anthropic` with custom base URL |
| **Kimi Code CLI** | Anthropic `/v1/messages` | Set API base URL and key |
| **Gemini CLI** | Anthropic `/v1/messages` | Set provider override |

All clients configure exactly **two things**: a Base URL and an API Key. Nothing else changes.

---

## Supported Providers & Models

### Direct Providers

| Provider | Models | Integration |
|---|---|---|
| **Anthropic** | Claude Opus 4, Claude Sonnet 4, Claude Haiku 3.5 | Native Go SDK with prompt caching |
| **OpenAI** | GPT-4o, GPT-4o-mini, o3, o4-mini | Chat Completions API via `pkg/retry` HTTP client |
| **DeepSeek** | DeepSeek V4, DeepSeek R1 | OpenAI-compatible `/chat/completions` |
| **Qwen (DashScope)** | Qwen Max, Qwen Turbo, Qwen VL | OpenAI-compatible `/chat/completions` |
| **Gemini** | Gemini 2.5 Pro, Gemini 2.5 Flash | OpenAI-compatible via `google-gemini` adapter |
| **Grok (xAI)** | Grok-3, Grok-3-mini | OpenAI-compatible `/chat/completions` |
| **Kimi (Moonshot)** | Kimi K2, Kimi K2 Flash | OpenAI-compatible `/chat/completions` |
| **GLM (Zhipu)** | GLM-5, GLM-5 Flash | OpenAI-compatible (custom path `/api/paas/v4`) |
| **Groq** | Llama 4, Llama 3.3 | OpenAI-compatible `/chat/completions` |
| **MiniMax** | MiniMax T1, MiniMax T1 Turbo | OpenAI-compatible `/chat/completions` |
| **CometAPI** | Open-model aggregation | Multi-provider fallback aggregator |
| **OpenRouter** | 200+ models | Multi-provider fallback aggregator |
| **OpenCode Zen** | DeepSeek V4 Flash Free, Gemini 3.5 Flash Lite Free, Nemotron 3 Ultra Free, North Mini Code Free, and more | Free-tier open model pool |

### Premium Models (Paid Plans)

- Claude Opus 4, Sonnet 4, Haiku 3.5
- GPT-4o, GPT-4o-mini, o3, o4-mini
- Gemini 2.5 Pro, 2.5 Flash
- Grok-3
- DeepSeek V4, R1
- Qwen Max, Turbo
- Kimi K2
- GLM-5
- MiniMax T1

### Free Models (Free Tier)

- DeepSeek V4 Flash Free
- Gemini 3.5 Flash Lite Free
- Nemotron 3 Ultra Free
- North Mini Code Free
- Big Pickle Free
- Laguna S 2.1 Free
- Ling 3.0 Flash Free
- MiMo V2.5 Free

All models support streaming, tool calling, and agentic workflows. Text-only models get vision capabilities through the automated vision fallback pipeline.

---

## Architecture

### System Overview

```
┌────────────────────────────────────────────────────────────────────┐
│                         Client Layer                                │
│  Claude Code │ Cursor │ Cline │ OpenCode │ Codex │ Continue │ ...  │
└────────────────────────────┬───────────────────────────────────────┘
                             │ HTTPS / SSE
                             ▼
┌────────────────────────────────────────────────────────────────────┐
│                       API Layer (net/http)                          │
│                                                                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐          │
│  │  CORS    │  │ RequestID│  │  Logger  │  │ Recover  │          │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘          │
│                                                                     │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │                      Auth Middleware                          │  │
│  │  Public │ JWT (Dashboard) │ API Key (Data Plane) │ Admin     │  │
│  └──────────────────────────────────────────────────────────────┘  │
│                                                                     │
│  ┌──────────────┐  ┌──────────────────┐  ┌──────────────────┐    │
│  │ /v1/messages │  │ /v1/chat/complet │  │ /v1/responses    │    │
│  │ (Anthropic)  │  │ (OpenAI)          │  │ (OpenAI Codex)   │    │
│  └──────┬───────┘  └────────┬─────────┘  └────────┬─────────┘    │
└─────────┼────────────────────┼────────────────────┼────────────────┘
          │                    │                    │
          ▼                    ▼                    ▼
┌────────────────────────────────────────────────────────────────────┐
│                      Pipeline Layer                                  │
│                                                                     │
│  Plan Resolution → Model Routing → Vision Fallback → Cache Check    │
│                                                                     │
│  ┌────────────────────────────────────────────────────────────────┐ │
│  │                    Provider Chain                                │ │
│  │  [Native Provider] → [Fallback Aggregator] → [Next Model]       │ │
│  └────────────────────────────────────────────────────────────────┘ │
│                                                                     │
│  Billing → Usage Log (async) → SSE Response                        │
└────────────────────────────────────────────────────────────────────┘
                             │
                             ▼
┌────────────────────────────────────────────────────────────────────┐
│                  Provider Adapters                                   │
│                                                                     │
│  ┌────────┐  ┌────────┐  ┌──────────┐  ┌────────┐  ┌─────────┐   │
│  │Anthropic│  │ OpenAI │  │ DeepSeek │  │  Qwen  │  │  Kimi   │...│
│  │  (SDK)  │  │ (HTTP) │  │ (HTTP)   │  │ (HTTP) │  │ (HTTP)  │   │
│  └────────┘  └────────┘  └──────────┘  └────────┘  └─────────┘   │
└────────────────────────────────────────────────────────────────────┘
                             │
                             ▼
              ┌─────────────────────────────┐
              │   External Provider APIs     │
              │  Anthropic │ OpenAI │ ...    │
              └─────────────────────────────┘
```

### Layer Details

#### 1. API Layer
- **Pure `net/http`** — no framework, zero overhead
- Versioned under `internal/api/v1/`
- Three wire formats: Anthropic, OpenAI Chat, OpenAI Responses
- SSE headers (`text/event-stream`, `Cache-Control: no-cache`, `Connection: keep-alive`)

#### 2. Middleware Stack (inside-out)
1. **CORS** — whitelist-based origin checking, preflight handling
2. **RequestID** — read/generate X-Request-ID, inject into context
3. **Logger** — one-line structured log per request (method, path, status, duration)
4. **Recover** — panic recovery → 500 internal_error
5. **Auth** — JWT for dashboard, API key (SHA256 hash) for data plane, admin role check
6. **Rate Limiter** — token-bucket per API key (optional)

#### 3. Pipeline Layer
- **Plan Resolution** — determines the user's effective plan tier and allowed models
- **Model Routing** — builds a failover chain of model slugs to try
- **Vision Fallback** — injects image analysis as text for models without native vision
- **Cache Check** — Redis response cache lookup (SHA256 key, non-streaming only)
- **Provider Call** — tries each model's native provider, then the fallback aggregator
- **Billing** — synchronous wallet debit with `context.WithoutCancel` to survive client disconnect
- **Usage Log** — asynchronous insert via in-process queue (falls back to synchronous if buffer full)

#### 4. Provider Layer
- **Provider interface** (`internal/provider/provider.go`):
  ```go
  type Provider interface {
      Name() string
      CreateMessage(ctx context.Context, req ChatRequest) (ChatResponse, error)
  }
  ```
- Every adapter implements this interface and is registered in the central registry
- Business logic **never branches on a specific provider name** — routing through the registry keeps it provider-agnostic
- Adding a new provider: implement the interface, register it, done

### Key Design Decisions

| Decision | Rationale |
|---|---|
| **Provider-agnostic business logic** | Never branches on provider name; routes through registry — adding providers never changes business logic |
| **Synthetic streaming** | Upstream always returns full response; gateway splits into word-level SSE chunks — every model consistently streams |
| **In-process queue** | No broker dependency; best-effort background jobs for usage logging and analytics |
| **Time-versioned pricing** | Price changes insert new rows, never mutate — full audit trail |
| **Immutable wallet ledger** | Wallet transactions are append-only; balances are projections — mathematically sound |
| **Singleflight dedup** | Collapses concurrent identical cacheable requests to one upstream call — protects against cache stampedes |
| **Detached billing context** | Wallet charge persists after HTTP client disconnects — no revenue loss from dropped connections |

### Data Storage

| Component | Technology | Purpose |
|---|---|---|
| **Primary Database** | PostgreSQL (Neon) | Users, models, pricing, wallets, plans, payments, usage |
| **Cache** | Redis | Response cache (exact-match), margin multiplier cache |
| **Sessions** | JWT (localStorage) | Dashboard authentication tokens |
| **Object Storage** | S3-compatible (Cloudflare R2) | Image uploads for vision endpoints |
| **Queue** | In-process channel | Background usage log insertion, email |

---

## Business Model

CheapestModel operates on a **hybrid subscription + pay-as-you-go credit model**.

### Tiers

#### Free Tier ($0/month)
- Access to the **open model pool** (8+ open-weight models)
- Auto routing to the cheapest capable model
- Tool calling and agentic workflows supported
- Automatic failover
- Wallet-based pay-as-you-go at cost-competitive rates
- Response caching for zero-cost repeat queries

#### Paid Plans (from $8/month)
- Everything in Free, plus:
- **Premium model access** (GPT-4o, Claude, Gemini Pro, Grok, etc.)
- **Pin a specific model** by name
- **Bonus credits** on top-up (e.g., 30% bonus on every purchase)
- **Priority routing** and higher rate limits

### Wallet & Credits

- 1 credit = $1 USD
- Users pre-fund their wallet via top-up
- Every API request debits the wallet by: `tokens * cost_per_token * margin_multiplier`
- Cache hits cost the same as cache misses (user pays) but our provider cost is zero
- Spend limits: rolling 5-hour and 7-day caps prevent billing surprises

### Payment Methods

| Method | Region | Description |
|---|---|---|
| **OxaPay** | Global | Cryptocurrency payments (BTC, ETH, USDT, etc.) |
| **Khalti** | Nepal | Nepali Rupee (NPR) payments via Khalti wallet |

### Revenue Streams

1. **Margin on token usage** — the core revenue: user pays `cost * multiplier`, we pay the provider `cost`
2. **Cache economics** — cache hits are 100% margin (user pays, we incur zero provider cost)
3. **Credit packages** — users buy credit bundles with bonus percentages
4. **Subscription plans** — paid plans unlock premium model access and higher limits

### Cost Optimization

- The gateway automatically routes to the **cheapest capable model** for every request
- Response caching eliminates provider costs for repeat queries
- Vision fallback uses fast/cheap vision models to analyze images before forwarding to text-only models
- Prompt caching discounts from supported providers (e.g., Anthropic) are passed as extra margin

---

## Pricing

### Model Costs (per 1M tokens)

| Tier | Input Cost | Output Cost | Example Models |
|---|---|---|---|
| **Free (open pool)** | $0.05–0.15 | $0.15–0.60 | DeepSeek V4 Flash Free, Gemini Flash Lite Free, Nemotron Ultra Free |
| **Budget** | $0.15–0.50 | $0.60–2.00 | GPT-4o-mini, Claude Haiku, Gemini Flash, Qwen Turbo |
| **Standard** | $2.00–3.00 | $8.00–15.00 | GPT-4o, Claude Sonnet, Gemini Pro, DeepSeek V4 |
| **Premium** | $3.00–15.00 | $15.00–60.00 | Claude Opus, GPT-o-series, Grok-3 |

> All costs are in USD per 1,000,000 tokens. The gateway's `margin_multiplier` (configurable per model) is applied on top. See the dashboard for real-time pricing.

### Credit Top-Up Packages

| Package | Price | Bonus | You Get |
|---|---|---|---|
| Starter | $5 | +0% | $5.00 credits |
| Basic | $10 | +30% | $13.00 credits |
| Popular | $25 | +30% | $32.50 credits |
| Pro | $50 | +40% | $70.00 credits |
| Ultra | $100 | +50% | $150.00 credits |

---

## Getting Started

### 1. Create an Account

Visit [CheapestModel](https://cheapestmodel.com) and sign up with email or Google/GitHub OAuth.

### 2. Generate an API Key

From the dashboard, create a new API key. Keys are prefixed `sk-gw-` and are shown exactly once.

### 3. Configure Your Client

#### For Anthropic-compatible clients (Claude Code, Cline, OpenCode, etc.):

```bash
export ANTHROPIC_BASE_URL="https://api.cheapestmodel.com/v1"
export ANTHROPIC_API_KEY="sk-gw-..."
```

#### For OpenAI-compatible clients (Cursor, Aider, etc.):

```bash
export OPENAI_BASE_URL="https://api.cheapestmodel.com/v1"
export OPENAI_API_KEY="sk-gw-..."
```

> That's it. No other configuration needed.

### 4. Use Auto Mode

Send your first request with `"model": "auto"`:

```bash
curl https://api.cheapestmodel.com/v1/messages \
  -H "x-api-key: $CHEAPEST_MODEL_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{
    "model": "auto",
    "max_tokens": 1024,
    "stream": true,
    "messages": [{"role": "user", "content": "Explain quantum computing in simple terms"}]
  }'
```

The gateway will route to the cheapest capable model and stream the response token-by-token.

### 5. Pin a Specific Model

When you need a specific provider's output:

```bash
curl https://api.cheapestmodel.com/v1/messages \
  -H "x-api-key: $CHEAPEST_MODEL_KEY" \
  -d '{
    "model": "claude-sonnet-4-20250514",
    ...rest of request...
  }'
```

If your plan allows it, the request goes directly to Anthropic. If not, it transparently routes to the best available alternative.

---

## API Reference

The gateway exposes three wire-compatible APIs:

### Anthropic Messages API

```
POST /v1/messages
```

Fully compatible with the [Anthropic Messages API](https://docs.anthropic.com/en/api/messages), including:
- `stream: true` for SSE streaming
- `tools` and `tool_choice` for function calling
- Image content blocks (vision)
- `anthropic-version` and `anthropic-beta` headers
- Prompt caching via `cache_control`

### OpenAI Chat Completions API

```
POST /v1/chat/completions
```

Fully compatible with the [OpenAI Chat Completions API](https://platform.openai.com/docs/api-reference/chat), including:
- `stream: true` for SSE streaming
- `tools` and `tool_choice`
- `response_format` with JSON schema
- Image URL content parts
- `max_completion_tokens`

### OpenAI Responses API

```
POST /v1/responses
```

Fully compatible with the [OpenAI Responses API](https://platform.openai.com/docs/api-reference/responses), used by Codex CLI and other next-generation tools.

### Authentication

All endpoints authenticate via the `x-api-key` header (Anthropic-style) or `Authorization: Bearer <key>` (OpenAI-style):

```
x-api-key: sk-gw-<64-hex-chars>
```

### Model Catalog

```
GET /v1/models
```

Returns all enabled models with their IDs, provider, and metadata.

---

## Roadmap

### Phase 1 — Current ✓
- [x] Anthropic Messages API compatibility
- [x] OpenAI Chat Completions API compatibility
- [x] OpenAI Responses API compatibility
- [x] Provider interface + registry + router
- [x] Multi-provider support (Anthropic, OpenAI, DeepSeek, Qwen, Gemini, Grok, Kimi, GLM, Groq, MiniMax, Comet, OpenRouter)
- [x] API key authentication & management
- [x] Streaming (SSE) with word-level synthetic chunks
- [x] Vision/image content blocks
- [x] Tool/function calling
- [x] Wallet system & pay-as-you-go billing
- [x] Usage logging & analytics
- [x] User & admin dashboards
- [x] Response caching (Redis)
- [x] Vision fallback pipeline

### Phase 2 — In Progress
- [ ] Premium model routing (GPT, Claude for paid plans)
- [ ] Prompt caching optimizations
- [ ] Rate limiting & abuse prevention
- [ ] Provider health monitoring
- [ ] Team workspaces & multi-user RBAC
- [ ] Object storage for images

### Phase 3 — Planned
- [ ] Intelligent routing by cost/latency/quality
- [ ] Model marketplace
- [ ] Webhook notifications for usage alerts
- [ ] Audit logging
- [ ] SDKs for Python, TypeScript, Go

---

## Company

### Mission

Provide developers with a **single, stable AI API** that intelligently routes requests to the best available model while reducing infrastructure costs and improving reliability.

### Vision

Become the universal AI gateway that sits between every AI application and every model provider. Developers should never need to know which provider is executing their request — the gateway decides the optimal provider based on cost, latency, availability, and feature support.

### Principles

- **Provider agnostic** — no vendor lock-in, ever
- **Interface driven** — clean abstractions, testable components
- **Secure by default** — deny unless explicitly allowed
- **Cost transparent** — every request shows exactly what it costs and why
- **Developer first** — one integration, every model, zero configuration changes

### The Team

CheapestModel is built by a team of infrastructure engineers who believe AI should be accessible to every developer. We've built distributed systems at scale and are applying those lessons to the AI inference layer.

### Contact

- **Website**: [cheapestmodel.com](https://cheapestmodel.com)
- **Email**: support@cheapestmodel.com
- **Docs**: [docs.cheapestmodel.com](https://docs.cheapestmodel.com)

---

*Built with Go, PostgreSQL, Redis, and Next.js. Compatible with every major AI provider.*
