// Package creditpackages implements admin CRUD for credit top-up bundles. The
// user-facing catalog lives in api/v1/creditpackages.
package creditpackages

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// List returns every package including inactive ones.
func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListCreditPackages(r.Context(), false)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": list})
}

type packageRequest struct {
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	BonusPercent float64 `json:"bonus_percent"`
	SortOrder    int     `json:"sort_order"`
	Status       string  `json:"status"`
}

func (p packageRequest) params() store.CreditPackageParams {
	return store.CreditPackageParams{
		Name: p.Name, Price: p.Price, BonusPercent: p.BonusPercent,
		SortOrder: p.SortOrder, Status: p.Status,
	}
}

func (p packageRequest) valid() bool {
	return p.Name != "" && p.Price > 0 && p.BonusPercent >= 0
}

// Create inserts a new package.
func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	var req packageRequest
	if err := httpx.Decode(r, &req); err != nil || !req.valid() {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "name, positive price, and non-negative bonus are required")
		return
	}
	pkg, err := h.Store.CreateCreditPackage(r.Context(), req.params())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, pkg)
}

// Update overwrites a package's editable fields.
func (h Handlers) Update(w http.ResponseWriter, r *http.Request) {
	var req packageRequest
	if err := httpx.Decode(r, &req); err != nil || !req.valid() {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "name, positive price, and non-negative bonus are required")
		return
	}
	pkg, err := h.Store.UpdateCreditPackage(r.Context(), r.PathValue("id"), req.params())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pkg)
}

// Delete removes a package.
func (h Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.Store.DeleteCreditPackage(r.Context(), r.PathValue("id")); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
