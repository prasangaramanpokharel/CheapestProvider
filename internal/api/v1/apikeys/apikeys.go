// Package apikeys implements API-key management.
package apikeys

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	keys, err := h.Store.ListAPIKeys(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": keys})
}

type createRequest struct {
	Name       *string    `json:"name"`
	Type       string     `json:"type"`
	SpendLimit *float64   `json:"spend_limit"`
	ExpiresAt  *time.Time `json:"expires_at"`
}

func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req createRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if req.SpendLimit != nil && *req.SpendLimit < 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "spend_limit must be zero or greater")
		return
	}
	if req.ExpiresAt != nil && !req.ExpiresAt.After(time.Now()) {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "expires_at must be in the future")
		return
	}
	keyType := req.Type
	if keyType == "" {
		keyType = "personal"
	}

	gen, err := auth.GenerateAPIKey()
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not generate key")
		return
	}
	key, err := h.Store.CreateAPIKey(r.Context(), userID, req.Name, keyType, gen.Prefix, gen.Hash, req.SpendLimit, req.ExpiresAt)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	// Return the plaintext secret exactly once.
	key.Plain = gen.Full
	httpx.WriteJSON(w, http.StatusCreated, key)
}

func (h Handlers) Get(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	key, err := h.Store.GetAPIKey(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, key)
}

// updateRequest uses json.RawMessage so we can tell an omitted field from an
// explicit null: only fields present in the body are applied.
type updateRequest struct {
	Name       json.RawMessage `json:"name"`
	SpendLimit json.RawMessage `json:"spend_limit"`
}

func (h Handlers) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	id := r.PathValue("id")
	var req updateRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	if req.Name != nil {
		var name *string
		if err := json.Unmarshal(req.Name, &name); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid name")
			return
		}
		if err := h.Store.UpdateAPIKeyName(r.Context(), userID, id, name); err != nil {
			core.WriteStoreError(w, err)
			return
		}
	}

	if req.SpendLimit != nil {
		var limit *float64
		if err := json.Unmarshal(req.SpendLimit, &limit); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid spend_limit")
			return
		}
		if limit != nil && *limit < 0 {
			httpx.WriteError(w, http.StatusBadRequest, "bad_request", "spend_limit must be zero or greater")
			return
		}
		if err := h.Store.UpdateAPIKeySpendLimit(r.Context(), userID, id, limit); err != nil {
			core.WriteStoreError(w, err)
			return
		}
	}

	h.Get(w, r)
}

func (h Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if err := h.Store.DeleteAPIKey(r.Context(), userID, r.PathValue("id")); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h Handlers) Rotate(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	id := r.PathValue("id")
	gen, err := auth.GenerateAPIKey()
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not generate key")
		return
	}
	if err := h.Store.RotateAPIKeySecret(r.Context(), userID, id, gen.Prefix, gen.Hash); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	key, err := h.Store.GetAPIKey(r.Context(), userID, id)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	key.Plain = gen.Full
	httpx.WriteJSON(w, http.StatusOK, key)
}

func (h Handlers) Disable(w http.ResponseWriter, r *http.Request) { h.setRevoked(w, r, true) }
func (h Handlers) Enable(w http.ResponseWriter, r *http.Request)  { h.setRevoked(w, r, false) }

func (h Handlers) setRevoked(w http.ResponseWriter, r *http.Request, revoked bool) {
	userID := middleware.UserID(r.Context())
	if err := h.Store.SetAPIKeyRevoked(r.Context(), userID, r.PathValue("id"), revoked); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.Get(w, r)
}
