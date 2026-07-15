//go:build integration

package integration

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/internal/database"
	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// TestReferralWebhookRewardsBoth: referrer signs up, friend signs up with the
// code, friend tops up (signed webhook) → both credited referral_bonus, plus the
// friend's own top-up. Real DB.
func TestReferralWebhookRewardsBoth(t *testing.T) {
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
	defer referralCleanup(ctx, db)
	st := store.New(db.Pool)

	srv := &v1.Server{
		Store: st, Registry: registry.New(),
		Tokens:        auth.NewTokenManager("ref-secret", time.Hour, time.Hour),
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		Payments:      &helpers.FakePayments{Invoice: payment.Invoice{TrackID: "trk_ref", PaymentURL: "https://pay.mock/trk_ref"}},
		PublicBaseURL: "http://test",
	}
	api := httptest.NewServer(srv.NewRouter())
	defer api.Close()

	// Referrer registers, fetch code.
	referrerEmail := fmt.Sprintf("ref-a-%d@test.local", time.Now().UnixNano())
	_, rBody := doJSON(t, http.MethodPost, api.URL+"/api/v1/auth/register", "", map[string]any{"email": referrerEmail, "password": "password123"})
	var rReg struct {
		User        struct{ ID string } `json:"user"`
		AccessToken string              `json:"access_token"`
	}
	mustJSON(t, rBody, &rReg)
	referrerID, referrerTok := rReg.User.ID, rReg.AccessToken

	_, oBody := doJSON(t, http.MethodGet, api.URL+"/api/v1/referrals", referrerTok, nil)
	var ov struct {
		Code       string  `json:"code"`
		RewardEach float64 `json:"reward_each"`
	}
	mustJSON(t, oBody, &ov)
	if ov.Code == "" {
		t.Fatalf("no referral code: %s", oBody)
	}

	// Friend registers WITH the code, then tops up.
	friendEmail := fmt.Sprintf("ref-b-%d@test.local", time.Now().UnixNano())
	_, fBody := doJSON(t, http.MethodPost, api.URL+"/api/v1/auth/register", "", map[string]any{"email": friendEmail, "password": "password123", "referral_code": ov.Code})
	var fReg struct {
		User        struct{ ID string } `json:"user"`
		AccessToken string              `json:"access_token"`
	}
	mustJSON(t, fBody, &fReg)
	friendID, friendTok := fReg.User.ID, fReg.AccessToken

	status, pBody := doJSON(t, http.MethodPost, api.URL+"/api/v1/payments", friendTok, map[string]any{"amount": 10})
	if status != 201 {
		t.Fatalf("create payment %d: %s", status, pBody)
	}
	var pm struct{ ID string }
	mustJSON(t, pBody, &pm)

	// Signed webhook (FakePayments accepts HMAC == "valid"), status Paid.
	webhook := fmt.Sprintf(`{"track_id":"trk_ref","order_id":%q,"status":"Paid","type":"invoice","amount":10,"currency":"USD"}`, pm.ID)
	req, _ := http.NewRequest(http.MethodPost, api.URL+"/api/v1/payments/webhook", strings.NewReader(webhook))
	req.Header.Set("HMAC", "valid")
	req.Header.Set("Content-Type", "application/json")
	resp, _ := http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("webhook status %d", resp.StatusCode)
	}

	// Friend = 10 (top-up) + reward; referrer = reward.
	var rBal, fBal float64
	db.Pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id=$1`, referrerID).Scan(&rBal)
	db.Pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id=$1`, friendID).Scan(&fBal)
	if rBal != ov.RewardEach {
		t.Fatalf("referrer balance = %v, want %v (referral bonus)", rBal, ov.RewardEach)
	}
	if fBal != 10+ov.RewardEach {
		t.Fatalf("friend balance = %v, want %v (10 topup + %v bonus)", fBal, 10+ov.RewardEach, ov.RewardEach)
	}

	// referral row rewarded.
	var refStatus string
	db.Pool.QueryRow(ctx, `SELECT status FROM referrals WHERE referred_user_id=$1`, friendID).Scan(&refStatus)
	if refStatus != "rewarded" {
		t.Fatalf("referral status = %q, want rewarded", refStatus)
	}

	// Duplicate webhook → no double credit.
	req2, _ := http.NewRequest(http.MethodPost, api.URL+"/api/v1/payments/webhook", strings.NewReader(webhook))
	req2.Header.Set("HMAC", "valid")
	resp2, _ := http.DefaultClient.Do(req2)
	resp2.Body.Close()
	db.Pool.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id=$1`, referrerID).Scan(&rBal)
	if rBal != ov.RewardEach {
		t.Fatalf("referrer double-credited on duplicate webhook: %v", rBal)
	}
}

func referralCleanup(ctx context.Context, db *database.DB) {
	p := "ref-%@test.local"
	db.Pool.Exec(ctx, `ALTER TABLE wallet_transactions DISABLE TRIGGER trg_wallet_tx_immutable`)
	db.Pool.Exec(ctx, `DELETE FROM wallet_transactions WHERE wallet_id IN (SELECT w.id FROM wallets w JOIN users u ON u.id=w.user_id WHERE u.email LIKE $1)`, p)
	db.Pool.Exec(ctx, `ALTER TABLE wallet_transactions ENABLE TRIGGER trg_wallet_tx_immutable`)
	db.Pool.Exec(ctx, `DELETE FROM payment_events WHERE payment_id IN (SELECT p.id FROM payments p JOIN users u ON u.id=p.user_id WHERE u.email LIKE $1)`, p)
	db.Pool.Exec(ctx, `DELETE FROM payments WHERE user_id IN (SELECT id FROM users WHERE email LIKE $1)`, p)
	db.Pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id IN (SELECT id FROM users WHERE email LIKE $1)`, p)
	db.Pool.Exec(ctx, `DELETE FROM wallets WHERE user_id IN (SELECT id FROM users WHERE email LIKE $1)`, p)
	// referrals cascade on user delete.
	db.Pool.Exec(ctx, `DELETE FROM users WHERE email LIKE $1`, p)
}
