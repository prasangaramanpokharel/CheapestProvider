package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(middleware.UserID(r.Context())))
	})
}

func TestRequireJWT(t *testing.T) {
	tm := auth.NewTokenManager("secret", time.Hour, time.Hour)
	h := middleware.RequireJWT(tm)(okHandler())

	// Missing token.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: %d", rec.Code)
	}

	// Invalid token.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer nonsense")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token: %d", rec.Code)
	}

	// Valid token -> handler sees the user id.
	token, _, _ := tm.IssueAccess("user-42")
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "user-42" {
		t.Fatalf("valid token: code=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestRequireAPIKey(t *testing.T) {
	m := helpers.NewMemStore()
	u, _ := m.CreateUser(t.Context(), "mw@test.local", "hash", nil)
	gen, _ := auth.GenerateAPIKey()
	_, _ = m.CreateAPIKey(t.Context(), u.ID, nil, "personal", gen.Prefix, gen.Hash, nil, nil)

	h := middleware.RequireAPIKey(m)(okHandler())

	// Missing key.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/x", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing key: %d", rec.Code)
	}

	// Invalid key.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req.Header.Set("x-api-key", "sk-gw-invalid")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid key: %d", rec.Code)
	}

	// Valid key -> handler sees the user id.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/x", nil)
	req.Header.Set("x-api-key", gen.Full)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != u.ID {
		t.Fatalf("valid key: code=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestRecoverMiddleware(t *testing.T) {
	panicky := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	h := middleware.Recover(panicky)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("recover produced %d, want 500", rec.Code)
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	h := middleware.RequestID(okHandler())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("no X-Request-ID header set")
	}
}
