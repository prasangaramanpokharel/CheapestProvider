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

## Adding a provider
1. `internal/provider/<name>/<name>.go` implementing `Provider`.
2. Constructor `New(apiKey, baseURL)` — **baseURL injectable** (tests point at `httptest`).
3. Translate normalized request → provider wire format and back; map non-200 to a Go error.
4. Register in `cmd/gateway/main.go`: `reg.Register(<name>.New(cfg.<X>APIKey, ...))`.
5. Seed provider/model/pricing rows (see [[migrations]], [[billing]]).
6. Unit-test against a mock server in `test/unit/provider` (retries, timeout, ctx cancel, error mapping, empty response).

## Existing
- `openai/` — Chat Completions (`/v1/chat/completions`), Bearer auth, 60s timeout. Only wired provider today; catalog has 7 (anthropic/gemini/deepseek/qwen/grok/kimi = data only).

## Related
[[api]] [[anthropic]] [[billing]] [[testing]] [[architecture]]
