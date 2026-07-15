# Skill: API layer (`internal/api/v1`)

Anthropic- and OpenAI/Codex-compatible surface. Router in `server.go`, one subpackage per resource.

## Layout
- `server.go` — `Server` struct (deps) + `NewRouter()` builds one `*core.Deps`, registers ALL routes, and lists `stubRoutes` (501). Middleware applied globally: `CORS(RequestID(Logger(Recover(mux))))`.
- `core/` — `core.Deps` (shared dependencies + margin cache), `core.Datastore` interface (handlers depend on this, not `*store.Store`), and helpers: `WriteStoreError`, `Pagination`, `QueryInt`, `Ptr`. Root `v1.Datastore = core.Datastore` alias.
- `chat/` — `chat.Process()`, the shared AI pipeline (route → credit check → provider → bill → log) used by every protocol entrypoint. Returns `*chat.Error{Status,Code,Message}`.
- Resource subpackages (`auth/`, `apikeys/`, `messages/`, `wallet/`, `usage/`, `dashboard/`, `payments/`, `referrals/`, `support/`, `admin/`, `health/`): each exposes `type Handlers struct{ *core.Deps }` + `New(d)` + method handlers.
- `messages/` files: `native.go` (`/api/v1/messages` + `/messages/stream`), `anthropic.go` (`/v1/messages`), `openai.go` (`/v1/chat/completions`, `/v1/models`, `/v1/models/{id}`), `responses.go` (`/v1/responses`), `content.go` (`textFrom`, wire types), `sse.go` (`prepareSSE`).

## Adding an endpoint
1. Add a method on the resource's `Handlers` (or create a new subpackage `type Handlers struct{ *core.Deps }`).
2. If it needs a new store call, add it to `store` AND the `core.Datastore` interface.
3. Register in `NewRouter`: `pub` (public), `authed` (JWT), `keyed` (x-api-key), or `admin` (JWT + role).
4. Remove it from `stubRoutes` if it was stubbed.
5. Add tests in `test/unit/{module}` using `helpers.NewTestEnv`.

## Conventions
- Responses: `httpx.WriteJSON(w, status, v)`. Errors: `httpx.WriteError(w, status, code, msg)` → `{"error":{"code","message"}}`.
- Decode: `httpx.Decode(r, &req)` (strict) for dashboard APIs; `httpx.DecodeLenient` for wire-compat endpoints (clients send extra fields).
- Map store errors with `core.WriteStoreError(w, err)`.
- Compat entrypoints call `chat.Process(ctx, h.Deps, userID, req)`; requested model is forwarded upstream verbatim (unknown models route to the default provider, unpriced).
- Wire fidelity: OpenAI responses carry `created`/`system_fingerprint`/`logprobs`; Responses (`/v1/responses`, Codex) carry `created_at`/`error`/`instructions`/`sequence_number` on stream events; Anthropic `/v1/messages` uses the `{"type":"error","error":{...}}` envelope + `stop_reason` mapping. See [[anthropic]].
- Auth: dashboard = JWT (`RequireJWT`); data plane = `x-api-key` (`RequireAPIKey`). See [[auth]].

## Related
[[architecture]] [[auth]] [[anthropic]] [[provider]] [[billing]] [[testing]]
