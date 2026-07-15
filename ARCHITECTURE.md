# Architecture

> High-level system design for the AI Gateway. Expand as components land.

## Request Lifecycle

```
Client (Anthropic-compatible)
        │
        ▼
  api/v1 handler ──► middleware (auth, rate limit, logging)
        │
        ▼
  anthropic (parse/normalize Messages API request)
        │
        ▼
  provider/router (select provider by cost, latency, health, features)
        │
        ▼
  provider/<name> (translate → call upstream → translate back)
        │
        ▼
  stream / response (SSE or buffered) ──► usage + billing + cache
        │
        ▼
      Client
```

## Layers

- **api/v1** — versioned HTTP surface, Anthropic Messages API compatible.
- **anthropic** — canonical request/response types and translation helpers.
- **provider** — registry, router, and per-provider adapters.
- **cache / stream / storage** — cross-cutting request infrastructure.
- **auth / billing / usage** — identity, metering, and credit accounting.
- **observability** — metrics, tracing, health checks.
- **queue / worker** — async and background processing.

## Provider Abstraction

Every provider implements a shared `Provider` interface and is registered in
`internal/provider/registry`. The router selects among registered providers;
no business logic branches on a specific provider name.
