// Package apikeys implements API-key management.
package apikeys

import (
	"net/http"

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
	Name *string `json:"name"`
	Type string  `json:"type"`
}

func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req createRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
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
	key, err := h.Store.CreateAPIKey(r.Context(), userID, req.Name, keyType, gen.Prefix, gen.Hash)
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

func (h Handlers) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req createRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := h.Store.UpdateAPIKeyName(r.Context(), userID, r.PathValue("id"), req.Name); err != nil {
		core.WriteStoreError(w, err)
		return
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
