//go:build integration

// Package integration holds end-to-end tests that require a live database.
// Run with:  go test -tags=integration ./test/integration/...
// Skipped automatically when DATABASE_URL is not set.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/internal/database"
	"github.com/prasanga/ai-gateway/internal/provider/openai"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/internal/store"
)

func TestEndToEndFlow(t *testing.T) {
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

	// Declared up-front so the deferred cleanup — which must run BEFORE db.Close
	// (defers are LIFO) — sees the final ids. t.Cleanup runs after all defers,
	// i.e. after the pool is closed, so we use defer instead.
	var userID, modelID string
	defer func() { cleanup(ctx, t, db, userID, modelID) }()

	// Mock OpenAI upstream.
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-int",
			"model": "gpt-flow-test",
			"choices": [{"message": {"role":"assistant","content":"pong"}, "finish_reason":"stop"}],
			"usage": {"prompt_tokens": 100, "completion_tokens": 50, "total_tokens": 150}
		}`))
	}))
	defer mock.Close()

	reg := registry.New()
	reg.Register(openai.New("test-key", mock.URL))

	srv := &v1.Server{
		Store:           st,
		Registry:        reg,
		Tokens:          auth.NewTokenManager("integration-secret", time.Hour, time.Hour),
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		DefaultProvider: "openai",
	}
	api := httptest.NewServer(srv.NewRouter())
	defer api.Close()

	// Seed catalog: provider + model + pricing (credits per 1e6 tokens).
	// cost = 100/1e6*1000 + 50/1e6*2000 = 0.2 credits.
	modelSlug := "gpt-flow-test"
	var providerID string
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO providers (slug, display_name) VALUES ('openai','OpenAI')
		 ON CONFLICT (slug) DO UPDATE SET display_name = EXCLUDED.display_name RETURNING id`).
		Scan(&providerID); err != nil {
		t.Fatalf("seed provider: %v", err)
	}
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO models (provider_id, slug, display_name, enabled) VALUES ($1,$2,'Flow Test',true) RETURNING id`,
		providerID, modelSlug).Scan(&modelID); err != nil {
		t.Fatalf("seed model: %v", err)
	}
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO model_pricing (model_id, input_cost, output_cost) VALUES ($1, 1000, 2000)`, modelID); err != nil {
		t.Fatalf("seed pricing: %v", err)
	}

	email := fmt.Sprintf("flow-%d@test.local", time.Now().UnixNano())

	// 1. Register.
	status, body := doJSON(t, http.MethodPost, api.URL+"/api/v1/auth/register", "", map[string]any{
		"email": email, "password": "password123",
	})
	if status != http.StatusCreated {
		t.Fatalf("register status = %d: %s", status, body)
	}
	var reg1 struct {
		User        struct{ ID string } `json:"user"`
		AccessToken string              `json:"access_token"`
	}
	mustJSON(t, body, &reg1)
	userID = reg1.User.ID
	if userID == "" || reg1.AccessToken == "" {
		t.Fatalf("missing user id / access token: %s", body)
	}

	// 2. Login (verify the credential works).
	status, body = doJSON(t, http.MethodPost, api.URL+"/api/v1/auth/login", "", map[string]any{
		"email": email, "password": "password123",
	})
	if status != http.StatusOK {
		t.Fatalf("login status = %d: %s", status, body)
	}

	// Credit the wallet so the debit succeeds.
	if _, err := db.Pool.Exec(ctx,
		`UPDATE wallets SET balance = 100, lifetime_earned = 100 WHERE user_id = $1`, userID); err != nil {
		t.Fatalf("credit wallet: %v", err)
	}

	// 3. Create an API key (JWT-authenticated).
	status, body = doJSON(t, http.MethodPost, api.URL+"/api/v1/api-keys", reg1.AccessToken, map[string]any{
		"name": "flow-key",
	})
	if status != http.StatusCreated {
		t.Fatalf("create key status = %d: %s", status, body)
	}
	var keyResp struct {
		Plain string `json:"plain"`
	}
	mustJSON(t, body, &keyResp)
	if keyResp.Plain == "" {
		t.Fatalf("no plaintext key returned: %s", body)
	}

	// 4. Call /messages with the API key -> routes to mock GPT.
	req, _ := http.NewRequest(http.MethodPost, api.URL+"/api/v1/messages", bytes.NewReader(mustMarshal(t, map[string]any{
		"model":      modelSlug,
		"max_tokens": 128,
		"messages":   []map[string]any{{"role": "user", "content": "ping"}},
	})))
	req.Header.Set("x-api-key", keyResp.Plain)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("messages request: %v", err)
	}
	msgBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("messages status = %d: %s", resp.StatusCode, msgBody)
	}
	var msg struct {
		Content []struct{ Text string } `json:"content"`
		Usage   struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	mustJSON(t, msgBody, &msg)
	if len(msg.Content) == 0 || msg.Content[0].Text != "pong" {
		t.Fatalf("unexpected content: %s", msgBody)
	}
	if msg.Usage.InputTokens != 100 || msg.Usage.OutputTokens != 50 {
		t.Fatalf("usage = %+v", msg.Usage)
	}

	// 5. Assert billing side effects. Provider cost is 0.2 credits; the user is
	// charged providerCost × margin_multiplier (markup drives platform revenue).
	var margin float64
	if err := db.Pool.QueryRow(ctx,
		`SELECT (value #>> '{}')::float8 FROM platform_settings WHERE key='margin_multiplier'`).Scan(&margin); err != nil {
		margin = 1.0
	}
	wantDebit := 0.2 * margin

	var balance float64
	if err := db.Pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id=$1`, userID).Scan(&balance); err != nil {
		t.Fatalf("read balance: %v", err)
	}
	if diff := 100.0 - balance; diff < wantDebit-0.01 || diff > wantDebit+0.01 {
		t.Fatalf("wallet debit = %f, want ~%f (cost 0.2 × margin %.2f)", diff, wantDebit, margin)
	}

	// The usage row must record real provider cost < charged (positive margin).
	var estCost, charged float64
	if err := db.Pool.QueryRow(ctx,
		`SELECT estimated_cost, credits_charged FROM usage_logs WHERE user_id=$1 AND request_status='success' LIMIT 1`,
		userID).Scan(&estCost, &charged); err != nil {
		t.Fatalf("read usage row: %v", err)
	}
	if margin > 1.0 && charged <= estCost {
		t.Fatalf("credits_charged (%f) must exceed estimated_cost (%f) with margin %.2f", charged, estCost, margin)
	}

	var ledgerCount, usageCount int
	db.Pool.QueryRow(ctx,
		`SELECT count(*) FROM wallet_transactions t JOIN wallets w ON w.id=t.wallet_id WHERE w.user_id=$1`, userID).
		Scan(&ledgerCount)
	db.Pool.QueryRow(ctx, `SELECT count(*) FROM usage_logs WHERE user_id=$1 AND request_status='success'`, userID).
		Scan(&usageCount)
	if ledgerCount != 1 {
		t.Fatalf("ledger entries = %d, want 1", ledgerCount)
	}
	if usageCount != 1 {
		t.Fatalf("usage logs = %d, want 1", usageCount)
	}
}

// --- helpers ---

func doJSON(t *testing.T, method, url, bearer string, payload any) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader(mustMarshal(t, payload)))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func mustJSON(t *testing.T, data []byte, dst any) {
	t.Helper()
	if err := json.Unmarshal(data, dst); err != nil {
		t.Fatalf("unmarshal %s: %v", data, err)
	}
}

// cleanup removes all rows created by the test (bypassing ledger immutability).
func cleanup(ctx context.Context, t *testing.T, db *database.DB, userID, modelID string) {
	t.Helper()
	if userID != "" {
		_, _ = db.Pool.Exec(ctx, `ALTER TABLE wallet_transactions DISABLE TRIGGER trg_wallet_tx_immutable`)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM usage_logs WHERE user_id=$1`, userID)
		_, _ = db.Pool.Exec(ctx,
			`DELETE FROM wallet_transactions WHERE wallet_id IN (SELECT id FROM wallets WHERE user_id=$1)`, userID)
		_, _ = db.Pool.Exec(ctx, `ALTER TABLE wallet_transactions ENABLE TRIGGER trg_wallet_tx_immutable`)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id=$1`, userID)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM api_keys WHERE user_id=$1`, userID)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM wallets WHERE user_id=$1`, userID)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, userID)
	}
	if modelID != "" {
		_, _ = db.Pool.Exec(ctx, `DELETE FROM model_pricing WHERE model_id=$1`, modelID)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM models WHERE id=$1`, modelID)
	}
}
