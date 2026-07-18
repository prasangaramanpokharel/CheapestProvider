# Development

## Prerequisites

- Go (latest stable)
- PostgreSQL
- Redis
- (Optional) Object storage (S3-compatible) for images/attachments

## Setup

```bash
cp .env.example .env
# fill in provider API keys, DATABASE_URL, REDIS_URL, etc.

go mod tidy
go run ./cmd/gateway
```

## Project Conventions

- `internal/` — private application code (not importable externally).
- `pkg/` — generic, reusable libraries with no gateway-specific logic.
- New providers: add `internal/provider/<name>/`, implement the Provider
  interface, register in `internal/provider/registry/`.
- Public HTTP surface is versioned under `internal/api/v1/`.

## Testing

```bash
go test ./...
```

Integration and end-to-end tests live under `test/`.
