package migrate

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// bridgeLegacyState makes goose aware of migrations that the previous shell
// runner already applied. That runner tracked applied versions in a text-keyed
// schema_migrations table (e.g. "000037_kimi_flagship_models"); goose tracks
// them in goose_db_version keyed by the numeric prefix. Without this bridge a
// database migrated by the old runner would look empty to goose and every
// migration would re-run against live tables.
//
// It is a one-time, idempotent no-op once goose owns the state: if there is no
// legacy table, or goose_db_version is already populated, it does nothing.
func bridgeLegacyState(ctx context.Context, db *pgxpool.Pool) error {
	var legacyExists bool
	if err := db.QueryRow(ctx,
		`SELECT to_regclass('public.schema_migrations') IS NOT NULL`).Scan(&legacyExists); err != nil {
		return fmt.Errorf("migrate bridge: probe legacy table: %w", err)
	}
	if !legacyExists {
		return nil
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("migrate bridge: begin: %w", err)
	}
	defer tx.Rollback(ctx)

	// Create goose's version table if goose has never run here.
	if _, err := tx.Exec(ctx,
		`CREATE TABLE IF NOT EXISTS goose_db_version (
			id serial PRIMARY KEY,
			version_id bigint NOT NULL,
			is_applied boolean NOT NULL,
			tstamp timestamp NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("migrate bridge: ensure goose table: %w", err)
	}

	// If goose already has real migration rows (version_id > 0), it owns the
	// state and we must not touch it.
	var gooseRows int
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM goose_db_version WHERE version_id > 0`).Scan(&gooseRows); err != nil {
		return fmt.Errorf("migrate bridge: count goose rows: %w", err)
	}
	if gooseRows > 0 {
		return tx.Commit(ctx)
	}

	// goose requires a baseline version 0 row. goose may have created one already
	// (e.g. a prior status call), so insert only if absent.
	if _, err := tx.Exec(ctx,
		`INSERT INTO goose_db_version (version_id, is_applied)
		 SELECT 0, true
		 WHERE NOT EXISTS (SELECT 1 FROM goose_db_version WHERE version_id = 0)`); err != nil {
		return fmt.Errorf("migrate bridge: baseline row: %w", err)
	}

	rows, err := tx.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("migrate bridge: read legacy versions: %w", err)
	}
	defer rows.Close()

	var versions []int64
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return fmt.Errorf("migrate bridge: scan legacy version: %w", err)
		}
		n, err := numericPrefix(v)
		if err != nil {
			return fmt.Errorf("migrate bridge: %w", err)
		}
		versions = append(versions, n)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("migrate bridge: iterate legacy versions: %w", err)
	}

	for _, v := range versions {
		if _, err := tx.Exec(ctx,
			`INSERT INTO goose_db_version (version_id, is_applied) VALUES ($1, true)`, v); err != nil {
			return fmt.Errorf("migrate bridge: seed version %d: %w", v, err)
		}
	}
	return tx.Commit(ctx)
}

// numericPrefix parses the leading zero-padded integer of a legacy version key
// such as "000037_kimi_flagship_models" into goose's numeric version id.
func numericPrefix(version string) (int64, error) {
	prefix := version
	if i := strings.IndexByte(version, '_'); i >= 0 {
		prefix = version[:i]
	}
	n, err := strconv.ParseInt(prefix, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("bad legacy version %q: %w", version, err)
	}
	return n, nil
}
