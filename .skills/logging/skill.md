# Skill: Logging & observability

## Current
- `middleware.Logger` logs one line per request: `METHOD PATH STATUS DURATION`.
- `middleware.RequestID` sets/propagates `X-Request-ID` (in ctx via `RequestIDFromContext`).
- `middleware.Recover` converts panics → 500 + logs `panic: ...`.
- `cmd/gateway` uses `log/slog` (TextHandler); `Server.Logger` is a `*slog.Logger` (e.g. usage-log insert failures logged as warnings).

## Conventions
- Structured logs via slog: `logger.Warn("msg", "key", val)`.
- **Never** log secrets (passwords, api keys, tokens, full auth headers) — see [[security]].
- Include the request id when logging inside a request.
- `GET /metrics` is a placeholder for Prometheus exposition (TODO real metrics: latency, cache-hit ratio, provider health).

## TODO
- Persist request logs (the dashboard "Logs" view expects per-request rows: model, tokens, cost, latency, status) — usage_logs already captures most; add a logs endpoint.
- Tracing (OpenTelemetry) under `internal/observability`.

## Related
[[architecture]] [[security]] [[api]]
