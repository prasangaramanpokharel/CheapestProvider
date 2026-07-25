// Package creditpackages exposes admin-managed credit top-up bundles and the
// user-facing catalog. A package grants bonus credits (price + bonus_percent);
// the payment handler applies the bonus when a package is selected.
package creditpackages

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// List returns the active package catalog (user-facing).
func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListCreditPackages(r.Context(), true)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	// min_topup_usd rides along so the billing page can show the real minimum
	// instead of hardcoding it; the same value gates Create server-side.
	minTopUp, _ := h.Store.GetMinTopUpUSD(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": list, "min_topup_usd": minTopUp})
}
