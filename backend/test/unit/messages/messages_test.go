package messages

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/auth"
	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// prepare returns an env with a registered user, api key, priced model, and funds.
func prepare(t *testing.T, balance float64) (*helpers.TestEnv, string) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "msg@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	// 1000 credits/1M input, 2000/1M output -> with 10 in / 5 out = 0.01 + 0.01 = 0.02.
	e.Store.AddModel("gpt-priced", "openai", 1000, 2000)
	e.Store.SetBalance(userID, balance)
	return e, key
}

func TestMessagesSuccessAndBilling(t *testing.T) {
	e, key := prepare(t, 10)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)

	var resp struct {
		Type    string `json:"type"`
		Role    string `json:"role"`
		Content []struct {
			Type, Text string
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	helpers.Decode(t, body, &resp)
	if resp.Type != "message" || resp.Role != "assistant" {
		t.Fatalf("bad envelope: %s", body)
	}
	if len(resp.Content) == 0 || resp.Content[0].Text != "ok" {
		t.Fatalf("content: %s", body)
	}
	if resp.Usage.InputTokens != 10 || resp.Usage.OutputTokens != 5 {
		t.Fatalf("usage accounting wrong: %+v", resp.Usage)
	}

	// Billing side effects: one ledger + one usage row; balance debited ~0.02.
	if e.Store.LedgerCount() != 1 {
		t.Fatalf("ledger rows = %d, want 1", e.Store.LedgerCount())
	}
	if e.Store.UsageCount() != 1 {
		t.Fatalf("usage rows = %d, want 1", e.Store.UsageCount())
	}
}

func TestMessagesContentBlocks(t *testing.T) {
	e, key := prepare(t, 10)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.MessageRequestWithBlocks("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)
}

func TestMessagesRequiresAPIKey(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), nil,
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusUnauthorized, status, body)
}

func TestMessagesValidation(t *testing.T) {
	e, key := prepare(t, 10)
	// Missing model / messages.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key), map[string]any{
		"max_tokens": 10,
	})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
	helpers.AssertErrorCode(t, body, "bad_request")

	// Malformed JSON.
	status, body = helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key), fixtures.MalformedJSON)
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
}

func TestMessagesUnknownModelRejected(t *testing.T) {
	e, key := prepare(t, 10)
	// Model not in catalog -> rejected with a clear message, no provider call.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("totally-unknown-model"))
	helpers.AssertStatus(t, http.StatusNotFound, status, body)
	helpers.AssertErrorCode(t, body, "model_not_available")
	// No provider call -> no debit and no usage row.
	if e.Store.LedgerCount() != 0 {
		t.Fatalf("unexpected debit for unavailable model")
	}
	if e.Store.UsageCount() != 0 {
		t.Fatalf("usage rows = %d, want 0", e.Store.UsageCount())
	}
}

func TestMessagesProviderFailure(t *testing.T) {
	e, key := prepare(t, 10)
	e.Provider.Err = fmt.Errorf("upstream exploded")
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusBadGateway, status, body)
	helpers.AssertErrorCode(t, body, "provider_error")
	// Failed request: no charge, but an error usage row is written.
	if e.Store.LedgerCount() != 0 {
		t.Fatal("charged despite provider failure")
	}
	if e.Store.UsageCount() != 1 {
		t.Fatalf("error usage not logged: %d", e.Store.UsageCount())
	}
}

func TestMessagesInsufficientFunds(t *testing.T) {
	e, key := prepare(t, 0) // no credits
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusPaymentRequired, status, body)
	helpers.AssertErrorCode(t, body, "insufficient_funds")
}

func TestMessagesTokenAccountingProvider(t *testing.T) {
	e, key := prepare(t, 10)
	e.Provider.Resp = provider.ChatResponse{
		ID: "r", Model: "m", Content: "hi",
		Usage: provider.Usage{PromptTokens: 1000, CompletionTokens: 2000, TotalTokens: 3000},
	}
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(key),
		fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)
	// cost = 1000/1e6*1000 + 2000/1e6*2000 = 1 + 4 = 5 credits.
	w, _ := e.Store.GetWalletByUser(t.Context(), userIDFromKey(t, e, key))
	if diff := 10 - w.Balance; diff < 4.99 || diff > 5.01 {
		t.Fatalf("debit = %f, want ~5 (balance %f)", diff, w.Balance)
	}
}

// userIDFromKey resolves the owning user id for an api key via the store.
func userIDFromKey(t *testing.T, e *helpers.TestEnv, key string) string {
	t.Helper()
	// The mock user is the only one; find via /auth is overkill — use store auth.
	u, _, err := e.Store.AuthenticateAPIKey(t.Context(), auth.HashAPIKey(key))
	if err != nil {
		t.Fatalf("auth key: %v", err)
	}
	return u.ID
}
