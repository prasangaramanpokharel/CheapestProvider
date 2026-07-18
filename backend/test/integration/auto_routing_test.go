//go:build integration

// Package integration holds end-to-end tests that require a live database.
// This file covers auto routing at the store layer: ListAutoModels must return
// open-only candidates for free callers and include premium ones for paid
// callers, cheapest first. Skipped when DATABASE_URL is not set.
package integration

import (
	"context"
	"os"
	"testing"

	"github.com/prasanga/ai-gateway/internal/database"
	"github.com/prasanga/ai-gateway/internal/store"
)

// TestListAutoModels seeds one open and one premium provider (each with a priced
// model) and asserts the open/premium filtering and cheapest-first ordering.
func TestListAutoModels(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}
	ctx := context.Background()

	db, err := database.New(ctx, database.DefaultConfig(dsn))
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer db.Close()
	st := store.New(db.Pool)

	var openProv, premProv, openModel, premModel string

	// One open provider (is_open=true) and one premium (is_open=false). The
	// premium model is cheaper, to prove ordering is by cost, not open-ness.
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO providers (slug, display_name, priority, enabled, is_open)
		 VALUES ('auto-open','Auto Open',100,true,true)
		 ON CONFLICT (slug) DO UPDATE SET is_open=EXCLUDED.is_open RETURNING id`).Scan(&openProv); err != nil {
		t.Fatalf("seed open provider: %v", err)
	}
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO providers (slug, display_name, priority, enabled, is_open)
		 VALUES ('auto-prem','Auto Premium',110,true,false)
		 ON CONFLICT (slug) DO UPDATE SET is_open=EXCLUDED.is_open RETURNING id`).Scan(&premProv); err != nil {
		t.Fatalf("seed premium provider: %v", err)
	}

	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO models (provider_id, slug, display_name, enabled) VALUES ($1,'auto-open-model','Auto Open Model',true) RETURNING id`,
		openProv).Scan(&openModel); err != nil {
		t.Fatalf("seed open model: %v", err)
	}
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO models (provider_id, slug, display_name, enabled) VALUES ($1,'auto-prem-model','Auto Premium Model',true) RETURNING id`,
		premProv).Scan(&premModel); err != nil {
		t.Fatalf("seed premium model: %v", err)
	}

	// Open blended 900; premium blended 300 (cheaper).
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO model_pricing (model_id, input_cost, output_cost) VALUES ($1, 300, 600)`, openModel); err != nil {
		t.Fatalf("seed open pricing: %v", err)
	}
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO model_pricing (model_id, input_cost, output_cost) VALUES ($1, 100, 200)`, premModel); err != nil {
		t.Fatalf("seed premium pricing: %v", err)
	}

	defer func() {
		_, _ = db.Pool.Exec(ctx, `DELETE FROM model_pricing WHERE model_id IN ($1,$2)`, openModel, premModel)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM models WHERE id IN ($1,$2)`, openModel, premModel)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM providers WHERE slug IN ('auto-open','auto-prem')`)
	}()

	// Free tier (includePremium=false): only the open model is a candidate.
	free, err := st.ListAutoModels(ctx, false)
	if err != nil {
		t.Fatalf("ListAutoModels(false): %v", err)
	}
	if !containsSlug(free, "auto-open-model") {
		t.Fatal("free candidates missing the open model")
	}
	if containsSlug(free, "auto-prem-model") {
		t.Fatal("free candidates must not include the premium model")
	}

	// Paid tier (includePremium=true): both are candidates, cheapest first, so
	// the premium model (blended 300) must precede the open one (blended 900).
	paid, err := st.ListAutoModels(ctx, true)
	if err != nil {
		t.Fatalf("ListAutoModels(true): %v", err)
	}
	premIdx, openIdx := indexOfSlug(paid, "auto-prem-model"), indexOfSlug(paid, "auto-open-model")
	if premIdx < 0 || openIdx < 0 {
		t.Fatalf("paid candidates missing a model: prem=%d open=%d", premIdx, openIdx)
	}
	if premIdx > openIdx {
		t.Fatalf("ordering wrong: premium at %d, open at %d; cheaper premium must come first", premIdx, openIdx)
	}
}

func containsSlug(rs []store.ModelRoute, slug string) bool {
	return indexOfSlug(rs, slug) >= 0
}

func indexOfSlug(rs []store.ModelRoute, slug string) int {
	for i, r := range rs {
		if r.Slug == slug {
			return i
		}
	}
	return -1
}
