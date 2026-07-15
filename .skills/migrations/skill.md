# Skill: Migrations

Plain numbered SQL applied by a dependency-free runner. Direct Neon endpoint only.

## Files
`migrations/NNNNNN_name.up.sql` + `.down.sql`. Current: 0001 helpers/settings, 0002 identity, 0003 wallets+ledger, 0004 ai_catalog, 0005 usage, 0006 payments, 0007 seed_settings, 0008 auth, 0009 seed_catalog.

## Runner (`scripts/migrate.sh`)
```bash
./scripts/migrate.sh up       # apply pending (tracked in schema_migrations)
./scripts/migrate.sh status   # applied vs pending
./scripts/migrate.sh down     # revert most recent
```
Uses `$DATABASE_URL` (direct), each file in `--single-transaction` with `ON_ERROR_STOP`. `make migrate` / `make migrate-status`.

## Authoring rules
- Idempotent seeds: `ON CONFLICT DO NOTHING` / guard with `NOT EXISTS`.
- Always write a matching `.down.sql`.
- Conventions (see [[database]]): uuidv7 PK, timestamptz, `set_updated_at` trigger on mutable tables, FKs + indexes, enums for fixed sets, partial unique index for "one active".
- Never edit an already-applied migration — add a new one.
- DDL is transactional in Postgres; but `ALTER TYPE ... ADD VALUE` can't run in a tx block — put it alone.

## Verify after applying
`psql "$DATABASE_URL" -c "\dt"` and check constraints/indexes.

## Related
[[database]] [[postgres]] [[billing]]
