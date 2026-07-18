---
name: shared-pkg
description: "Use the ai-gateway's shared pkg/ modules instead of re-implementing utilities. Covers pkg/auth (JWT, API keys, password, Neon), pkg/crypto (hash/random), pkg/config (env readers), pkg/response + pkg/errors (HTTP wire format), pkg/httpx (JSON helpers), pkg/pagination, pkg/validator, pkg/retry, pkg/logx, pkg/version. Apply when writing a handler, hashing/generating tokens, reading env, returning JSON errors, paginating, validating input, making retrying HTTP calls, or logging."
user-invocable: true
license: MIT
compatibility: Designed for Claude Code or similar AI coding agents, for the ai-gateway Go backend.
metadata:
  author: prasangapokharel
  version: "1.0.0"
  openclaw:
    emoji: "📦"
    requires:
      bins:
        - go
    install: []
allowed-tools: Read Edit Write Glob Grep Bash(go:*) Bash(git:*) Agent
---

**Persona:** You are a Go engineer working in the ai-gateway. The `pkg/` tree holds generic, reusable utilities with zero dependency on `internal/`. Business logic stays in `internal/`; shared primitives live in `pkg/`. Before writing a helper, check whether `pkg/` already has it — duplication is the thing to avoid.

**Rules:**

- `pkg/` must never import `internal/` (would create cycles). `internal/` freely imports `pkg/`.
- Keep packages small and focused. No dead code: do not add a `pkg/` helper without a real caller.
- HTTP wire format is centralized. Never build error JSON by hand.
- Minimal comments (default zero, 1–2/file max). Idiomatic Go.

# Shared pkg/ modules

## pkg/crypto — hashing & random
`SHA256Hex(s) string`, `RandomBytes(n) ([]byte,error)`, `RandomURLToken(n) (string,error)` (base64 RawURL), `RandomHex(n) (string,error)`. Use these instead of importing `crypto/sha256`, `crypto/rand`, `encoding/hex` directly.

## pkg/auth — session & credential logic
JWT (`TokenManager`, `GenerateRefreshToken`, `HashToken`), API keys (`GenerateAPIKey`, `HashAPIKey`, prefix `sk-gw-`), password (`HashPassword`, `CheckPassword`), Neon (`NeonVerifier`). Built on pkg/crypto. This is the one auth home — do not re-hash tokens elsewhere.

## pkg/config — environment readers
`String(key,def)`, `Int(key,def)`, `Bool(key,def)`, `Duration(key,def)` (Go duration or bare int-seconds), `List(key)`, `SplitCSV(s)`. `internal/config` owns the `Config` struct + `Load()` and delegates parsing here. Import aliased as `env` in internal/config.

## pkg/response + pkg/errors — HTTP wire format
Success bodies encode as-is; errors use `{"error":{"code","message"}}`. Exposed: `response.JSON`, `response.Err`, `response.Fail` (renders a typed `*errors.Error` via `errors.As`, else 500). `errors.New/NotFound/Conflict/Internal` are typed `*errors.Error` (Status+Code+Message). No unused success wrappers or error constructors live here — add one only when a caller needs it. Frontend parses these exact shapes — keep bytes identical.

## pkg/httpx — JSON request/response + HTTP client helpers
Facade over pkg/response for writing: `WriteJSON`, `WriteError` (delegate to response), plus `Decode` (strict, DisallowUnknownFields) and `DecodeLenient`. For outbound calls use `Client(timeout)` (plain) or `PooledClient(timeout)` (large keep-alive pool for repeated calls to one host, e.g. provider/openai); `PooledTransport()` exposes the tuned transport. Never write `&http.Client{...}` literals — use these so timeout/pooling is consistent.

## pkg/errors + typed error mapping
Store errors are converted to HTTP once, in `core.WriteStoreError`: it builds a typed `*errors.Error` (`errors.NotFound/Conflict/Internal` or `errors.New(status,code,msg)`) and renders it with `response.Fail`, which uses `errors.As`. Keep constructors minimal — add one only when a real caller needs it (no dead constructors). Handler-level 4xx still go through `httpx.WriteError`; do not fan the typed errors across all 49 handlers just for uniformity.

## pkg/pagination — limit/offset
`New(limit,offset,def) Pagination` (clamps to DefaultLimit=20/MaxLimit=200), `.Limit()`, `.Offset()`, `.Meta(total)`. `core.Pagination` wraps this for query-param parsing.

## pkg/validator — struct validation
`Struct(s any) string` returns the first validation error message (or ""). Tag structs with `validate:"required,email"` etc. Single shared validator instance.

## pkg/retry — retrying HTTP client
`NewClient(Options) *http.Client` — hashicorp/go-retryablehttp with backoff+jitter (defaults 3 retries / 200ms / 3s, 30s timeout). Pass a `*slog.Logger` to see retry logs.

## pkg/logx — logger
`New(env) *slog.Logger` — JSON in production, text otherwise. Called once in main; the logger is threaded through `core.Deps`.

## pkg/version — build metadata
`Get() Info` returns Version/Commit/Date, stamped via `-ldflags` (see `make gateway`) or read from Go build info. Logged at startup.

## pkg/ratelimit — per-key throttling
`New(Config{RPS,Burst,TTL}) *Limiter`; `.Allow(key)` for a token-bucket check; `.Middleware(func(*http.Request) string)` throttles by the derived key and returns 429 `rate_limited`. Wired on the API-key (Keyed) plane in server.go, keyed by `middleware.APIKeyID`, tuned via `RATE_LIMIT_RPS`/`RATE_LIMIT_BURST` (RPS<=0 disables). Buckets for idle keys are evicted after TTL. Built on `golang.org/x/time/rate`.

## No pkg/id — IDs are DB-generated
There is deliberately no `pkg/id`. Every table PK is `uuid DEFAULT uuidv7()` in Postgres, so no Go code generates entity IDs and no handler ever should. Do not add `google/uuid`/`ulid` — it would be an unused dependency. Application-level tokens (API keys, referral codes, request IDs) come from `pkg/crypto`, not a UUID package.

## Where things live
- Generic reusable utility → `pkg/`
- Business logic (models, store, rate limiting bound to state) → `internal/`
- If a would-be `pkg/` helper has no caller, do not create it.

## Verify after changes
`go build ./... && go vet ./... && gofmt -l cmd/ internal/ pkg/ && go test ./test/unit/...`. Rebuild the binary with `make gateway`.
