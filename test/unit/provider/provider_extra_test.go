package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	prov "github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/provider/openai"
)

func req() prov.ChatRequest {
	return prov.ChatRequest{Model: "gpt-4o-mini", Messages: []prov.Message{{Role: "user", Content: "hi"}}}
}

func TestOpenAIContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := openai.New("k", srv.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if _, err := client.CreateMessage(ctx, req()); err == nil {
		t.Fatal("expected timeout/cancellation error")
	}
}

func TestOpenAIMalformedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json at all`))
	}))
	defer srv.Close()

	client := openai.New("k", srv.URL)
	if _, err := client.CreateMessage(context.Background(), req()); err == nil {
		t.Fatal("expected decode error for malformed body")
	}
}

func TestOpenAIEmptyChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"x","model":"m","choices":[],"usage":{}}`))
	}))
	defer srv.Close()

	client := openai.New("k", srv.URL)
	if _, err := client.CreateMessage(context.Background(), req()); err == nil {
		t.Fatal("expected error for empty choices")
	}
}

func TestOpenAIServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"boom"}}`))
	}))
	defer srv.Close()

	client := openai.New("k", srv.URL)
	if _, err := client.CreateMessage(context.Background(), req()); err == nil {
		t.Fatal("expected error for 500 response")
	}
}
