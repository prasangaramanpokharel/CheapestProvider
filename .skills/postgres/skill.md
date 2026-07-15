# Skill: Postgres / Neon

Provider: **Neon** (serverless Postgres 18.4). Driver: **pgx/v5** (never lib/pq).

## Connection strings (.env)
- `DATABASE_URL` — **direct** endpoint. Use for migrations, workers, admin, `psql`.
- `DATABASE_URL_POOLED` — `-pooler` (PgBouncer, transaction mode). Use for the stateless app server (high concurrency).
- Params: `sslmode=require` (+ `channel_binding=require` on direct). TLS is mandatory.

## Pooler caveats (transaction mode)
No session state across statements: no `SET`/`LISTEN`/session advisory locks/`WITH HOLD` cursors; qualify schemas or set at role level. Migrations therefore use the **direct** endpoint.

## PG18 features used
- `uuidv7()` for time-ordered PKs (good B-tree locality) — no extension needed.
- `gen_random_uuid()` also available.

## psql
```bash
set -a; . ./.env; set +a
psql "$DATABASE_URL" -c "\dt"
```

## Ops
- Rotate the DB password in the Neon console if it was exposed (see memory [[../../MEMORY]]).
- Pool sizing: keep aggregate app `MaxConns` well under Neon `default_pool_size` (~0.9×max_connections).

## Related
[[database]] [[migrations]] [[security]]
