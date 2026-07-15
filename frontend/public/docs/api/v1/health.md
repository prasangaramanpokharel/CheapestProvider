# Health & ops

Public, unauthenticated.

## GET /api/v1/health
Liveness + registered providers. **200 →** `{ "status":"ok","providers":["openai","anthropic"] }`

## GET /api/v1/ready
Readiness (checks the database). **200 →** `{ "status":"ready" }` ·
**503 not_ready** if the DB is unreachable.

## GET /api/v1/live
**200 →** `{ "status":"alive" }`

## GET /metrics
Prometheus exposition endpoint (placeholder). **200 →** `text/plain`.
