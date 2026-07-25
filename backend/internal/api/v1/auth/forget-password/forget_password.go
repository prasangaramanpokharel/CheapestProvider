// Package forgetpassword implements the forgot-password / reset-password flow:
// issuing single-use reset tokens by email and redeeming them to set a new
// password. It is mounted under /api/v1/auth.
package forgetpassword

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/usage/email"
	"github.com/prasanga/ai-gateway/pkg/auth"
	"github.com/prasanga/ai-gateway/pkg/httpx"
	"github.com/prasanga/ai-gateway/pkg/upstash"
	"github.com/prasanga/ai-gateway/pkg/validator"
)

// Handlers serves the password-reset endpoints.
type Handlers struct{ *core.Deps }

// New builds Handlers from shared dependencies.
func New(d *core.Deps) Handlers { return Handlers{d} }

type forgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// ForgotPassword issues a reset link. It always responds 200 with the same body
// so an attacker can't probe which emails are registered; the email is sent only
// when the account exists, best-effort off the request path.
func (h Handlers) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if msg := validator.Struct(req); msg != "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", msg)
		return
	}

	ok := true
	user, err := h.Store.GetUserByEmail(r.Context(), req.Email)
	if err != nil || user.PasswordHash == "" {
		ok = false // unknown email, or OAuth-only account with no local password
	}

	if ok && h.Emailer != nil {
		raw, hash, gerr := auth.GeneratePasswordResetToken()
		if gerr != nil {
			h.Logger.Warn("reset token generation failed", "error", gerr)
		} else {
			ttl := h.Tokens.PasswordResetTTL()
			if serr := h.Store.SavePasswordResetToken(r.Context(), user.ID, hash, time.Now().Add(ttl)); serr != nil {
				h.Logger.Warn("save reset token failed", "error", serr)
			} else {
				h.sendResetEmail(user.Email, nameOrEmpty(user.Name), raw, ttl)
			}
		}
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"detail": "if an account exists for that email, a reset link has been sent",
	})
}

type resetPasswordRequest struct {
	Token    string `json:"token" validate:"required"`
	Password string `json:"password" validate:"required,min=8"`
}

// ResetPassword redeems a reset token and sets a new password. Consuming the
// token and rotating the password invalidates existing sessions.
func (h Handlers) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if msg := validator.Struct(req); msg != "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", msg)
		return
	}

	userID, err := h.Store.ConsumePasswordResetToken(r.Context(), auth.HashToken(req.Token))
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_token", "invalid or expired reset token")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not hash password")
		return
	}
	if err := h.Store.UpdatePassword(r.Context(), userID, hash); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not update password")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "password_reset"})
}

// sendResetEmail renders the reset email and dispatches it. When the QStash
// queue is configured the send is published there (durable, retried); otherwise
// it runs on a detached goroutine so a slow provider never blocks the response.
func (h Handlers) sendResetEmail(to, name, rawToken string, ttl time.Duration) {
	link := strings.TrimRight(h.FrontendBaseURL, "/") + "/reset-password?token=" + rawToken
	msg, err := email.ResetPassword(email.Data{
		Name:      name,
		Link:      link,
		ExpiresIn: humanizeTTL(ttl),
	})
	if err != nil {
		h.Logger.Warn("render reset email failed", "error", err)
		return
	}
	if h.QStash != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if perr := h.QStash.PublishEmail(ctx, upstash.EmailJob{To: to, Subject: msg.Subject, HTML: msg.HTML}); perr == nil {
			return
		} else {
			h.Logger.Warn("qstash publish failed; sending inline", "error", perr)
		}
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := h.Emailer.Send(ctx, to, msg.Subject, msg.HTML); err != nil {
			h.Logger.Warn("send reset email failed", "error", err)
		}
	}()
}

func nameOrEmpty(name *string) string {
	if name != nil {
		return *name
	}
	return ""
}

func humanizeTTL(d time.Duration) string {
	if d >= time.Hour {
		h := int(d.Hours())
		if h == 1 {
			return "1 hour"
		}
		return strconv.Itoa(h) + " hours"
	}
	m := int(d.Minutes())
	if m == 1 {
		return "1 minute"
	}
	return strconv.Itoa(m) + " minutes"
}
