// Package database provides the gateway's PostgreSQL (Neon) connection pool.
//
// Per Neon's guidance we use pgx/v5 with pgxpool. Stateless, high-concurrency
// app servers should connect through the pooled (-pooler) endpoint, while
// migrations and workers use the direct endpoint. The DSN itself selects the
// endpoint; this package only manages the client-side pool.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config tunes the client-side connection pool.
type Config struct {
	// DSN is the PostgreSQL connection string (DATABASE_URL / DATABASE_URL_POOLED).
	DSN string
	// MaxConns caps open connections in this pool. Keep the aggregate across all
	// app instances comfortably under Neon's default_pool_size.
	MaxConns int32
	// MinConns keeps a few warm connections to avoid cold-start latency.
	MinConns int32
	// MaxConnLifetime recycles connections so Neon compute restarts and
	// PgBouncer rebalancing don't pin stale connections.
	MaxConnLifetime time.Duration
	// MaxConnIdleTime closes idle connections to release pool slots.
	MaxConnIdleTime time.Duration
}

// DefaultConfig returns sensible pool defaults for a single app instance.
func DefaultConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxConns:        20,
		MinConns:        2,
		MaxConnLifetime: 30 * time.Minute,
		MaxConnIdleTime: 5 * time.Minute,
	}
}

// DB wraps a pgx connection pool.
type DB struct {
	Pool *pgxpool.Pool
}

// New creates and verifies a connection pool from cfg.
func New(ctx context.Context, cfg Config) (*DB, error) {
	if cfg.DSN == "" {
		return nil, fmt.Errorf("database: empty DSN")
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("database: parse DSN: %w", err)
	}

	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns > 0 {
		poolCfg.MinConns = cfg.MinConns
	}
	if cfg.MaxConnLifetime > 0 {
		poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	}
	if cfg.MaxConnIdleTime > 0 {
		poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("database: create pool: %w", err)
	}

	// Fail fast on an unusable connection.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: ping: %w", err)
	}

	return &DB{Pool: pool}, nil
}

// Ping checks connectivity.
func (db *DB) Ping(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

// Close releases all pooled connections.
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}
