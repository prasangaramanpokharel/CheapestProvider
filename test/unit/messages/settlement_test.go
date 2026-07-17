package messages

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// cancelOnReturnProvider cancels the request context immediately before
// returning a successful response — simulating a client that disconnects the
// instant the upstream answers, after the provider call but before billing.
type cancelOnReturnProvider struct {
	resp   provider.ChatResponse
	cancel context.CancelFunc
}

func (p *cancelOnReturnProvider) Name() string { return "openai" }

func (p *cancelOnReturnProvider) CreateMessage(_ context.Context, _ provider.ChatRequest) (provider.ChatResponse, error) {
	p.cancel() // caller has "disconnected"; ctx is now cancelled
	return p.resp, nil
}

// TestSettlementSurvivesClientCancellation locks in the revenue-leak fix: once
// the provider has answered, the wallet debit and usage log must still commit
// even though the request context was cancelled (detached settlement context).
func TestSettlementSurvivesClientCancellation(t *testing.T) {
	st := helpers.NewMemStore()
	user, err := st.CreateUser(t.Context(), "settle@test.local", "hash", nil)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	st.SetBalance(user.ID, 100)
	st.SetMargin(1.30)
	st.AddModel("gpt-priced", "openai", 1000, 2000)

	ctx, cancel := context.WithCancel(context.Background())
	mock := &cancelOnReturnProvider{
		resp: provider.ChatResponse{
			ID: "r", Model: "m", Content: "hi",
			Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000},
		},
		cancel: cancel,
	}
	reg := registry.New()
	reg.Register(mock)

	d := &core.Deps{
		Store:           st,
		Registry:        reg,
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		DefaultProvider: "openai",
	}

	req := provider.ChatRequest{
		Model:     "gpt-priced",
		Messages:  []provider.Message{{Role: "user", Content: "hello"}},
		MaxTokens: 128,
	}
	_, cerr := chat.Process(ctx, d, user.ID, req, chat.Meta{})
	if cerr != nil {
		t.Fatalf("Process returned error despite provider success: %+v", cerr)
	}

	// Billing must have committed on the detached context.
	if st.LedgerCount() != 1 {
		t.Fatalf("ledger rows = %d, want 1 (charge must survive cancellation)", st.LedgerCount())
	}
	if st.UsageCount() != 1 {
		t.Fatalf("usage rows = %d, want 1 (usage log must survive cancellation)", st.UsageCount())
	}
	last, _ := st.LastUsage()
	if last.RequestStatus != "success" {
		t.Fatalf("usage status = %q, want success", last.RequestStatus)
	}
	if last.CreditsCharged < 6.49 || last.CreditsCharged > 6.51 {
		t.Fatalf("charged = %f, want ~6.5 (full price × margin)", last.CreditsCharged)
	}
}
