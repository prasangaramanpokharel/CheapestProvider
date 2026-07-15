# Skill: Database (`internal/store`, pgx)

PostgreSQL 18 on Neon. pgxpool. The `store` package is the ONLY place with SQL.

## Connect
- `internal/database.New(ctx, database.DefaultConfig(dsn))` → `*DB{Pool}`; `Ping`; `Close`.
- App uses pooled DSN (`AppDatabaseURL()`); migrations use direct. See [[postgres]].

## Store patterns
- One file per resource: `users.go`, `apikeys.go`, `wallets.go`, `catalog.go`, `usage.go`.
- Query: `pool.QueryRow(ctx, sql, args...).Scan(...)`; rows: `pool.Query` + `defer rows.Close()`.
- Map `pgx.ErrNoRows` → `store.ErrNotFound`. Unique violation via `isUniqueViolation` (pgconn code `23505`) → `store.ErrDuplicate`.
- Nullable columns → scan into pointer fields (`*string`, `*time.Time`); pgx handles NULL.
- Multi-write ops use a tx: `tx, _ := pool.Begin(ctx); defer tx.Rollback(ctx); ...; tx.Commit(ctx)` (e.g. CreateUser+wallet, DebitWallet).
- Always parameterize (`$1`) — never concatenate input (see [[security]]).

## Schema conventions (3NF)
- PK `uuid DEFAULT uuidv7()` (PG18 native, index-local). Money `numeric`. Timestamps `timestamptz DEFAULT now()`.
- `updated_at` auto via `set_updated_at()` trigger on mutable tables.
- Enums for fixed sets; extend with `ALTER TYPE ... ADD VALUE`.
- FKs + indexes on all lookups/filter columns; partial unique indexes for "one active" rows.

## Adding a query
Add method to the right `store/*.go` file AND to the `api/v1.Datastore` interface (so handlers + the in-memory test fake stay in sync). See [[api]], [[testing]].

## Related
[[postgres]] [[migrations]] [[billing]] [[architecture]]
