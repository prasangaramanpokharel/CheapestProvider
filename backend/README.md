# AI Gateway

A production-grade AI Gateway that is fully compatible with the **Anthropic Messages API**
while routing requests across multiple AI providers behind a single unified endpoint.

Point any Anthropic-compatible client (Claude Code, Cursor, Cline, Continue, ...) at one
**Base URL** and one **API Key** — the gateway handles authentication, billing, caching,
routing, failover, and observability.

## Quick Start

```bash
cp .env.example .env
# edit .env with your provider keys and datastore URLs
go run ./cmd/gateway
```

## Documentation

- [AGENTS.md](AGENTS.md) — master project instructions
- [ARCHITECTURE.md](ARCHITECTURE.md) — system design & data flow
- [DEVELOPMENT.md](DEVELOPMENT.md) — local setup & contribution guide
- [API.md](API.md) — Anthropic-compatible API reference
- [SECURITY.md](SECURITY.md) — security model & disclosure policy
- [ROADMAP.md](ROADMAP.md) — milestones & future work
