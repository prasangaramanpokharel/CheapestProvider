package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/auth"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// APIKeyStore is the auth surface RequireAPIKey needs. *store.Store and test
// fakes both satisfy it.
type APIKeyStore interface {
	AuthenticateAPIKey(ctx context.Context, keyHash string) (models.User, models.APIKey, error)
	APIKeySpend(ctx context.Context, apiKeyID string) (float64, error)
}

// RoleChecker is the auth surface RequireRole needs.
type RoleChecker interface {
	HasRole(ctx context.Context, userID, slug string) (bool, error)
}

// RequireRole enforces that the JWT-authenticated user holds the given role.
// Chain it AFTER RequireJWT: RequireJWT(RequireRole(store, "admin")(handler)).
func RequireRole(s RoleChecker, slug string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := UserID(r.Context())
			if userID == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
				return
			}
			ok, err := s.HasRole(r.Context(), userID, slug)
			if err != nil {
				httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "authorization check failed")
				return
			}
			if !ok {
				httpx.WriteError(w, http.StatusForbidden, "forbidden", "requires the "+slug+" role")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireJWT authenticates dashboard requests via a Bearer access token.
func RequireJWT(tm *auth.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "missing bearer token")
				return
			}
			userID, err := tm.ParseAccess(token)
			if err != nil {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired token")
				return
			}
			next.ServeHTTP(w, r.WithContext(withUserID(r.Context(), userID)))
		})
	}
}

// RequireAPIKey authenticates data-plane requests via the x-api-key header.
func RequireAPIKey(s APIKeyStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := apiKeyFromRequest(r)
			if key == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "missing api key")
				return
			}
			user, apiKey, err := s.AuthenticateAPIKey(r.Context(), auth.HashAPIKey(key))
			if errors.Is(err, store.ErrNotFound) {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid api key")
				return
			}
			if err != nil {
				httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "auth failed")
				return
			}
			// Enforce the key's optional lifetime spend cap before proxying, so a
			// blocked request incurs no provider cost.
			if apiKey.SpendLimit != nil {
				spent, serr := s.APIKeySpend(r.Context(), apiKey.ID)
				if serr != nil {
					httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "spend check failed")
					return
				}
				if spent >= *apiKey.SpendLimit {
					httpx.WriteError(w, http.StatusTooManyRequests, "spend_limit_reached", "This API key has reached its spend limit.")
					return
				}
			}
			ctx := withAPIKeyID(withUserID(r.Context(), user.ID), apiKey.ID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func bearerToken(r *http.Request) string {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if h == "" {
		return ""
	}
	if len(h) >= 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	if strings.HasPrefix(h, "sk-") {
		return h
	}
	return ""
}

// apiKeyFromRequest reads the key from x-api-key, api-key, or Authorization header.
func apiKeyFromRequest(r *http.Request) string {
	if k := r.Header.Get("x-api-key"); k != "" {
		return strings.TrimSpace(k)
	}
	if k := r.Header.Get("api-key"); k != "" {
		return strings.TrimSpace(k)
	}
	return bearerToken(r)
}
