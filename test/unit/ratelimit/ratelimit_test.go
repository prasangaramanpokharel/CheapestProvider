package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prasanga/ai-gateway/pkg/ratelimit"
)

func TestAllowBurstThenDeny(t *testing.T) {
	l := ratelimit.New(ratelimit.Config{RPS: 0.0001, Burst: 3})
	for i := 0; i < 3; i++ {
		if !l.Allow("k") {
			t.Fatalf("request %d within burst should be allowed", i+1)
		}
	}
	if l.Allow("k") {
		t.Fatal("request beyond burst should be denied")
	}
}

func TestAllowPerKeyIsolation(t *testing.T) {
	l := ratelimit.New(ratelimit.Config{RPS: 0.0001, Burst: 1})
	if !l.Allow("a") || !l.Allow("b") {
		t.Fatal("distinct keys must not share a bucket")
	}
	if l.Allow("a") {
		t.Fatal("second request for exhausted key must be denied")
	}
}

func TestMiddleware429AndEmptyKeyBypass(t *testing.T) {
	l := ratelimit.New(ratelimit.Config{RPS: 0.0001, Burst: 1})
	key := func(r *http.Request) string { return r.Header.Get("k") }
	h := l.Middleware(key)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	call := func(k string) int {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		if k != "" {
			r.Header.Set("k", k)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}

	if got := call("x"); got != http.StatusOK {
		t.Fatalf("first request: want 200, got %d", got)
	}
	if got := call("x"); got != http.StatusTooManyRequests {
		t.Fatalf("over-limit request: want 429, got %d", got)
	}
	for i := 0; i < 5; i++ {
		if got := call(""); got != http.StatusOK {
			t.Fatalf("empty-key request must bypass limiter, got %d", got)
		}
	}
}
