// Package settings implements admin platform-settings management.
package settings

import (
	"encoding/json"
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/admin/audit"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	set, err := h.Store.ListSettings(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": set})
}

func (h Handlers) Update(w http.ResponseWriter, r *http.Request) {
	var req map[string]json.RawMessage
	if err := httpx.Decode(r, &req); err != nil || len(req) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "expected a {key: value} object")
		return
	}
	for k, v := range req {
		if err := h.Store.SetSetting(r.Context(), k, v); err != nil {
			core.WriteStoreError(w, err)
			return
		}
	}
	audit.Record(r, h.Deps, "update_settings", "setting", "", nil)
	h.List(w, r)
}
