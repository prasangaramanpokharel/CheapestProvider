# AGENTS.md

# AI Gateway

## Project Overview

This repository builds a production-grade AI Gateway that is fully compatible with the Anthropic Messages API while supporting multiple AI providers behind a single unified API.

The gateway enables developers to configure one Base URL and one API Key, allowing AI clients such as Claude Code, Cursor, Cline, OpenCode, Roo Code, Continue, and other Anthropic-compatible tools to connect without modification.

Instead of directly calling a single AI provider, every request passes through this gateway, where it can be authenticated, billed, cached, logged, routed, optimized, and forwarded to the most appropriate provider.

The system is designed for high performance, security, scalability, and low operating cost.

---

# Mission

Provide developers with a single, stable AI API that can intelligently route requests to the best available model while reducing infrastructure costs and improving reliability.

The gateway should abstract away provider-specific APIs so clients never need to change their integrations.

---

# Core Features

- Anthropic Messages API compatibility
- Multi-provider routing
- AI model abstraction
- Streaming responses (SSE)
- Vision/image support
- Function/tool calling
- Prompt caching
- Response caching
- Automatic provider failover
- API key authentication
- Usage tracking
- Credit billing
- Team workspaces
- Rate limiting
- Request logging
- Analytics
- Admin dashboard
- User dashboard
- Model marketplace
- Provider health monitoring
- Background workers
- Queue processing
- Redis caching
- PostgreSQL storage
- Object storage for images
- Feature flags
- Audit logging
- API versioning
- Webhook support

---

# Supported Clients

The gateway should work with any client that supports Anthropic-compatible APIs, including:

- Claude Code
- Cursor
- Cline
- Roo Code
- Continue
- OpenCode
- Custom IDE integrations
- CLI tools
- Internal developer tools

The client should only configure:

Base URL

API Key

Nothing else.

---

# Supported Providers

The architecture must allow adding providers without changing business logic.

Initial providers:

- Anthropic
- OpenAI
- DeepSeek
- Qwen
- Gemini
- Grok
- Kimi

Future providers should only require implementing the Provider interface and registering them.

---

# Architecture Principles

The system must always be:

- Provider agnostic
- Interface driven
- Versioned
- Highly scalable
- Secure by default
- Observable
- Testable
- Maintainable
- Modular
- Extensible

---

# Long-Term Vision

The goal is to become a universal AI gateway that sits between AI applications and model providers.

Developers should never need to know which provider is executing their request.

The gateway decides the optimal provider based on:

- User plan
- Requested model
- Cost
- Latency
- Availability
- Provider health
- Rate limits
- Geographic region
- Feature support (vision, tools, streaming, reasoning)

The gateway should continuously optimize for:

- Lower cost
- Lower latency
- Higher reliability
- Better model quality
- Higher uptime

Every design decision should support these goals.

---

# Repository Layout

```
.
├── AGENTS.md                 # Master instructions (this file)
├── skills-lock.json          # Pinned skill versions
├── .agents/                  # Skill library (golang-*, shared-pkg, resend-email)
├── .claude/                  # Domain skills + local settings
├── frontend/                 # Next.js web app
│
└── backend/                  # All Go code, build, docs, env
    ├── README.md             # Quick start & overview
    ├── ARCHITECTURE.md       # System design & data flow
    ├── DEVELOPMENT.md        # Local setup & contribution guide
    ├── SECURITY.md           # Security model & disclosure policy
    ├── API.md                # Anthropic-compatible API reference
    ├── ROADMAP.md            # Milestones & future work
    ├── go.mod / go.sum       # Module github.com/prasanga/ai-gateway
    ├── Makefile              # build / gateway / vet / run / migrate / test targets
    ├── .env.example          # Sample environment configuration
    │
    ├── cmd/
    │   └── gateway/
    │       └── main.go       # Application entrypoint (+ `migrate` subcommand)
    │
    ├── configs/              # Config files (yaml/toml) per environment
    │
    ├── internal/             # Private application code (business logic)
    │   ├── api/
    │   │   └── v1/           # Versioned HTTP handlers (Messages API)
    │   │
    │   ├── cache/            # Prompt & response caching (Redis)
    │   ├── config/           # Config schema + Load() (delegates parsing to pkg/config)
    │   ├── database/         # PostgreSQL access & migrations wiring
    │   ├── middleware/       # HTTP middleware (auth, request-id, logging, recover)
    │   ├── migrate/          # Embedded goose migrations (`gateway migrate`)
    │   ├── models/           # Domain models & model catalog
    │   ├── payment/          # Payment gateways (oxapay, khalti)
    │   ├── provider/         # Provider abstraction layer
    │   │   ├── registry/     # Provider registration & lookup
    │   │   ├── openai/       # OpenAI-compatible adapter (backs the open-model pool)
    │   │   └── anthropic/    # Anthropic adapter
    │   │
    │   ├── queue/            # Async job queue
    │   ├── store/            # The ONLY SQL layer
    │   ├── usage/            # Usage tracking, email templates
    │   └── worker/           # Background workers (analytics, mail)
    │
    ├── pkg/                  # Generic reusable libraries (no gateway business logic)
    │   ├── auth/             # JWT, API keys, password (bcrypt), Neon verifier
    │   ├── config/           # Generic env readers (String/Int/Bool/Float/Duration/List)
    │   ├── crypto/           # SHA256, random hex/url-token/bytes
    │   ├── errors/           # Typed API errors (Status+Code+Message)
    │   ├── httpx/            # JSON request/response helpers + HTTP client factory
    │   ├── logx/             # slog logger factory (New(env))
    │   ├── pagination/       # Clamped limit/offset + Meta
    │   ├── ratelimit/        # Per-key token-bucket limiter + middleware
    │   ├── response/         # HTTP wire format ({"error":{code,message}})
    │   ├── retry/            # Retrying HTTP client (backoff + jitter)
    │   ├── validator/        # Single shared struct validator
    │   └── version/          # Build metadata (ldflags)
    │
    ├── scripts/              # Dev & ops scripts
    ├── test/                 # Unit, integration & e2e tests
    └── docs/                 # Additional documentation
```

---

# Skill Library (read first — saves tokens)

Before working in a domain, read the matching reference in `.claude/skills/<domain>/skill.md`
instead of re-scanning the codebase. Index: `.claude/skills/README.md`. Domains: architecture,
go, api, auth, neon-auth, billing, database, postgres, redis, cache, provider, anthropic,
migrations, testing, security, logging, rbac, queue, oxapay. The shared `pkg/`
modules are documented in `.agents/skills/shared-pkg/SKILL.md`. Update the relevant
`skill.md` when a convention changes.

---

# Conventions for Agents

- `internal/` holds private business logic that must not be imported by external modules.
- `pkg/` holds generic, reusable libraries with no gateway-specific business logic;
  `pkg/` must never import `internal/` (keeps the dependency graph acyclic).
- Reuse the shared `pkg/` modules instead of re-implementing: JSON/errors via
  `pkg/httpx`+`pkg/response`, env via `pkg/config`, hashing/random via `pkg/crypto`,
  JWT/API-key/password via `pkg/auth`, validation via `pkg/validator`, retrying
  HTTP via `pkg/retry`, outbound clients via `httpx.Client`/`httpx.PooledClient`,
  logging via `pkg/logx`, pagination via `pkg/pagination`. Never hand-build error
  JSON or `&http.Client{}` literals. See `.agents/skills/shared-pkg/SKILL.md`.
- IDs are generated by Postgres (`uuid DEFAULT uuidv7()`), never in Go handlers.
- Every new provider lives under `internal/provider/<name>/`, implements the
  shared Provider interface, and is registered in `internal/provider/registry/`.
- Business logic must never branch on a specific provider name; route through
  the registry and router instead.
- All public HTTP surface is versioned under `internal/api/v1/` (then `v2`, ...).
- Keep changes provider-agnostic, interface-driven, and covered by tests.
