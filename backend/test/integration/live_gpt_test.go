//go:build live

// Live smoke test against the real OpenAI API.
// Run with:  go test -tags=live ./test/integration/... -run TestLiveGPT
// Requires a valid GPT_API_KEY; skipped otherwise.
package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/provider/openai"
)

func TestLiveGPT(t *testing.T) {
	key := os.Getenv("GPT_API_KEY")
	if key == "" {
		t.Skip("GPT_API_KEY not set; skipping live test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := openai.New(key, os.Getenv("OPENAI_BASE_URL"))
	resp, err := client.CreateMessage(ctx, provider.ChatRequest{
		Model:     "gpt-4o-mini",
		Messages:  []provider.Message{{Role: "user", Content: "Reply with the single word: pong"}},
		MaxTokens: 16,
	})
	if err != nil {
		t.Fatalf("live GPT call failed (is GPT_API_KEY valid?): %v", err)
	}
	if resp.Content == "" {
		t.Fatal("empty content from live GPT")
	}
	t.Logf("live GPT responded: %q (tokens in=%d out=%d)",
		resp.Content, resp.Usage.PromptTokens, resp.Usage.CompletionTokens)
}
