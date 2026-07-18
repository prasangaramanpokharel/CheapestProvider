// Package auth implements registration, login, token lifecycle, and profile.
package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/auth"
	"github.com/prasanga/ai-gateway/pkg/httpx"
	"github.com/prasanga/ai-gateway/pkg/validator"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

type registerRequest struct {
	Email        string  `json:"email" validate:"required,email"`
	Password     string  `json:"password" validate:"required,min=8"`
	Name         *string `json:"name"`
	ReferralCode string  `json:"referral_code"`
}

type tokenResponse struct {
	User         models.User `json:"user"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresAt    time.Time   `json:"expires_at"`
}

func (h Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if msg := validator.Struct(req); msg != "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", msg)
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not hash password")
		return
	}

	user, err := h.Store.CreateUser(r.Context(), req.Email, hash, req.Name)
	if errors.Is(err, store.ErrDuplicate) {
		httpx.WriteError(w, http.StatusConflict, "email_taken", "email already registered")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not create user")
		return
	}

	// Best-effort: link this signup to a referrer (never blocks registration).
	if req.ReferralCode != "" {
		if err := h.Store.RecordReferral(r.Context(), req.ReferralCode, user.ID); err != nil {
			h.Logger.Warn("record referral failed", "error", err)
		}
	}

	h.issueTokens(w, r, http.StatusCreated, user)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	user, err := h.Store.GetUserByEmail(r.Context(), req.Email)
	if err != nil || user.PasswordHash == "" || !auth.CheckPassword(user.PasswordHash, req.Password) {
		// Uniform response avoids leaking which part failed.
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or password")
		return
	}
	h.issueTokens(w, r, http.StatusOK, user)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h Handlers) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := httpx.Decode(r, &req); err != nil || req.RefreshToken == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "refresh_token required")
		return
	}
	hash := auth.HashToken(req.RefreshToken)
	userID, err := h.Store.GetValidRefreshToken(r.Context(), hash)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_token", "invalid or expired refresh token")
		return
	}
	user, err := h.Store.GetUserByID(r.Context(), userID)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_token", "user not found")
		return
	}
	// Rotate: revoke the presented token and issue a fresh pair.
	_ = h.Store.RevokeRefreshToken(r.Context(), hash)
	h.issueTokens(w, r, http.StatusOK, user)
}

func (h Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := httpx.Decode(r, &req); err == nil && req.RefreshToken != "" {
		_ = h.Store.RevokeRefreshToken(r.Context(), auth.HashToken(req.RefreshToken))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func (h Handlers) Me(w http.ResponseWriter, r *http.Request) {
	h.currentUser(w, r)
}

type updateProfileRequest struct {
	Name *string `json:"name"`
}

func (h Handlers) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req updateProfileRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := h.Store.UpdateUserName(r.Context(), userID, req.Name); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.currentUser(w, r)
}

func (h Handlers) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if err := h.Store.DeleteUser(r.Context(), userID); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h Handlers) currentUser(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	user, err := h.Store.GetUserByID(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if roles, err := h.Store.UserRoles(r.Context(), userID); err == nil {
		user.Roles = roles
	}
	if plan, err := h.EffectivePlan(r.Context(), userID); err == nil && plan.Name != "" {
		user.Plan = plan.Name
	}
	httpx.WriteJSON(w, http.StatusOK, user)
}

func (h Handlers) issueTokens(w http.ResponseWriter, r *http.Request, status int, user models.User) {
	access, exp, err := h.Tokens.IssueAccess(user.ID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not issue token")
		return
	}
	raw, hash, err := auth.GenerateRefreshToken()
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not issue refresh token")
		return
	}
	if err := h.Store.SaveRefreshToken(r.Context(), user.ID, hash, time.Now().Add(h.Tokens.RefreshTTL())); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not persist refresh token")
		return
	}
	httpx.WriteJSON(w, status, tokenResponse{User: user, AccessToken: access, RefreshToken: raw, ExpiresAt: exp})
}
