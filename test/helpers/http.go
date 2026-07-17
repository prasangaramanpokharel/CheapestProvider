package helpers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// Do issues an HTTP request and returns status + raw body. `headers` may set
// Authorization / x-api-key etc. `body` is JSON-encoded unless it is nil, a
// string, or []byte (sent verbatim — useful for malformed-JSON tests).
func Do(t *testing.T, method, url string, headers map[string]string, body any) (int, []byte) {
	t.Helper()
	var reader io.Reader
	switch b := body.(type) {
	case nil:
		reader = nil
	case string:
		reader = bytes.NewBufferString(b)
	case []byte:
		reader = bytes.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, respBody
}

// Bearer returns an Authorization header map for a JWT.
func Bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

// APIKey returns an x-api-key header map.
func APIKey(key string) map[string]string { return map[string]string{"x-api-key": key} }

// Decode unmarshals JSON, failing the test on error.
func Decode(t *testing.T, data []byte, dst any) {
	t.Helper()
	if err := json.Unmarshal(data, dst); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
}

// AssertStatus fails the test if got != want, printing the body.
func AssertStatus(t *testing.T, want, got int, body []byte) {
	t.Helper()
	if got != want {
		t.Fatalf("status = %d, want %d; body: %s", got, want, body)
	}
}

// AssertErrorCode asserts the standard error envelope has the expected code.
func AssertErrorCode(t *testing.T, body []byte, wantCode string) {
	t.Helper()
	var e struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	Decode(t, body, &e)
	if e.Error.Code != wantCode {
		t.Fatalf("error code = %q, want %q; body: %s", e.Error.Code, wantCode, body)
	}
}

// RegisterUser registers a user via the API and returns (userID, accessToken).
func RegisterUser(t *testing.T, e *TestEnv, email, password string) (string, string) {
	t.Helper()
	status, body := Do(t, http.MethodPost, e.URL("/api/v1/auth/register"), nil, map[string]any{
		"email": email, "password": password,
	})
	AssertStatus(t, http.StatusCreated, status, body)
	var out struct {
		User        struct{ ID string } `json:"user"`
		AccessToken string              `json:"access_token"`
	}
	Decode(t, body, &out)
	return out.User.ID, out.AccessToken
}

// CreateAPIKey creates a key via the API (JWT-authed) and returns the plaintext.
func CreateAPIKey(t *testing.T, e *TestEnv, accessToken string) string {
	t.Helper()
	status, body := Do(t, http.MethodPost, e.URL("/api/v1/api-keys"), Bearer(accessToken), map[string]any{"name": "test"})
	AssertStatus(t, http.StatusCreated, status, body)
	var out struct {
		Plain string `json:"plain"`
	}
	Decode(t, body, &out)
	return out.Plain
}
