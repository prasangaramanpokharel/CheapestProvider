# Skill: Testing

Layered, hermetic by default. Full guide: `test/README.md`.

## Structure
```
test/unit/{auth,api_keys,billing,cache,database,middleware,provider,router,usage,wallet,models,messages,stream}
test/integration/   (build tag `integration`, needs DATABASE_URL)
test/benchmark/      (benchmarks + load harness, tag `load`)
test/fixtures/       (sample payloads)
test/helpers/        (MemStore, NewTestEnv, HTTP helpers)
```
One module per subdir; package name = dir. Never mix unrelated tests.

## Key helpers (`test/helpers`)
- `NewTestEnv(t)` → httptest server over `MemStore` + mock provider (registered `openai`). No DB/network.
- `MemStore` — in-memory `api/v1.Datastore` with real logic + fault injection (`ForceErr`, ctx cancel), `AddModel`, `SetBalance`, `LedgerCount`, `UsageCount`.
- `Do(t, method, url, headers, body)`, `Bearer`, `APIKey`, `AssertStatus`, `AssertErrorCode`, `RegisterUser`, `CreateAPIKey`.
- `fixtures`: `ValidMessageRequest`, `MessageRequestWithBlocks`, `MalformedJSON`, `SQLInjectionEmail`.

## Rules
- Unit tests: **no DB, no network**. Mock providers via `httptest`; Redis via `miniredis`.
- Cover success + validation + edge/nil/empty + invalid id/JSON + permission + timeout + ctx cancellation.
- Stubbed endpoints: assert the `501` contract (becomes real when implemented).
- Real DB tests go in `test/integration` (tag `integration`); clean up rows (disable ledger immutability trigger to delete).
- Live provider test: `test/integration` tag `live`, needs valid `GPT_API_KEY`.

## Commands
`make test-unit | cover | bench | load | test-integration | test-live`.

## Related
[[go]] [[api]] [[database]] [[provider]] [[security]]
