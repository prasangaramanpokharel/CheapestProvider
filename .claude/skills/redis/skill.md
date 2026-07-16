# Skill: Redis / Upstash cache (`internal/cache`)

Provider: **Upstash** (TLS). Client: **go-redis/v9**.

## Connect
- `cache.New(ctx, os.Getenv("REDIS_URL"))` → parses with `redis.ParseURL`, `Ping`s, returns `*cache.Client` (embeds `*redis.Client`).
- `REDIS_URL` uses `rediss://` (TLS auto-enabled by the scheme — no manual `tls.Config`). Local dev may use `redis://`.

## Usage
```go
c.Set(ctx, key, val, ttl)          // ttl 0 = no expiry
v, err := c.Get(ctx, key).Result() // errors.Is(err, redis.Nil) == cache miss
c.Del(ctx, key)
```

## Cache design (intended, largely TODO)
- Prompt cache, response cache, image cache, dedup — key by sha256 of canonical request.
- Always check cache before calling a provider; TTL per cache type; invalidate on writes.
- On Redis outage, **fall back** to the provider (never fail the request because cache is down).

## Testing
Use `miniredis` (in-memory) — never a real Redis in unit tests. Pattern in `test/unit/cache`: `miniredis.Run()` → `cache.New(ctx, "redis://"+mr.Addr())`; `mr.FastForward(d)` to test TTL. See [[testing]].

## Related
[[cache]] [[architecture]] [[testing]]
