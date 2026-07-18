//go:build integration

// Package integration holds end-to-end tests that require a live database.
// This file covers R1: when a model slug is served by more than one provider,
// GetModelBySlug must resolve to the cheapest routable option. Skipped when
// DATABASE_URL is not set.
package integration

import (
	"context"
	"os"
	"testing"

	"github.com/prasanga/ai-gateway/internal/database"
	"github.com/prasanga/ai-gateway/internal/store"
)

// TestCheapestProviderRouting seeds one slug behind two providers at different
// prices and asserts the resolver picks the cheaper one.
func TestCheapestProviderRouting(t *testing.T) {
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

	const slug = "r1-route-test"
	var cheapID, pricyID, cheapProv, pricyProv string

	// Two providers; the "pricy" one has lower (preferred) priority to prove
	// price wins over priority in the ORDER BY.
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO providers (slug, display_name, priority, enabled) VALUES ('r1-cheap','R1 Cheap',100,true)
		 ON CONFLICT (slug) DO UPDATE SET priority=EXCLUDED.priority RETURNING id`).Scan(&cheapProv); err != nil {
		t.Fatalf("seed cheap provider: %v", err)
	}
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO providers (slug, display_name, priority, enabled) VALUES ('r1-pricy','R1 Pricy',1,true)
		 ON CONFLICT (slug) DO UPDATE SET priority=EXCLUDED.priority RETURNING id`).Scan(&pricyProv); err != nil {
		t.Fatalf("seed pricy provider: %v", err)
	}

	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO models (provider_id, slug, display_name, enabled) VALUES ($1,$2,'R1 Cheap Model',true) RETURNING id`,
		cheapProv, slug).Scan(&cheapID); err != nil {
		t.Fatalf("seed cheap model: %v", err)
	}
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO models (provider_id, slug, display_name, enabled) VALUES ($1,$2,'R1 Pricy Model',true) RETURNING id`,
		pricyProv, slug).Scan(&pricyID); err != nil {
		t.Fatalf("seed pricy model: %v", err)
	}

	// Cheap: blended 900; Pricy: blended 3000.
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO model_pricing (model_id, input_cost, output_cost) VALUES ($1, 300, 600)`, cheapID); err != nil {
		t.Fatalf("seed cheap pricing: %v", err)
	}
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO model_pricing (model_id, input_cost, output_cost) VALUES ($1, 1000, 2000)`, pricyID); err != nil {
		t.Fatalf("seed pricy pricing: %v", err)
	}

	defer func() {
		_, _ = db.Pool.Exec(ctx, `DELETE FROM model_pricing WHERE model_id IN ($1,$2)`, cheapID, pricyID)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM models WHERE id IN ($1,$2)`, cheapID, pricyID)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM providers WHERE slug IN ('r1-cheap','r1-pricy')`)
	}()

	route, err := st.GetModelBySlug(ctx, slug)
	if err != nil {
		t.Fatalf("GetModelBySlug: %v", err)
	}
	if route.ProviderSlug != "r1-cheap" {
		t.Fatalf("routed to %q, want r1-cheap (cheaper blended cost must win over priority)", route.ProviderSlug)
	}
	if route.InputCost != 300 || route.OutputCost != 600 {
		t.Fatalf("pricing = %v/%v, want 300/600 (cheap provider's row)", route.InputCost, route.OutputCost)
	}

	// Disabling the cheap model must fail it over to the pricier enabled one.
	if _, err := db.Pool.Exec(ctx, `UPDATE models SET enabled=false WHERE id=$1`, cheapID); err != nil {
		t.Fatalf("disable cheap model: %v", err)
	}
	route, err = st.GetModelBySlug(ctx, slug)
	if err != nil {
		t.Fatalf("GetModelBySlug after disable: %v", err)
	}
	if route.ProviderSlug != "r1-pricy" || !route.Enabled {
		t.Fatalf("after disabling cheap, routed to %q enabled=%v, want r1-pricy enabled", route.ProviderSlug, route.Enabled)
	}
}
