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
Client + tests exist; higher-level caches are TODO (endpoints/response-cache not yet wired). Add under `internal/cache` and cover in `test/unit/cache`.

## Related
[[redis]] [[provider]] [[billing]] [[testing]]
