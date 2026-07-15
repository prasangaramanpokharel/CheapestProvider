package billing

import (
	"testing"

	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// These exercise ledger accounting semantics through the datastore contract.

func TestDebitRecordsSignedLedgerEntry(t *testing.T) {
	m := helpers.NewMemStore()
	u, err := m.CreateUser(t.Context(), "b@test.local", "hash", nil)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	m.SetBalance(u.ID, 10)

	txn, err := m.DebitWallet(t.Context(), store.DebitParams{
		UserID: u.ID, Amount: 2.5, Type: "usage", Description: "test",
	})
	if err != nil {
		t.Fatalf("debit: %v", err)
	}
	if txn.Amount != -2.5 {
		t.Fatalf("ledger amount = %v, want -2.5 (debit is negative)", txn.Amount)
	}
	if txn.BalanceAfter != 7.5 {
		t.Fatalf("balance_after = %v, want 7.5", txn.BalanceAfter)
	}

	w, _ := m.GetWalletByUser(t.Context(), u.ID)
	if w.Balance != 7.5 || w.LifetimeSpent != 2.5 {
		t.Fatalf("wallet after debit = %+v", w)
	}
}

func TestDebitInsufficientFunds(t *testing.T) {
	m := helpers.NewMemStore()
	u, _ := m.CreateUser(t.Context(), "c@test.local", "hash", nil)
	m.SetBalance(u.ID, 1)
	_, err := m.DebitWallet(t.Context(), store.DebitParams{UserID: u.ID, Amount: 5, Type: "usage"})
	if err != store.ErrInsufficientFunds {
		t.Fatalf("err = %v, want ErrInsufficientFunds", err)
	}
	// Balance unchanged after a rejected debit.
	w, _ := m.GetWalletByUser(t.Context(), u.ID)
	if w.Balance != 1 {
		t.Fatalf("balance changed on failed debit: %v", w.Balance)
	}
}

func TestDebitUnknownWallet(t *testing.T) {
	m := helpers.NewMemStore()
	_, err := m.DebitWallet(t.Context(), store.DebitParams{UserID: "nope", Amount: 1, Type: "usage"})
	if err != store.ErrNotFound {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
