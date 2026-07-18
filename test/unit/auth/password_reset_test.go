package auth

import (
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/test/helpers"
)

var resetTokenRe = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

func TestForgotPasswordAlwaysOK(t *testing.T) {
	e := helpers.NewTestEnv(t)
	// Unknown email still returns 200 (no account enumeration).
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/forgot-password"), nil, map[string]any{
		"email": "nobody@test.local",
	})
	helpers.AssertStatus(t, http.StatusOK, status, body)
}

func TestForgotPasswordMissingEmail(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/forgot-password"), nil, map[string]any{"email": ""})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
	helpers.AssertErrorCode(t, body, "bad_request")
}

func TestResetPasswordFlow(t *testing.T) {
	mailer := &helpers.FakeEmailer{}
	e := helpers.NewTestEnv(t, helpers.WithEmailer(mailer))
	helpers.RegisterUser(t, e, "reset@test.local", "password123")

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/forgot-password"), nil, map[string]any{
		"email": "reset@test.local",
	})
	helpers.AssertStatus(t, http.StatusOK, status, body)

	// The email is sent on a goroutine; poll briefly for it.
	var token string
	for i := 0; i < 50 && token == ""; i++ {
		for _, m := range mailer.Messages() {
			if match := resetTokenRe.FindStringSubmatch(m.HTML); match != nil {
				token = match[1]
			}
		}
		if token == "" {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if token == "" {
		t.Fatal("no reset token found in sent email")
	}

	// Too-short password rejected.
	status, body = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/reset-password"), nil, map[string]any{
		"token": token, "password": "short",
	})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)

	// Valid reset succeeds.
	status, body = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/reset-password"), nil, map[string]any{
		"token": token, "password": "newpassword123",
	})
	helpers.AssertStatus(t, http.StatusOK, status, body)

	// Old password no longer works; new one does.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/login"), nil, map[string]any{
		"email": "reset@test.local", "password": "password123",
	})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)

	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/login"), nil, map[string]any{
		"email": "reset@test.local", "password": "newpassword123",
	})
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	// Token is single-use: replaying it fails.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/reset-password"), nil, map[string]any{
		"token": token, "password": "another12345",
	})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}

func TestResetPasswordInvalidToken(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/reset-password"), nil, map[string]any{
		"token": "not-a-real-token", "password": "password123",
	})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, body)
	helpers.AssertErrorCode(t, body, "invalid_token")
}
