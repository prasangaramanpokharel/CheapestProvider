package wallet

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/helpers"
)

func TestWalletBalanceAndTransactions(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "wallet@test.local", "password123")
	e.Store.SetBalance(userID, 42.5)

	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/wallet/balance"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var bal struct {
		Balance float64 `json:"balance"`
	}
	helpers.Decode(t, body, &bal)
	if bal.Balance != 42.5 {
		t.Fatalf("balance = %v, want 42.5", bal.Balance)
	}

	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/wallet"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)

	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/wallet/transactions"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var txns struct {
		Data   []any `json:"data"`
		Limit  int   `json:"limit"`
		Offset int   `json:"offset"`
	}
	helpers.Decode(t, body, &txns)
	if txns.Limit != 50 {
		t.Fatalf("default limit = %d, want 50", txns.Limit)
	}
}

func TestWalletRequiresAuth(t *testing.T) {
	e := helpers.NewTestEnv(t)
	for _, path := range []string{"/api/v1/wallet", "/api/v1/wallet/balance", "/api/v1/wallet/transactions"} {
		status, _ := helpers.Do(t, http.MethodGet, e.URL(path), nil, nil)
		helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
	}
}

func TestWalletTransactionsPagination(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, access := helpers.RegisterUser(t, e, "walletp@test.local", "password123")
	// Oversized limit clamps to MaxLimit (1000); negative offset clamps to 0.
	url := e.URL("/api/v1/wallet/transactions") + "?limit=99999&offset=-5"
	status, body := helpers.Do(t, http.MethodGet, url, helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var out struct {
		Limit, Offset int
	}
	helpers.Decode(t, body, &out)
	if out.Limit != 1000 || out.Offset != 0 {
		t.Fatalf("pagination clamp failed: %+v", out)
	}
}

// TestWalletDebitAccumulates drives billing through repeated priced requests.
func TestWalletDebitAccumulates(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "walletd@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.AddModel("gpt-priced", "openai", 1000, 2000) // 0.02/req at 10in/5out
	e.Store.SetBalance(userID, 1.0)

	for i := 0; i < 3; i++ {
		status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key), map[string]any{
			"model": "gpt-priced", "max_tokens": 16,
			"messages": []map[string]any{{"role": "user", "content": fmt.Sprintf("m%d", i)}},
		})
		helpers.AssertStatus(t, http.StatusOK, status, body)
	}
	if e.Store.LedgerCount() != 3 {
		t.Fatalf("ledger rows = %d, want 3", e.Store.LedgerCount())
	}
	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if diff := 1.0 - w.Balance; diff < 0.059 || diff > 0.061 {
		t.Fatalf("total debit = %f, want ~0.06", diff)
	}
}
