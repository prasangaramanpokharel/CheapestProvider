// Package benchmark holds Go benchmarks for hot paths. Run with:
//
//	go test -bench=. -benchmem ./test/benchmark/...
package benchmark

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func BenchmarkPasswordHash(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = auth.HashPassword("password123")
	}
}

func BenchmarkPasswordCheck(b *testing.B) {
	hash, _ := auth.HashPassword("password123")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = auth.CheckPassword(hash, "password123")
	}
}

func BenchmarkJWTIssue(b *testing.B) {
	tm := auth.NewTokenManager("secret", time.Hour, time.Hour)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _, _ = tm.IssueAccess("user-123")
	}
}

func BenchmarkJWTParse(b *testing.B) {
	tm := auth.NewTokenManager("secret", time.Hour, time.Hour)
	token, _, _ := tm.IssueAccess("user-123")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = tm.ParseAccess(token)
	}
}

func BenchmarkAPIKeyGenerate(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = auth.GenerateAPIKey()
	}
}

func BenchmarkAPIKeyHash(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = auth.HashAPIKey("sk-gw-0123456789abcdef0123456789abcdef")
	}
}

// BenchmarkPromptHash models prompt-cache key computation.
func BenchmarkPromptHash(b *testing.B) {
	prompt := []byte("You are a helpful assistant. Summarize the following long document ...")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = sha256.Sum256(prompt)
	}
}

func BenchmarkRegistryLookup(b *testing.B) {
	reg := registry.New()
	reg.Register(&helpers.MockProvider{NameStr: "openai"})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = reg.Get("openai")
	}
}

func BenchmarkWalletDebit(b *testing.B) {
	m := helpers.NewMemStore()
	u, _ := m.CreateUser(context.Background(), "bench@x.z", "h", nil)
	m.SetBalance(u.ID, 1e12)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = m.DebitWallet(context.Background(), store.DebitParams{UserID: u.ID, Amount: 0.001, Type: "usage"})
	}
}

func BenchmarkJSONMarshalMessageResponse(b *testing.B) {
	resp := map[string]any{
		"id": "chatcmpl-1", "type": "message", "role": "assistant", "model": "gpt-4o",
		"content":     []map[string]any{{"type": "text", "text": "Hello from the AI Gateway!"}},
		"stop_reason": "end_turn",
		"usage":       map[string]int{"input_tokens": 18, "output_tokens": 6},
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(resp)
	}
}
