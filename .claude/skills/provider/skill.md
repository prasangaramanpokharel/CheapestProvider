# Skill: Providers (`internal/provider`)

Provider-agnostic abstraction. Adding a provider must NOT touch business logic.

## Contract
```go
type Provider interface {
    Name() string
    CreateMessage(ctx, ChatRequest) (ChatResponse, error)
}
```
Normalized types: `ChatRequest{Model, System, Messages, MaxTokens, Temperature, Stream}`, `ChatResponse{ID, Model, Content, FinishReason, Usage{Prompt/Completion/Total}}`.

## Registry
`registry.New()` → `Register(p)` / `Get(slug)` / `List()`. Routing resolves model→provider slug via `store.GetModelBySlug`; unknown model falls back to `Server.DefaultProvider` ("openai"). Never branch on provider name in handlers.

## Slug vs upstream wire name
A catalog **slug** is what the user requests and what billing/cache/usage key off.
`models.upstream_model_id` (nullable; null = same as slug) is the model name sent
to the provider on the wire. This lets a branded slug map to a different
provider-facing id — e.g. `deepseek-v4-flash` → `deepseek-chat` for native
DeepSeek, whose API rejects the branded name. `route.go` sends the upstream name
**only to the native provider** (`prov.Name() == rt.providerSlug`); the fallback
aggregator gets the slug verbatim (it brands models under the slug). The client
always sees the requested slug (`resp.Model = req.Model`). A slug shared across
providers (native + Comet) is unified by `GetModelBySlug`, which picks the
cheapest routable option, then lowest provider priority — so identical pricing
makes the native provider (lower priority number) win, giving native-first for
free.

## Failover (two layers)
The chat pipeline fails over on two independent axes; both key off the **model
slug** so billing/pricing/margin are unchanged regardless of which upstream serves.
1. **Provider-level** (`chat/route.go` `providerChain` + `attempt`): for one model,
   try its **native provider first** (fast path), then retry the **same model** on
   `Deps.FallbackProvider` — the OpenAI-compatible aggregator (Comet,
   `FALLBACK_PROVIDER`, default `comet`). Deduped (native==fallback → one call) and
   nil-safe (fallback unregistered/empty → skipped). Only when every provider fails
   does `attempt` return `provider_error`.
2. **Model-level** (`chat/chat.go` `Process` loop): on `provider_error`, fail over
   to the next model in the chain (auto routing, or the free-plan open-pool
   failover). Client/billing errors (disabled model, insufficient funds) are terminal.

## Adding a model (admin, no deploy)
`POST /api/v1/admin/models` (`admin/catalog`): pick `provider_slug`, `slug`,
`display_name`, optional `upstream_model_id`, `input_cost`/`output_cost`,
`enabled`. `store.CreateModel` inserts the model + its first active price in one
tx (ErrNotFound on unknown provider, ErrDuplicate on repeated slug). No code
change or migration needed to add or re-point a model. To make a branded slug
serve natively-first with a Comet safety net, create the same slug under both the
native provider (with `upstream_model_id`) and `comet`, priced identically.

## Adding a provider
1. `internal/provider/<name>/<name>.go` implementing `Provider`.
2. Constructor `New(apiKey, baseURL)` — **baseURL injectable** (tests point at `httptest`).
3. Translate normalized request → provider wire format and back; map non-200 to a Go error.
4. Register in `cmd/gateway/main.go`: `reg.Register(<name>.New(cfg.<X>APIKey, ...))`.
5. Seed provider/model/pricing rows (see [[migrations]], [[billing]]).
6. Unit-test against a mock server in `test/unit/provider` (retries, timeout, ctx cancel, error mapping, empty response).

## Existing
- `openai/` — `New` (OpenAI Chat Completions, Bearer, 60s) and `NewCompatible(slug, key, baseURL, path)`: one adapter backs the whole OpenAI-compatible open pool (deepseek/kimi/qwen/llama/minimax/glm/**comet**), each registered only when its `{SLUG}_API_KEY` is set.
- `anthropic/` — native Anthropic Messages adapter.
- **comet** is the aggregator wired as `FallbackProvider` — it serves many models, so it's the provider-level safety net (see Failover above).

## Related
[[api]] [[anthropic]] [[billing]] [[testing]] [[architecture]]
