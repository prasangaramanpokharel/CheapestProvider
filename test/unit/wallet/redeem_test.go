package wallet

import (
	"errors"
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func newRedeemUser(t *testing.T, st *helpers.MemStore) string {
	t.Helper()
	u, err := st.CreateUser(t.Context(), "redeem-"+t.Name()+"@test.local", "hash", nil)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return u.ID
}

func TestRedeemCodeCreditsWallet(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newRedeemUser(t, st)
	st.AddRedeemCode("ABCD-EFGH", 25, "", nil)

	txn, err := st.RedeemCode(t.Context(), userID, "ABCD-EFGH")
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}
	if txn.Amount != 25 || txn.BalanceAfter != 25 {
		t.Fatalf("amount=%v balance=%v, want 25/25", txn.Amount, txn.BalanceAfter)
	}
	if _, err := st.RedeemCode(t.Context(), userID, "ABCD-EFGH"); !errors.Is(err, store.ErrCodeClaimed) {
		t.Fatalf("second claim err = %v, want ErrCodeClaimed", err)
	}
}

func TestRedeemCodeExpired(t *testing.T) {
	st := helpers.NewMemStore()
	userID := newRedeemUser(t, st)
	past := time.Now().Add(-time.Hour)
	st.AddRedeemCode("OLD-CODE", 10, "", &past)
	st.AddRedeemCode("OFF-CODE", 10, "disabled", nil)

	if _, err := st.RedeemCode(t.Context(), userID, "OLD-CODE"); !errors.Is(err, store.ErrCodeExpired) {
		t.Fatalf("expired err = %v, want ErrCodeExpired", err)
	}
	if _, err := st.RedeemCode(t.Context(), userID, "OFF-CODE"); !errors.Is(err, store.ErrCodeExpired) {
		t.Fatalf("disabled err = %v, want ErrCodeExpired", err)
	}
	if _, err := st.RedeemCode(t.Context(), userID, "NO-SUCH"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unknown err = %v, want ErrNotFound", err)
	}
}
