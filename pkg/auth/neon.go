package auth

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/prasanga/ai-gateway/pkg/retry"
)

// NeonVerifier validates Managed Better Auth (Neon) JWTs against the project's
// JWKS endpoint. Keys are cached and refetched once on an unknown kid.
type NeonVerifier struct {
	issuers []string
	jwksURL string
	client  *http.Client

	mu      sync.Mutex
	keys    map[string]ed25519.PublicKey
	fetched time.Time
}

type NeonIdentity struct {
	Sub   string
	Email string
	Name  string
}

func NewNeonVerifier(baseURL string) (*NeonVerifier, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("auth: invalid neon auth url %q", baseURL)
	}
	base := strings.TrimRight(baseURL, "/")
	return &NeonVerifier{
		issuers: []string{base, u.Scheme + "://" + u.Host},
		jwksURL: base + "/.well-known/jwks.json",
		client:  retry.NewClient(retry.Options{MaxRetries: 3, MinWait: 200 * time.Millisecond, MaxWait: 2 * time.Second, Timeout: 10 * time.Second}),
		keys:    map[string]ed25519.PublicKey{},
	}, nil
}

func (v *NeonVerifier) Verify(ctx context.Context, token string) (NeonIdentity, error) {
	var claims struct {
		Email  string `json:"email"`
		Name   string `json:"name"`
		Banned bool   `json:"banned"`
		jwt.RegisteredClaims
	}
	_, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return v.key(ctx, kid)
	},
		jwt.WithValidMethods([]string{"EdDSA"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return NeonIdentity{}, err
	}
	if !v.validIssuer(claims.Issuer) {
		return NeonIdentity{}, fmt.Errorf("auth: unexpected neon issuer %q", claims.Issuer)
	}
	if claims.Email == "" || claims.Subject == "" {
		return NeonIdentity{}, errors.New("auth: neon token missing email or sub")
	}
	if claims.Banned {
		return NeonIdentity{}, errors.New("auth: neon account banned")
	}
	return NeonIdentity{Sub: claims.Subject, Email: claims.Email, Name: claims.Name}, nil
}

func (v *NeonVerifier) validIssuer(iss string) bool {
	for _, want := range v.issuers {
		if iss == want {
			return true
		}
	}
	return false
}

func (v *NeonVerifier) key(ctx context.Context, kid string) (ed25519.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if k, ok := v.keys[kid]; ok {
		return k, nil
	}
	// Unknown kid: refetch unless we just did (rotation happens rarely).
	if time.Since(v.fetched) < time.Minute {
		return nil, fmt.Errorf("auth: unknown neon key id %q", kid)
	}
	if err := v.fetchLocked(ctx); err != nil {
		return nil, err
	}
	if k, ok := v.keys[kid]; ok {
		return k, nil
	}
	return nil, fmt.Errorf("auth: unknown neon key id %q", kid)
}

func (v *NeonVerifier) fetchLocked(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("auth: fetching neon jwks: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth: neon jwks returned %d", resp.StatusCode)
	}
	var doc struct {
		Keys []struct {
			Kty string `json:"kty"`
			Crv string `json:"crv"`
			Kid string `json:"kid"`
			X   string `json:"x"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return fmt.Errorf("auth: decoding neon jwks: %w", err)
	}
	keys := map[string]ed25519.PublicKey{}
	for _, k := range doc.Keys {
		if k.Kty != "OKP" || k.Crv != "Ed25519" {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			continue
		}
		keys[k.Kid] = ed25519.PublicKey(raw)
	}
	if len(keys) == 0 {
		return errors.New("auth: neon jwks has no usable keys")
	}
	v.keys, v.fetched = keys, time.Now()
	return nil
}
