package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// NeonExchange trades a verified Neon (Managed Better Auth) JWT for gateway
// tokens, creating the local user + wallet on first sign-in. Password logins
// keep working for accounts that predate Neon auth.
func (h Handlers) NeonExchange(w http.ResponseWriter, r *http.Request) {
	if h.Neon == nil {
		httpx.WriteError(w, http.StatusNotImplemented, "not_implemented", "neon auth is not configured")
		return
	}
	var req struct {
		Token        string `json:"token"`
		ReferralCode string `json:"referral_code"`
	}
	if err := httpx.Decode(r, &req); err != nil || req.Token == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "token is required")
		return
	}

	id, err := h.Neon.Verify(r.Context(), req.Token)
	if err != nil {
		h.Logger.Warn("neon token rejected", "error", err)
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "invalid or expired auth token")
		return
	}

	email := strings.ToLower(strings.TrimSpace(id.Email))
	user, err := h.Store.GetUserByEmail(r.Context(), email)
	if errors.Is(err, store.ErrNotFound) {
		// Local password is never used for Neon-born accounts: random secret,
		// bcrypt-hashed, so password login stays uniformly rejected.
		buf := make([]byte, 32)
		if _, rerr := rand.Read(buf); rerr != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not create user")
			return
		}
		hash, herr := auth.HashPassword(hex.EncodeToString(buf))
		if herr != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not create user")
			return
		}
		var name *string
		if id.Name != "" {
			name = &id.Name
		}
		user, err = h.Store.CreateUser(r.Context(), email, hash, name)
		if errors.Is(err, store.ErrDuplicate) {
			user, err = h.Store.GetUserByEmail(r.Context(), email)
		}
		if err == nil && req.ReferralCode != "" {
			if rerr := h.Store.RecordReferral(r.Context(), req.ReferralCode, user.ID); rerr != nil {
				h.Logger.Warn("record referral failed", "error", rerr)
			}
		}
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "sign-in failed")
		return
	}
	if user.Status != "" && user.Status != "active" {
		httpx.WriteError(w, http.StatusForbidden, "account_disabled", "account is not active")
		return
	}
	h.issueTokens(w, r, http.StatusOK, user)
}
