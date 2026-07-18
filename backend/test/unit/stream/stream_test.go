package stream

import (
	"net/http"
	"strings"
	"testing"

	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// The streaming endpoint requires an API key and, with credit, emits an
// Anthropic SSE sequence.
func TestStreamRequiresAPIKey(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages/stream"), nil, fixtures.ValidMessageRequest("gpt-4o"))
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}

func TestStreamEmitsSSE(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "stream@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	e.Store.AddModel("gpt-priced", "openai", 1000, 2000)
	e.Store.SetBalance(userID, 10)

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages/stream"), helpers.APIKey(key), fixtures.ValidMessageRequest("gpt-priced"))
	helpers.AssertStatus(t, http.StatusOK, status, body)
	for _, want := range []string{"event: message_start", "event: content_block_delta", "event: message_stop"} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("missing %q in SSE stream: %s", want, body)
		}
	}
}
