package usage

import (
	"context"
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// InsertUsageLog is exercised indirectly by /messages; here we cover the
// datastore contract directly (success + context cancellation).
func TestInsertUsageLog(t *testing.T) {
	m := helpers.NewMemStore()
	id, err := m.InsertUsageLog(t.Context(), store.UsageParams{
		UserID: "u1", PromptTokens: 10, CompletionTokens: 5, RequestStatus: "success",
	})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	if id == "" {
		t.Fatal("no usage id returned")
	}
	if m.UsageCount() != 1 {
		t.Fatalf("usage count = %d", m.UsageCount())
	}
}

func TestInsertUsageLogContextCancelled(t *testing.T) {
	m := helpers.NewMemStore()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := m.InsertUsageLog(ctx, store.UsageParams{UserID: "u1", RequestStatus: "success"})
	if err == nil {
		t.Fatal("expected error on cancelled context")
	}
}

// The public /usage endpoints are not implemented yet; assert the stable 501
// contract so these become real tests when the feature lands.
func TestUsageEndpointsStubbed(t *testing.T) {
	e := helpers.NewTestEnv(t)
	for _, path := range []string{"/api/v1/usage", "/api/v1/usage/daily", "/api/v1/usage/monthly"} {
		status, _ := helpers.Do(t, http.MethodGet, e.URL(path), nil, nil)
		helpers.AssertStatus(t, http.StatusNotImplemented, status, nil)
	}
}
