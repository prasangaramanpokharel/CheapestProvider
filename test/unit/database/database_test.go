package database

import (
	"context"
	"errors"
	"testing"

	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// Sentinel errors must be distinct so handlers can map them to HTTP codes.
func TestStoreSentinelsDistinct(t *testing.T) {
	all := []error{store.ErrNotFound, store.ErrDuplicate, store.ErrInsufficientFunds}
	for i := range all {
		if all[i] == nil {
			t.Fatalf("sentinel %d is nil", i)
		}
		for j := range all {
			if i != j && errors.Is(all[i], all[j]) {
				t.Fatalf("sentinels %d and %d are not distinct", i, j)
			}
		}
	}
}

// Repository-level invariants via the datastore contract (in-memory reference):
// unique email, cascade-free soft delete, and context cancellation.
func TestUniqueEmailConstraint(t *testing.T) {
	m := helpers.NewMemStore()
	if _, err := m.CreateUser(t.Context(), "dup@x.z", "h", nil); err != nil {
		t.Fatalf("first create: %v", err)
	}
	_, err := m.CreateUser(t.Context(), "dup@x.z", "h", nil)
	if !errors.Is(err, store.ErrDuplicate) {
		t.Fatalf("err = %v, want ErrDuplicate", err)
	}
}

func TestSoftDeleteHidesUser(t *testing.T) {
	m := helpers.NewMemStore()
	u, _ := m.CreateUser(t.Context(), "del@x.z", "h", nil)
	if err := m.DeleteUser(t.Context(), u.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := m.GetUserByID(t.Context(), u.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleted user still visible: %v", err)
	}
}

func TestContextCancellationPropagates(t *testing.T) {
	m := helpers.NewMemStore()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.CreateUser(ctx, "c@x.z", "h", nil); err == nil {
		t.Fatal("expected cancellation error")
	}
}

func TestInjectedDatabaseFailure(t *testing.T) {
	m := helpers.NewMemStore()
	m.ForceErr = errors.New("db down")
	if _, err := m.GetUserByID(t.Context(), "any"); err == nil {
		t.Fatal("expected injected failure")
	}
}
