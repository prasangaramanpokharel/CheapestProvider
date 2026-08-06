package router

import (
	"context"
	"testing"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
)

// fakeProvider is a minimal provider.Provider for registry tests.
type fakeProvider struct{ name string }

func (f fakeProvider) Name() string { return f.name }
func (f fakeProvider) CreateMessage(context.Context, provider.ChatRequest) (provider.ChatResponse, error) {
	return provider.ChatResponse{}, nil
}
func (f fakeProvider) CreateStream(_ context.Context, _ provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	ch := make(chan provider.StreamEvent)
	close(ch)
	return ch, nil
}

func TestRegistryRegisterAndGet(t *testing.T) {
	reg := registry.New()
	reg.Register(fakeProvider{name: "openai"})

	p, ok := reg.Get("openai")
	if !ok {
		t.Fatal("registered provider not found")
	}
	if p.Name() != "openai" {
		t.Fatalf("name = %q, want openai", p.Name())
	}

	if _, ok := reg.Get("missing"); ok {
		t.Fatal("unexpected provider returned for missing slug")
	}

	list := reg.List()
	if len(list) != 1 || list[0] != "openai" {
		t.Fatalf("List() = %v, want [openai]", list)
	}
}
