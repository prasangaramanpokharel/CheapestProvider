package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func neonTestSetup(t *testing.T) (*auth.NeonVerifier, func(claims jwt.MapClaims) string, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mux.HandleFunc("/neondb/auth/.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "OKP", "crv": "Ed25519", "kid": "k1",
			"x": base64.RawURLEncoding.EncodeToString(pub),
		}}})
	})
	v, err := auth.NewNeonVerifier(srv.URL + "/neondb/auth")
	if err != nil {
		t.Fatal(err)
	}
	sign := func(claims jwt.MapClaims) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
		tok.Header["kid"] = "k1"
		s, err := tok.SignedString(priv)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	return v, sign, srv.URL
}

func neonClaims(iss, email string) jwt.MapClaims {
	return jwt.MapClaims{
		"iss": iss, "sub": "neon-user-1", "email": email, "name": "Neon User",
		"exp": time.Now().Add(10 * time.Minute).Unix(), "iat": time.Now().Unix(),
	}
}

func TestNeonVerify(t *testing.T) {
	v, sign, issuer := neonTestSetup(t)

	id, err := v.Verify(context.Background(), sign(neonClaims(issuer, "n@test.local")))
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if id.Sub != "neon-user-1" || id.Email != "n@test.local" {
		t.Fatalf("identity = %+v", id)
	}

	bad := neonClaims(issuer, "n@test.local")
	bad["exp"] = time.Now().Add(-time.Minute).Unix()
	if _, err := v.Verify(context.Background(), sign(bad)); err == nil {
		t.Fatal("expired token accepted")
	}
	if _, err := v.Verify(context.Background(), sign(neonClaims("https://evil.example", "n@test.local"))); err == nil {
		t.Fatal("wrong issuer accepted")
	}
	banned := neonClaims(issuer, "n@test.local")
	banned["banned"] = true
	if _, err := v.Verify(context.Background(), sign(banned)); err == nil {
		t.Fatal("banned account accepted")
	}
}

func TestNeonExchangeCreatesAndReuses(t *testing.T) {
	v, sign, issuer := neonTestSetup(t)
	e := helpers.NewTestEnv(t, helpers.WithNeon(v))

	body := map[string]any{"token": sign(neonClaims(issuer, "exchange@test.local"))}
	status, respBody := helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/neon"), nil, body)
	helpers.AssertStatus(t, http.StatusOK, status, respBody)
	var res struct {
		User struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
		AccessToken string `json:"access_token"`
	}
	helpers.Decode(t, respBody, &res)
	if res.User.Email != "exchange@test.local" || res.AccessToken == "" {
		t.Fatalf("exchange result: %+v", res)
	}

	// Gateway access token works on the JWT plane.
	status, meBody := helpers.Do(t, http.MethodGet, e.URL("/api/v1/auth/me"), helpers.Bearer(res.AccessToken), nil)
	helpers.AssertStatus(t, http.StatusOK, status, meBody)

	// Second exchange reuses the same local user.
	status, respBody = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/neon"), nil, body)
	helpers.AssertStatus(t, http.StatusOK, status, respBody)
	var res2 struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	helpers.Decode(t, respBody, &res2)
	if res2.User.ID != res.User.ID {
		t.Fatalf("second exchange made a new user: %s != %s", res2.User.ID, res.User.ID)
	}

	status, respBody = helpers.Do(t, http.MethodPost, e.URL("/api/v1/auth/neon"), nil, map[string]any{"token": "garbage"})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, respBody)
}
