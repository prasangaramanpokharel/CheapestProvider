# Tests

Layered so fast feedback stays offline and slow/external checks are opt-in.

```
test/
├── unit/            # fast, no DB, no network — always run
│   ├── auth/        api_keys/  billing/  cache/     database/
│   ├── middleware/  provider/  router/   usage/     wallet/
│   ├── models/      messages/  stream/
├── integration/     # DB + HTTP end-to-end (build-tagged, gated by env)
├── benchmark/       # Go benchmarks + load harness
├── fixtures/        # reusable sample payloads
└── helpers/         # in-memory datastore, test-server builder, HTTP helpers
```

## How it's built

- **`helpers.MemStore`** — an in-memory implementation of the `api/v1.Datastore`
  interface with real logic (wallet debit, ledger, unique email) and fault
  injection (`ForceErr`, context cancellation). Lets handler/middleware tests run
  with **no database**.
- **`helpers.NewTestEnv`** — spins up the real router + middleware over `MemStore`
  and a **mock provider** (registered as `openai`), returning an `httptest.Server`.
- **`fixtures`** — shared request bodies (valid/malformed/injection).

Every external dependency is mocked: provider APIs via `httptest`, Redis via
`miniredis`. No unit test touches the network or a real datastore.

## Commands

```bash
make test-unit          # all unit modules (offline)
make cover              # coverage of internal/ + pkg/ business logic
make bench              # Go benchmarks (-benchmem)
make load               # concurrent load harness (p50/p95/p99)
make test-integration   # real Neon DB + mock GPT, full flow (loads .env)
make test-live          # real OpenAI call (needs valid GPT_API_KEY)
```

## Coverage (unit only)

| Package | Coverage |
|---|---|
| `provider/registry`, `pkg/httpx` | 100% |
| `internal/auth` | 92% |
| `internal/cache` | 86% |
| `internal/middleware` | 82% |
| `internal/api/v1` (handlers) | 72% |
| `internal/provider/openai` | 53% |
| `internal/store` | via **integration** (real DB) |

## Notes on scope

- Build tags keep integration/live/load tests out of the default `go test ./...`
  run, so CI stays fast and hermetic by default.
- Stubbed endpoints (streaming, payments/webhooks, usage history, admin) have
  tests that assert the current `501` contract; they become real behavioural
  tests as those features land.
- The load harness measures **gateway overhead** (mock provider, in-memory store)
  with bounded client concurrency — it is not a test of Neon or upstream provider
  latency. For distributed load testing use k6/vegeta against a deployed instance.
