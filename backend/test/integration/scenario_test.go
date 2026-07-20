//go:build integration

package integration

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/database"
	"github.com/prasanga/ai-gateway/internal/provider/openai"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/auth"
)

// TestScenario walks the whole product: user signs up, is blocked without
// credit, an admin tops them up, they use the API (with markup), see it on the
// dashboard, open a support ticket the admin resolves — plus security asserts.
func TestScenario(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.New(ctx, database.DefaultConfig(dsn))
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer db.Close()
	st := store.New(db.Pool)

	// Deferred (not t.Cleanup) so it runs BEFORE db.Close (defers are LIFO).
	var modelID string
	defer func() { scenarioCleanup(ctx, db, modelID) }()

	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"c","model":"gpt-scenario","choices":[{"message":{"role":"assistant","content":"hi"},"finish_reason":"stop"}],"usage":{"prompt_tokens":100,"completion_tokens":50,"total_tokens":150}}`))
	}))
	defer mock.Close()

	reg := registry.New()
	reg.Register(openai.New("test", mock.URL))
	srv := &v1.Server{
		Store: st, Registry: reg,
		Tokens:          auth.NewTokenManager("scenario-secret", time.Hour, time.Hour),
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		DefaultProvider: "openai", PublicBaseURL: "http://test",
	}
	api := httptest.NewServer(srv.NewRouter())
	defer api.Close()

	// Seed catalog: provider + priced model.
	modelSlug := "gpt-scenario"
	var providerID string
	db.Pool.QueryRow(ctx, `INSERT INTO providers (slug,display_name) VALUES ('openai','OpenAI') ON CONFLICT (slug) DO UPDATE SET display_name=EXCLUDED.display_name RETURNING id`).Scan(&providerID)
	db.Pool.QueryRow(ctx, `INSERT INTO models (provider_id,slug,display_name,enabled) VALUES ($1,$2,'Scenario',true) RETURNING id`, providerID, modelSlug).Scan(&modelID)
	db.Pool.Exec(ctx, `INSERT INTO model_pricing (model_id,input_cost,output_cost) VALUES ($1,1000,2000)`, modelID)

	userEmail := fmt.Sprintf("scenario-%d@test.local", time.Now().UnixNano())
	adminEmail := fmt.Sprintf("scenario-adm-%d@test.local", time.Now().UnixNano())
	var userID string

	// 1. Register + login + me.
	_, body := doJSON(t, http.MethodPost, api.URL+"/api/v1/auth/register", "", map[string]any{"email": userEmail, "password": "password123"})
	var reg1 struct {
		User        struct{ ID string } `json:"user"`
		AccessToken string              `json:"access_token"`
	}
	mustJSON(t, body, &reg1)
	userID = reg1.User.ID
	userTok := reg1.AccessToken
	if status, _ := doJSON(t, http.MethodGet, api.URL+"/api/v1/auth/me", userTok, nil); status != 200 {
		t.Fatalf("me status %d", status)
	}

	// 2. Create an API key.
	status, body := doJSON(t, http.MethodPost, api.URL+"/api/v1/api-keys", userTok, map[string]any{"name": "k"})
	if status != 201 {
		t.Fatalf("create key %d: %s", status, body)
	}
	var key struct{ Plain string }
	mustJSON(t, body, &key)

	// 3. No credit → 402 (pre-check, no provider call wasted).
	msgReq := map[string]any{"model": modelSlug, "max_tokens": 64, "messages": []map[string]any{{"role": "user", "content": "hi"}}}
	req, _ := http.NewRequest(http.MethodPost, api.URL+"/api/v1/messages", bytes.NewReader(mustMarshal(t, msgReq)))
	req.Header.Set("x-api-key", key.Plain)
	req.Header.Set("Content-Type", "application/json")
	resp, _ := http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPaymentRequired {
		t.Fatalf("no-credit message status = %d, want 402", resp.StatusCode)
	}

	// 4. Admin registers, is granted admin, credits the user.
	_, body = doJSON(t, http.MethodPost, api.URL+"/api/v1/auth/register", "", map[string]any{"email": adminEmail, "password": "password123"})
	var reg2 struct {
		User        struct{ ID string } `json:"user"`
		AccessToken string              `json:"access_token"`
	}
	mustJSON(t, body, &reg2)
	if _, err := db.Pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE slug='admin' ON CONFLICT DO NOTHING`, reg2.User.ID); err != nil {
		t.Fatalf("grant admin: %v", err)
	}
	adminTok := reg2.AccessToken
	if status, b := doJSON(t, http.MethodPost, api.URL+"/api/v1/admin/credits", adminTok, map[string]any{"user_id": userID, "amount": 50}); status != 200 {
		t.Fatalf("admin credit %d: %s", status, b)
	}

	// 5. Now a message succeeds and is billed with markup.
	req, _ = http.NewRequest(http.MethodPost, api.URL+"/api/v1/messages", bytes.NewReader(mustMarshal(t, msgReq)))
	req.Header.Set("x-api-key", key.Plain)
	req.Header.Set("Content-Type", "application/json")
	resp, _ = http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("paid message status = %d, want 200", resp.StatusCode)
	}
	var bal float64
	db.Pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id=$1`, userID).Scan(&bal)
	if bal >= 50 || bal < 49 {
		t.Fatalf("balance after usage = %f, want ~49.74 (debited with markup)", bal)
	}

	// 6. Dashboard reflects usage.
	status, body = doJSON(t, http.MethodGet, api.URL+"/api/v1/dashboard", userTok, nil)
	var dash struct {
		Usage struct{ Requests int64 } `json:"usage"`
	}
	mustJSON(t, body, &dash)
	if dash.Usage.Requests < 1 {
		t.Fatalf("dashboard usage requests = %d, want >=1", dash.Usage.Requests)
	}

	// 7. Support ticket: user opens, admin replies + resolves.
	status, body = doJSON(t, http.MethodPost, api.URL+"/api/v1/support/tickets", userTok, map[string]any{"subject": "help", "message": "issue"})
	if status != 201 {
		t.Fatalf("create ticket %d: %s", status, body)
	}
	var tk struct{ ID string }
	mustJSON(t, body, &tk)
	if status, _ := doJSON(t, http.MethodPost, api.URL+"/api/v1/admin/tickets/"+tk.ID+"/replies", adminTok, map[string]any{"message": "resolved"}); status != 200 {
		t.Fatalf("admin reply %d", status)
	}
	if status, _ := doJSON(t, http.MethodPatch, api.URL+"/api/v1/admin/tickets/"+tk.ID, adminTok, map[string]any{"status": "resolved"}); status != 200 {
		t.Fatalf("admin status %d", status)
	}

	// 8. Security.
	if status, _ := doJSON(t, http.MethodGet, api.URL+"/api/v1/admin/users", "", nil); status != 401 {
		t.Fatalf("no-auth admin = %d, want 401", status)
	}
	if status, _ := doJSON(t, http.MethodGet, api.URL+"/api/v1/admin/users", userTok, nil); status != 403 {
		t.Fatalf("non-admin admin = %d, want 403", status)
	}

	// Platform ledger reads: unfiltered and type-filtered both hit the enum
	// column, so a bad cast surfaces here against real Postgres.
	if status, b := doJSON(t, http.MethodGet, api.URL+"/api/v1/admin/transactions?limit=5", adminTok, nil); status != 200 {
		t.Fatalf("admin transactions = %d: %s", status, b)
	}
	if status, b := doJSON(t, http.MethodGet, api.URL+"/api/v1/admin/transactions?type=deposit&limit=5", adminTok, nil); status != 200 {
		t.Fatalf("admin transactions type filter = %d: %s", status, b)
	}
	req, _ = http.NewRequest(http.MethodPost, api.URL+"/api/v1/messages", bytes.NewReader(mustMarshal(t, msgReq)))
	req.Header.Set("x-api-key", "sk-gw-bogus")
	resp, _ = http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("bad api key = %d, want 401", resp.StatusCode)
	}
}

func scenarioCleanup(ctx context.Context, db *database.DB, modelID string) {
	p := "scenario-%@test.local"
	db.Pool.Exec(ctx, `DELETE FROM audit_logs WHERE actor_user_id IN (SELECT id FROM users WHERE email LIKE $1)`, p)
	db.Pool.Exec(ctx, `ALTER TABLE wallet_transactions DISABLE TRIGGER trg_wallet_tx_immutable`)
	db.Pool.Exec(ctx, `DELETE FROM usage_logs WHERE user_id IN (SELECT id FROM users WHERE email LIKE $1)`, p)
	db.Pool.Exec(ctx, `DELETE FROM wallet_transactions WHERE wallet_id IN (SELECT w.id FROM wallets w JOIN users u ON u.id=w.user_id WHERE u.email LIKE $1)`, p)
	db.Pool.Exec(ctx, `ALTER TABLE wallet_transactions ENABLE TRIGGER trg_wallet_tx_immutable`)
	db.Pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id IN (SELECT id FROM users WHERE email LIKE $1)`, p)
	db.Pool.Exec(ctx, `DELETE FROM api_keys WHERE user_id IN (SELECT id FROM users WHERE email LIKE $1)`, p)
	db.Pool.Exec(ctx, `DELETE FROM wallets WHERE user_id IN (SELECT id FROM users WHERE email LIKE $1)`, p)
	// tickets + ticket_messages cascade on user delete.
	db.Pool.Exec(ctx, `DELETE FROM users WHERE email LIKE $1`, p)
	db.Pool.Exec(ctx, `DELETE FROM model_pricing WHERE model_id=$1`, modelID)
	db.Pool.Exec(ctx, `DELETE FROM models WHERE id=$1`, modelID)
}
