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

// The public /usage stub endpoints assert the stable 501 contract.
func TestUsageEndpointsStubbed(t *testing.T) {
	e := helpers.NewTestEnv(t)
	for _, path := range []string{"/api/v1/usage", "/api/v1/usage/monthly"} {
		status, _ := helpers.Do(t, http.MethodGet, e.URL(path), nil, nil)
		helpers.AssertStatus(t, http.StatusNotImplemented, status, nil)
	}
}

func TestUsageDailyAndTopModelsEndpoints(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "usertest@test.local", "password123")

	// Insert mock usage
	_, err := e.Store.InsertUsageLog(t.Context(), store.UsageParams{
		UserID:           userID,
		PromptTokens:     100,
		CompletionTokens: 50,
		CacheReadTokens:  20,
		CacheWriteTokens: 10,
		CreditsCharged:   0.05,
		EstimatedCost:    0.04,
		LatencyMs:        120,
		RequestStatus:    "success",
	})
	if err != nil {
		t.Fatalf("insert usage log: %v", err)
	}

	// 1. Daily usage
	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/usage/daily"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var dailyRes struct {
		Data []any `json:"data"`
	}
	helpers.Decode(t, body, &dailyRes)
	if len(dailyRes.Data) == 0 {
		t.Fatalf("expected daily data array, got: %s", body)
	}

	// 2. Top models
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/usage/top-models"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var topRes struct {
		Data []any `json:"data"`
	}
	helpers.Decode(t, body, &topRes)
}
