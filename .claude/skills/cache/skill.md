# Skill: Caching strategy

What to cache and how, on top of the Redis client ([[redis]]).

## Cache types (planned)
- **Prompt cache** — provider-native prompt caching (Anthropic cache_control); pricing has `cache_read_cost`/`cache_write_cost`.
- **Response cache** — full response keyed by sha256 of the canonical request (model + messages + params). Serve identical requests without hitting a provider.
- **Image cache** — object storage refs / processed images.
- **Dedup** — collapse concurrent identical in-flight requests (single-flight).

## Invariants
- Before any provider call, check the response cache; a hit **must not** call the provider (assert this in tests).
- TTL per type; explicit invalidation on relevant writes.
- Cache is best-effort: Redis errors → log + fall back to provider, never 5xx the user.
- Track cache-hit ratio (dashboard metric; target >80%).

## Key building
`sha256(model + "\n" + normalizedMessages + params)` → hex. Keep hashing allocation-free (see `BenchmarkPromptHash`).

## Status
- **Response cache — wired.** `chat.attempt()` (`internal/api/v1/chat/route.go`)
  checks `core.ResponseCache` before every provider call, keyed by
  `cache.ResponseKey(req)`; a hit bills via `bill()` (full metered price, zero
  provider cost) and skips the provider. Misses are stored with `ResponseCacheTTL`
  (default 5m). Streams are never cached. Nil `Cache` disables it.
- **Dedup — wired.** `createMessage()` collapses concurrent identical cacheable
  requests through a `singleflight.Group` (`providerFlight`).
- **Prompt cache — partial.** Pricing carries `cache_read_cost`; billing credits
  provider-side prompt-cache reads (R2 in `billing.go`). No gateway-managed
  prompt cache beyond that.
- **Image cache — TODO.** Not yet built.

Client + tests live in `internal/cache`; response-cache behavior is covered in
`test/unit/cache`.

## Related
[[redis]] [[provider]] [[billing]] [[testing]]
