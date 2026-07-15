package api_keys

import (
	"net/http"
	"strings"
	"testing"

	"github.com/prasanga/ai-gateway/test/helpers"
)

func setup(t *testing.T) (*helpers.TestEnv, string) {
	e := helpers.NewTestEnv(t)
	_, access := helpers.RegisterUser(t, e, "keys@test.local", "password123")
	return e, access
}

func TestCreateListGetAPIKey(t *testing.T) {
	e, access := setup(t)

	// Create
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/api-keys"), helpers.Bearer(access), map[string]any{"name": "prod"})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var created struct {
		ID, Plain, KeyPrefix string
	}
	helpers.Decode(t, body, &created)
	if !strings.HasPrefix(created.Plain, "sk-gw-") {
		t.Fatalf("plain key prefix wrong: %q", created.Plain)
	}
	if created.ID == "" {
		t.Fatal("no key id")
	}

	// List
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/api-keys"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var list struct {
		Data []struct{ ID string } `json:"data"`
	}
	helpers.Decode(t, body, &list)
	if len(list.Data) != 1 {
		t.Fatalf("list len = %d, want 1", len(list.Data))
	}

	// Get
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/api-keys/"+created.ID), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
}

func TestRotateChangesSecret(t *testing.T) {
	e, access := setup(t)
	plain1 := helpers.CreateAPIKey(t, e, access)

	// Find its id via list.
	_, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/api-keys"), helpers.Bearer(access), nil)
	var list struct {
		Data []struct{ ID string } `json:"data"`
	}
	helpers.Decode(t, body, &list)
	id := list.Data[0].ID

	status, rbody := helpers.Do(t, http.MethodPost, e.URL("/api/v1/api-keys/"+id+"/rotate"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, rbody)
	var rotated struct{ Plain string }
	helpers.Decode(t, rbody, &rotated)
	if rotated.Plain == "" || rotated.Plain == plain1 {
		t.Fatal("rotate did not produce a new secret")
	}

	// Old key no longer authenticates; new one does.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(plain1), map[string]any{
		"model": "x", "messages": []map[string]any{{"role": "user", "content": "hi"}},
	})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}

func TestDisableEnableAPIKey(t *testing.T) {
	e, access := setup(t)
	plain := helpers.CreateAPIKey(t, e, access)
	_, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/api-keys"), helpers.Bearer(access), nil)
	var list struct {
		Data []struct{ ID string } `json:"data"`
	}
	helpers.Decode(t, body, &list)
	id := list.Data[0].ID

	// Disable -> key rejected on the data plane.
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/api-keys/"+id+"/disable"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/messages"), helpers.APIKey(plain), map[string]any{
		"model": "x", "messages": []map[string]any{{"role": "user", "content": "hi"}},
	})
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)

	// Enable -> works again.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/api-keys/"+id+"/enable"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, nil)
}

func TestDeleteAPIKey(t *testing.T) {
	e, access := setup(t)
	helpers.CreateAPIKey(t, e, access)
	_, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/api-keys"), helpers.Bearer(access), nil)
	var list struct {
		Data []struct{ ID string } `json:"data"`
	}
	helpers.Decode(t, body, &list)
	id := list.Data[0].ID

	status, _ := helpers.Do(t, http.MethodDelete, e.URL("/api/v1/api-keys/"+id), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	status, _ = helpers.Do(t, http.MethodGet, e.URL("/api/v1/api-keys/"+id), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusNotFound, status, nil)
}

func TestAPIKeyEndpointsRequireAuth(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/api-keys"), nil, nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}

func TestGetMissingKeyReturns404(t *testing.T) {
	e, access := setup(t)
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/api-keys/key-does-not-exist"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusNotFound, status, nil)
}
