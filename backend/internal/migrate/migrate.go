// Package migrate applies the gateway's database schema using goose with the
// migration SQL embedded in the binary. No psql or shell script is required on
// the deploy host: `gateway migrate up` runs everything in-process.
package migrate

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const dialect = "postgres"

// provider builds a goose provider over the embedded migrations bound to db.
func provider(db *pgxpool.Pool) (*goose.Provider, error) {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("migrate: embed: %w", err)
	}
	sqlDB := stdlib.OpenDBFromPool(db)
	store, err := goose.NewProvider(goose.DialectPostgres, sqlDB, sub,
		goose.WithAllowOutofOrder(true))
	if err != nil {
		return nil, fmt.Errorf("migrate: provider: %w", err)
	}
	return store, nil
}

// Up applies all pending migrations. It first bridges any state recorded by the
// legacy shell runner (schema_migrations) so an already-migrated database is not
// re-run.
func Up(ctx context.Context, db *pgxpool.Pool) error {
	if err := bridgeLegacyState(ctx, db); err != nil {
		return err
	}
	p, err := provider(db)
	if err != nil {
		return err
	}
	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}

// Down rolls back the most recently applied migration.
func Down(ctx context.Context, db *pgxpool.Pool) error {
	p, err := provider(db)
	if err != nil {
		return err
	}
	if _, err := p.Down(ctx); err != nil {
		return fmt.Errorf("migrate down: %w", err)
	}
	return nil
}

// Status prints applied vs pending migrations.
func Status(ctx context.Context, db *pgxpool.Pool) (string, error) {
	p, err := provider(db)
	if err != nil {
		return "", err
	}
	st, err := p.Status(ctx)
	if err != nil {
		return "", fmt.Errorf("migrate status: %w", err)
	}
	out := ""
	for _, s := range st {
		state := "pending"
		if s.State == goose.StateApplied {
			state = "applied"
		}
		out += fmt.Sprintf("%-8s %s\n", state, s.Source.Path)
	}
	return out, nil
}
