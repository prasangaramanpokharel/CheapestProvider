package messages

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// TestMessagesMarkup verifies the platform charges provider cost × margin, while
// logging the real provider cost separately (the revenue basis).
func TestMessagesMarkup(t *testing.T) {
	e, key := prepare(t, 100)
	e.Store.SetMargin(1.30) // 30% markup

	// Provider returns 1,000 in / 2,000 out at 1000/2000 credits per 1M:
	// providerCost = 1000/1e6*1000 + 2000/1e6*2000 = 1 + 4 = 5 credits.
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000},
	}

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	// User is charged 5 × 1.30 = 6.5 credits.
	w, _ := e.Store.GetWalletByUser(t.Context(), userIDFromKey(t, e, key))
	if diff := 100 - w.Balance; diff < 6.49 || diff > 6.51 {
		t.Fatalf("debit = %f, want ~6.5 (cost 5 × margin 1.3)", diff)
	}

	// Usage log records real cost (5) vs charged (6.5) → revenue basis of 1.5.
	u, ok := e.Store.LastUsage()
	if !ok {
		t.Fatal("no usage recorded")
	}
	if u.EstimatedCost < 4.99 || u.EstimatedCost > 5.01 {
		t.Fatalf("estimated_cost = %f, want ~5 (provider cost)", u.EstimatedCost)
	}
	if u.CreditsCharged < 6.49 || u.CreditsCharged > 6.51 {
		t.Fatalf("credits_charged = %f, want ~6.5 (with markup)", u.CreditsCharged)
	}
	if u.CreditsCharged <= u.EstimatedCost {
		t.Fatal("charged must exceed provider cost (positive margin)")
	}
}

// TestMessagesNoMarkupWhenMarginOne confirms margin 1.0 charges exactly cost.
func TestMessagesNoMarkupWhenMarginOne(t *testing.T) {
	e, key := prepare(t, 100)
	e.Store.SetMargin(1.0)
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000},
	}
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	w, _ := e.Store.GetWalletByUser(t.Context(), userIDFromKey(t, e, key))
	if diff := 100 - w.Balance; diff < 4.99 || diff > 5.01 {
		t.Fatalf("debit = %f, want ~5 (no markup)", diff)
	}
}
