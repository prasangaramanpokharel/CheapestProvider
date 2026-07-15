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
├── README.md                 # Quick start & overview
├── ARCHITECTURE.md           # System design & data flow
├── DEVELOPMENT.md            # Local setup & contribution guide
├── SECURITY.md               # Security model & disclosure policy
├── API.md                    # Anthropic-compatible API reference
├── ROADMAP.md                # Milestones & future work
├── .env.example              # Sample environment configuration
├── .gitignore
│
├── cmd/
│   └── gateway/
│       └── main.go           # Application entrypoint
│
├── configs/                  # Config files (yaml/toml) per environment
│
├── internal/                 # Private application code
│   ├── api/
│   │   └── v1/               # Versioned HTTP handlers (Messages API)
│   │
│   ├── anthropic/            # Anthropic Messages API types & translation
│   ├── auth/                 # API key auth, sessions, permissions
│   ├── billing/              # Credit billing & metering
│   ├── cache/                # Prompt & response caching (Redis)
│   ├── config/               # Config loading & validation
│   ├── database/             # PostgreSQL access & migrations wiring
│   ├── logger/               # Structured logging
│   ├── middleware/           # HTTP middleware (auth, rate limit, logging)
│   ├── models/              # Domain models & model catalog
│   ├── observability/        # Metrics, tracing, health
│   ├── provider/             # Provider abstraction layer
│   │   ├── registry/         # Provider registration & lookup
│   │   ├── router/           # Provider selection & failover
│   │   ├── deepseek/
│   │   ├── qwen/
│   │   ├── gemini/
│   │   ├── claude/
│   │   ├── openai/
│   │   ├── grok/
│   │   └── kimi/
│   │
│   ├── queue/                # Async job queue
│   ├── storage/              # Object storage (images/attachments)
│   ├── stream/               # SSE streaming primitives
│   ├── usage/                # Usage tracking & aggregation
│   └── worker/               # Background workers
│
├── pkg/                      # Reusable libraries (importable)
│   ├── httpx/                # HTTP helpers
│   ├── jsonx/                # JSON helpers
│   ├── retry/                # Retry & backoff
│   └── validator/            # Request validation
│
├── migrations/               # SQL migrations
├── scripts/                  # Dev & ops scripts
├── test/                     # Integration & e2e tests
└── docs/                     # Additional documentation
```

---

# Skill Library (read first — saves tokens)

Before working in a domain, read the matching reference in `.skills/<domain>/skill.md`
instead of re-scanning the codebase. Index: `.skills/README.md`. Domains: architecture,
go, api, auth, billing, database, postgres, redis, cache, provider, anthropic,
migrations, testing, security, logging. Update the relevant `skill.md` when a
convention changes.

---

# Conventions for Agents

- `internal/` holds private code that must not be imported by external modules.
- `pkg/` holds generic, reusable libraries with no gateway-specific business logic.
- Every new provider lives under `internal/provider/<name>/`, implements the
  shared Provider interface, and is registered in `internal/provider/registry/`.
- Business logic must never branch on a specific provider name; route through
  the registry and router instead.
- All public HTTP surface is versioned under `internal/api/v1/` (then `v2`, ...).
- Keep changes provider-agnostic, interface-driven, and covered by tests.
