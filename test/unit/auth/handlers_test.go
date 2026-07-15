package auth

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/fixtures"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func TestRegisterSuccess(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/register"), nil, fixtures.Registration("a@test.local"))
	helpers.AssertStatus(t, http.StatusCreated, status, body)

	var out struct {
		User         struct{ ID, Email string } `json:"user"`
		AccessToken  string                      `json:"access_token"`
		RefreshToken string                      `json:"refresh_token"`
	}
	helpers.Decode(t, body, &out)
	if out.User.ID == "" || out.AccessToken == "" || out.RefreshToken == "" {
		t.Fatalf("missing fields: %s", body)
	}
	if out.User.Email != "a@test.local" {
		t.Fatalf("email = %q", out.User.Email)
	}
}

func TestRegisterValidation(t *testing.T) {
	e := helpers.NewTestEnv(t)
	cases := []struct {
		name string
		body map[string]any
	}{
		{"empty email", map[string]any{"email": "", "password": "password123"}},
		{"short password", map[string]any{"email": "b@test.local", "password": "short"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/register"), nil, tc.body)
			helpers.AssertStatus(t, http.StatusBadRequest, status, body)
			helpers.AssertErrorCode(t, body, "bad_request")
		})
	}
}

func TestRegisterMalformedJSON(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/register"), nil, fixtures.MalformedJSON)
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
}

func TestRegisterDuplicateEmail(t *testing.T) {
	e := helpers.NewTestEnv(t)
	helpers.RegisterUser(t, e, "dup@test.local", "password123")
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/register"), nil, fixtures.Registration("dup@test.local"))
	helpers.AssertStatus(t, http.StatusConflict, status, body)
	helpers.AssertErrorCode(t, body, "email_taken")
}

func TestLoginSuccessAndFailure(t *testing.T) {
	e := helpers.NewTestEnv(t)
	helpers.RegisterUser(t, e, "login@test.local", "password123")

	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/login"), nil, map[string]any{
		"email": "login@test.local", "password": "password123",
	})
	helpers.AssertStatus(t, http.StatusOK, status, body)

	status, body = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/login"), nil, map[string]any{
		"email": "login@test.local", "password": "wrong",
	})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, body)
	helpers.AssertErrorCode(t, body, "invalid_credentials")

	// Unknown user returns the same uniform error.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/login"), nil, map[string]any{
		"email": "nobody@test.local", "password": "password123",
	})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}

func TestRefreshRotatesToken(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, _ = helpers.RegisterUser(t, e, "refresh@test.local", "password123")
	// Grab a refresh token from login.
	_, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/login"), nil, map[string]any{
		"email": "refresh@test.local", "password": "password123",
	})
	var login struct {
		RefreshToken string `json:"refresh_token"`
	}
	helpers.Decode(t, body, &login)

	// First refresh succeeds.
	status, rbody := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/refresh"), nil, map[string]any{
		"refresh_token": login.RefreshToken,
	})
	helpers.AssertStatus(t, http.StatusOK, status, rbody)

	// Reusing the rotated (revoked) token fails.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/refresh"), nil, map[string]any{
		"refresh_token": login.RefreshToken,
	})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}

func TestMeRequiresAuth(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/auth/me"), nil, nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, body)

	_, access := helpers.RegisterUser(t, e, "me@test.local", "password123")
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/auth/me"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var u struct{ Email string }
	helpers.Decode(t, body, &u)
	if u.Email != "me@test.local" {
		t.Fatalf("me email = %q", u.Email)
	}
}

func TestMeRejectsInvalidToken(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/auth/me"), helpers.Bearer("garbage.token.here"), nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}

func TestLogout(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/logout"), nil, map[string]any{"refresh_token": "anything"})
	helpers.AssertStatus(t, http.StatusOK, status, body)
}
