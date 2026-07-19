// Package records implements the platform-wide read-only admin views that were
// previously per-user only: request logs, errors, wallet transactions, API
// keys, referrals, payment webhooks, and roles/admins.
package records

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// Register mounts this module's admin routes on the admin plane.
func Register(admin core.Register, d *core.Deps) {
	h := New(d)
	admin("GET /api/v1/admin/logs", h.Logs)
	admin("GET /api/v1/admin/errors", h.Errors)
	admin("GET /api/v1/admin/transactions", h.Transactions)
	admin("GET /api/v1/admin/api-keys", h.APIKeys)
	admin("GET /api/v1/admin/referrals", h.Referrals)
	admin("GET /api/v1/admin/webhooks", h.Webhooks)
	admin("GET /api/v1/admin/roles", h.Roles)
	admin("GET /api/v1/admin/admins", h.Admins)
}

// Logs returns platform-wide request logs (admin Requests), filterable by
// status and a free-text search over email/model/path.
func (h Handlers) Logs(w http.ResponseWriter, r *http.Request) {
	h.writeLogs(w, r, false)
}

// Errors returns only failed requests (admin Errors).
func (h Handlers) Errors(w http.ResponseWriter, r *http.Request) {
	h.writeLogs(w, r, true)
}

func (h Handlers) writeLogs(w http.ResponseWriter, r *http.Request, errorsOnly bool) {
	limit, offset := core.Pagination(r, 50)
	f := store.AdminLogFilter{
		Status:     r.URL.Query().Get("status"),
		Search:     r.URL.Query().Get("search"),
		ErrorsOnly: errorsOnly,
		Limit:      limit,
		Offset:     offset,
	}
	logs, err := h.Store.ListAllUsageLogs(r.Context(), f)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, err := h.Store.CountAllUsageLogs(r.Context(), f)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": logs, "total": total, "limit": limit, "offset": offset})
}

// Transactions returns the platform-wide wallet ledger, filterable by type.
func (h Handlers) Transactions(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	txType := r.URL.Query().Get("type")
	txns, err := h.Store.ListAllTransactions(r.Context(), txType, limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, err := h.Store.CountAllTransactions(r.Context(), txType)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": txns, "total": total, "limit": limit, "offset": offset})
}

// APIKeys returns every user's API keys (admin API Keys). Secrets are omitted.
func (h Handlers) APIKeys(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	search := r.URL.Query().Get("search")
	keys, err := h.Store.ListAllAPIKeys(r.Context(), search, limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, err := h.Store.CountAllAPIKeys(r.Context(), search)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": keys, "total": total, "limit": limit, "offset": offset})
}

// Referrals returns the platform-wide referral graph.
func (h Handlers) Referrals(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	refs, err := h.Store.ListReferrals(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, err := h.Store.CountReferrals(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": refs, "total": total, "limit": limit, "offset": offset})
}

// Webhooks returns recorded payment provider webhook/IPN events.
func (h Handlers) Webhooks(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	events, err := h.Store.ListWebhookEvents(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, err := h.Store.CountWebhookEvents(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": events, "total": total, "limit": limit, "offset": offset})
}

// Roles returns every role with its member count (admin Roles).
func (h Handlers) Roles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.Store.ListRoles(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": roles})
}

// Admins returns the users holding the admin role (admin Admins).
func (h Handlers) Admins(w http.ResponseWriter, r *http.Request) {
	members, err := h.Store.ListMembersByRole(r.Context(), "admin")
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": members})
}
