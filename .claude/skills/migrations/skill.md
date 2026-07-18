# Skill: Migrations

Goose migrations, embedded in the binary and applied in-process. Direct Neon endpoint only.

## Files
`internal/migrate/migrations/NNNNNN_name.sql` — one file per migration in goose combined format (`-- +goose Up` / `-- +goose Down`; wrap `$`-quoted function bodies in `-- +goose StatementBegin/End`). Embedded via `//go:embed`, so no SQL ships loose on the deploy host.

## Runner (`gateway migrate`)
```bash
./gateway migrate up       # apply pending (tracked in goose_db_version)
./gateway migrate status   # applied vs pending
./gateway migrate down     # revert most recent
```
Connects to `$DATABASE_URL` (direct endpoint) in-process — no psql or shell script. `make migrate` / `make migrate-status` build the binary then call it. A one-time bridge (`internal/migrate/bridge.go`) seeds `goose_db_version` from the legacy `schema_migrations` table so a database migrated by the old runner is not re-run.

## Authoring rules
- Idempotent seeds: `ON CONFLICT DO NOTHING` / guard with `NOT EXISTS`.
- Always write the `-- +goose Down` section.
- Conventions (see [[database]]): uuidv7 PK, timestamptz, `set_updated_at` trigger on mutable tables, FKs + indexes, enums for fixed sets, partial unique index for "one active".
- Never edit an already-applied migration — add a new one.
- DDL is transactional in Postgres; but `ALTER TYPE ... ADD VALUE` can't run in a tx block — put it in its own migration with `-- +goose NO TRANSACTION`.

## Verify after applying
`./gateway migrate status`, then `psql "$DATABASE_URL" -c "\dt"` and check constraints/indexes.

## Related
[[database]] [[postgres]] [[billing]]
