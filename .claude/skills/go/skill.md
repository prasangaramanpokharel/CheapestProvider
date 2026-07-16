# Skill: Go conventions

Module: `github.com/prasanga/ai-gateway`. Go 1.26. No web framework — stdlib `net/http`.

## Style
- Match surrounding code: small focused files, doc comment on every exported symbol.
- Errors: wrap with context — `fmt.Errorf("pkg: doing x: %w", err)`. Sentinel errors in `store` (`ErrNotFound`, `ErrDuplicate`, `ErrInsufficientFunds`); compare with `errors.Is`.
- Always thread `context.Context` as the first arg; honor cancellation.
- Prefer pointers for nullable struct fields (`*string`, `*time.Time`) so pgx scans NULL safely.

## HTTP (Go 1.22+ ServeMux)
- Method+path patterns: `mux.HandleFunc("POST /api/v1/api-keys/{id}/rotate", h)`.
- Path params: `r.PathValue("id")`.
- Wrap for auth: `mux.Handle("POST /api/v1/messages", apiKey(http.HandlerFunc(h)))`.

## Build / run / verify
```bash
go build ./...        # must be clean
go vet ./...          # must be clean (also: -tags='integration live load')
make test             # vet + unit
```
- `Date.now`/`rand` are fine in normal code but NOT in Workflow scripts.

## Deps in use
pgx/v5, go-redis/v9, golang-jwt/v5, x/crypto/bcrypt; tests: miniredis/v2.

## Community skills (`.agents/skills/`)
- [[golang-concurrency]] — goroutines, channels, sync, pipelines, leak prevention
- [[golang-performance]] — profiling, allocation, I/O, caching, benchstat
- [[golang-code-style]] — naming, formatting, idiomatic Go
- [[golang-security]] — input validation, secrets, supply chain, SQLi, XSS
- [[golang-error-handling]] — sentinel/opaque errors, wrap/unwrap, panics

## Related
[[architecture]] [[testing]] [[logging]]
