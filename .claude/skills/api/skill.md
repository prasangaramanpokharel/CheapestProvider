# Skill: API layer (`internal/api/v1`)

Anthropic- and OpenAI/Codex-compatible surface. One subpackage per resource;
each mounts its own routes. Adding a resource never touches `server.go`.

## Registration flow
`main → server.go → store.go → each module's store.go` (→ `admin/store.go` →
each admin module's store.go). Same pattern at every level: a `Register` fans out.

- `server.go` — builds `*core.Deps` + the four planes into a `core.Router`, calls
  `registerRoutes`, lists `stubRoutes` (501). Middleware is global:
  `CORS(RequestID(Logger(Recover(mux))))`.
- `store.go` — `registerRoutes(core.Router, *core.Deps)`: one line per module.
- `<module>/store.go` — `Register(core.Router, *core.Deps)`: constructs `New(d)`,
  mounts that module's routes on the planes it needs. Handlers live in the module's
  other files; registration is separate.

## Planes (`core.Router`)
`Pub` (public) · `Authed` (JWT) · `Keyed` (x-api-key) · `Admin` (JWT + admin role).
Each is a `core.Register` = `func(pattern string, h http.HandlerFunc)`.

## Layout
- `core/` — `core.Deps` (shared deps + margin cache), `core.Datastore` (handlers
  depend on this, not `*store.Store`), `core.Router`/`core.Register`, and helpers:
  `WriteStoreError`, `Pagination`, `QueryInt`, `Ptr`, `Stub`. Root alias `v1.Datastore`.
- `chat/` — the shared AI pipeline, split by concern: `chat.go` (`Process`, the
  failover loop + `Error`/`Meta`), `route.go` (resolve → cache → provider call),
  `billing.go` (wallet debit + usage log, detached context). Returns `*chat.Error`.
- Resource subpackages — each: `type Handlers struct{ *core.Deps }` + `New(d)` +
  handler methods + `store.go`.
- `messages/` — `native.go` (`/api/v1/messages*`), `anthropic.go` (`/v1/messages`),
  `openai.go` (`/v1/chat/completions`, `/v1/models*`), `responses.go` +
  `responses_stream.go` (`/v1/responses` + its SSE), `content.go`, `sse.go`.
- `admin/` — control plane; `store.go` fans out to feature subpackages
  (`users`, `catalog`, `plans`, `creditpackages`, `redeemcodes`, `settings`,
  `analytics`, `tickets`) + the `audit` leaf helper. See [[rbac]].

## Adding an endpoint
1. Add a method on the resource's `Handlers` (or a new subpackage with
   `Handlers`/`New`/`store.go`; add one line to `registerRoutes`).
2. New store call → add to `store` **and** the `core.Datastore` interface.
3. Mount it in the module's `store.go` via `rt.Pub/Authed/Keyed/Admin`.
4. Drop it from `stubRoutes` if it was stubbed.
5. Test in `test/unit/{module}` with `helpers.NewTestEnv`.

## Conventions
- Reuse first: prefer an existing `Handlers` method, store call, and `core` helper
  over adding a near-duplicate. One route pattern is registered exactly once.
- Responses `httpx.WriteJSON(w, status, v)`; errors `httpx.WriteError(w, status,
  code, msg)` → `{"error":{"code","message"}}` (both delegate to `pkg/response`).
  Store errors: `core.WriteStoreError` builds a typed `pkg/errors.Error` and renders
  it via `response.Fail`. Never hand-build error JSON.
- Outbound HTTP: `httpx.Client(timeout)` or `httpx.PooledClient(timeout)` — never
  `&http.Client{}` literals. Retrying calls use `pkg/retry`. See [[shared-pkg]].
- Request validation: tag structs (`validate:"required,email"`) and check with
  `validator.Struct(req)` (single shared instance in `pkg/validator`).
- Decode: `httpx.Decode` (strict) for dashboard APIs; `httpx.DecodeLenient` for
  wire-compat endpoints (clients send extra fields).
- Compat entrypoints call `chat.Process(ctx, h.Deps, userID, req, meta)`; the model
  is forwarded verbatim (unknown → default provider, unpriced).
- Wire fidelity: OpenAI carries `created`/`system_fingerprint`/`logprobs`;
  Responses/Codex carry `created_at`/`error`/`instructions`/`sequence_number` on
  stream events; Anthropic uses `{"type":"error","error":{...}}` + `stop_reason`.
  See [[anthropic]].
- Auth: dashboard = JWT (`RequireJWT`); data plane = `x-api-key` (`RequireAPIKey`).
  Data plane is additionally rate-limited per API key (`pkg/ratelimit`). See [[auth]].

## Related
[[architecture]] [[auth]] [[rbac]] [[anthropic]] [[provider]] [[billing]] [[testing]] [[shared-pkg]]
