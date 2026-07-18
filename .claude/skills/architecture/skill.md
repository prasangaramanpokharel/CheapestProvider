# Skill: Architecture

Canonical map of the AI Gateway. Read this before cross-cutting changes.

## Layout
- `cmd/gateway/main.go` — entrypoint: config → logger (`logx.New`) → db → redis → registry → router → http.Server (graceful shutdown).
- `internal/config` — config schema + `config.Load()` (delegates env parsing to `pkg/config`), `AppDatabaseURL()` prefers pooled.
- `internal/database` — pgxpool (`database.New`, `DefaultConfig`).
- `internal/cache` — go-redis client (`cache.New`, `redis.ParseURL`).
- `internal/store` — the ONLY SQL layer. Methods grouped: users, apikeys, wallets, catalog, usage.
- `internal/provider` — `Provider` interface; `registry/` lookup; `openai/` + `anthropic/` adapters.
- `internal/payment` — payment gateways (`oxapay/`, `khalti/`).
- `internal/middleware` — RequestID, Logger, Recover, RequireJWT, RequireAPIKey, RequireRole, CORS.
- `internal/api/v1` — router (`server.go`) + one subpackage per resource (`auth/`, `apikeys/`, `messages/`, `wallet/`, `usage/`, `dashboard/`, `payments/`, `referrals/`, `support/`, `admin/`, `health/`); `core/` holds shared `Deps` + `Datastore` interface + helpers; `chat/` holds the shared AI pipeline. See [[api]].
- `pkg/` — generic reusable libs (no `internal/` imports): `auth`, `config`, `crypto`, `errors`, `httpx`, `logx`, `pagination`, `ratelimit`, `response`, `retry`, `validator`, `version`. See [[shared-pkg]].
- `internal/migrate/migrations/` — numbered goose SQL; embedded and applied by `gateway migrate`.
- `test/` — see [[testing]].

## Request flow
client → middleware (RequestID/Logger/Recover) → auth (JWT dashboard | x-api-key data plane, per-key rate limit) → handler → store/provider → response.

## Hard rules
- Business logic is **provider-agnostic**: never branch on a provider name; go through `registry`.
- All HTTP is versioned under `/api/v1`. New surface = new version, not breaking changes.
- Handlers depend on the `core.Datastore` **interface**, not `*store.Store` (enables unit tests). See [[api]].
- Money/ledger rules live in [[billing]]; never mutate balances outside `store.DebitWallet`.
- `internal/` is private business logic; `pkg/` is generic/reusable and **never imports `internal/`**. Reuse `pkg/` modules instead of re-implementing utilities. See [[shared-pkg]].

## Related
[[go]] [[database]] [[provider]] [[auth]] [[api]] [[testing]] [[shared-pkg]]
