// Package admin implements the admin control plane: users, credits, catalog,
// settings, analytics, and audit.
package admin

import (
	"encoding/json"
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// audit records an admin action (best-effort — never blocks the response).
func (h Handlers) audit(r *http.Request, action, targetType, targetID string, meta map[string]any) {
	actor := middleware.UserID(r.Context())
	var raw json.RawMessage
	if meta != nil {
		raw, _ = json.Marshal(meta)
	}
	_ = h.Store.InsertAudit(r.Context(), store.AuditParams{
		ActorUserID: &actor, Action: action,
		TargetType: &targetType, TargetID: &targetID, Metadata: raw,
	})
}

func (h Handlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	search := r.URL.Query().Get("search")
	users, err := h.Store.ListUsers(r.Context(), limit, offset, search)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, _ := h.Store.CountUsers(r.Context(), search)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": users, "total": total, "limit": limit, "offset": offset})
}

func (h Handlers) GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := h.Store.GetUserByIDForAdmin(r.Context(), id)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if roles, err := h.Store.UserRoles(r.Context(), id); err == nil {
		user.Roles = roles
	}
	wallet, _ := h.Store.GetWalletByUser(r.Context(), id)
	usage, _ := h.Store.UsageSummary(r.Context(), id)
	keys, _ := h.Store.CountActiveAPIKeys(r.Context(), id)
	recent, _ := h.Store.ListUsageLogs(r.Context(), id, store.UsageLogFilter{Limit: 10})
	referral, _ := h.Store.AdminReferralInfo(r.Context(), id)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"user":            user,
		"wallet":          wallet,
		"usage":           usage,
		"active_api_keys": keys,
		"recent_requests": recent,
		"referral":        referral,
	})
}

// UserLogs returns a paginated request-log view for one user (admin drill-down).
func (h Handlers) UserLogs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	limit, offset := core.Pagination(r, 50)
	q := r.URL.Query()
	filter := store.UsageLogFilter{
		Status: q.Get("status"), Model: q.Get("model"), Search: q.Get("search"),
		Limit: limit, Offset: offset,
	}
	rows, err := h.Store.ListUsageLogs(r.Context(), id, filter)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, _ := h.Store.CountUsageLogs(r.Context(), id, filter)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": rows, "total": total, "limit": limit, "offset": offset})
}

// UserTransactions returns a user's wallet ledger (admin drill-down).
func (h Handlers) UserTransactions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	limit, offset := core.Pagination(r, 50)
	rows, err := h.Store.ListWalletTransactions(r.Context(), id, limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": rows, "limit": limit, "offset": offset})
}

type updateUserRequest struct {
	Status string `json:"status"`
}

func (h Handlers) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateUserRequest
	if err := httpx.Decode(r, &req); err != nil || req.Status == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "status is required")
		return
	}
	if req.Status != "active" && req.Status != "suspended" && req.Status != "deleted" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}
	if err := h.Store.UpdateUserStatus(r.Context(), id, req.Status); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "update_user_status", "user", id, map[string]any{"status": req.Status})
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

type roleRequest struct {
	Role string `json:"role"`
}

func (h Handlers) AssignRole(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req roleRequest
	if err := httpx.Decode(r, &req); err != nil || req.Role == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "role is required")
		return
	}
	if err := h.Store.AssignRole(r.Context(), id, req.Role); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "assign_role", "user", id, map[string]any{"role": req.Role})
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "assigned"})
}

func (h Handlers) RevokeRole(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	slug := r.PathValue("slug")
	if err := h.Store.RevokeRole(r.Context(), id, slug); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "revoke_role", "user", id, map[string]any{"role": slug})
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

type creditRequest struct {
	UserID      string  `json:"user_id"`
	Amount      float64 `json:"amount"` // positive = credit, negative = debit
	Type        string  `json:"type"`
	Description string  `json:"description"`
}

func (h Handlers) Credit(w http.ResponseWriter, r *http.Request) {
	var req creditRequest
	if err := httpx.Decode(r, &req); err != nil || req.UserID == "" || req.Amount == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "user_id and non-zero amount are required")
		return
	}

	var err error
	if req.Amount > 0 {
		typ := req.Type
		if typ == "" {
			typ = "admin_credit"
		}
		_, err = h.Store.CreditWallet(r.Context(), store.CreditParams{
			UserID: req.UserID, Amount: req.Amount, Type: typ, Description: req.Description,
		})
	} else {
		typ := req.Type
		if typ == "" {
			typ = "admin_debit"
		}
		_, err = h.Store.DebitWallet(r.Context(), store.DebitParams{
			UserID: req.UserID, Amount: -req.Amount, Type: typ, Description: req.Description,
		})
	}
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "adjust_credits", "user", req.UserID, map[string]any{"amount": req.Amount})
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "user_id": req.UserID, "amount": req.Amount})
}

func (h Handlers) ListProviders(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	p, err := h.Store.ListProviders(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, _ := h.Store.CountProviders(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": p, "total": total, "limit": limit, "offset": offset})
}

func (h Handlers) UpdateProvider(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req store.ProviderUpdate
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := h.Store.UpdateProvider(r.Context(), id, req); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "update_provider", "provider", id, nil)
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h Handlers) SyncProviders(w http.ResponseWriter, r *http.Request) {
	// Health-sync is a no-op placeholder until provider health checks land.
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "providers": h.Registry.List()})
}

func (h Handlers) ListModels(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	m, err := h.Store.ListModels(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, _ := h.Store.CountModels(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": m, "total": total, "limit": limit, "offset": offset})
}

func (h Handlers) UpdateModel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req store.ModelUpdate
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := h.Store.UpdateModel(r.Context(), id, req); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "update_model", "model", id, nil)
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

type pricingRequest struct {
	InputCost  float64 `json:"input_cost"`
	OutputCost float64 `json:"output_cost"`
}

func (h Handlers) UpdatePricing(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req pricingRequest
	if err := httpx.Decode(r, &req); err != nil || req.InputCost < 0 || req.OutputCost < 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "input_cost and output_cost required (>= 0)")
		return
	}
	if err := h.Store.UpsertModelPricing(r.Context(), id, req.InputCost, req.OutputCost); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "update_pricing", "model", id, map[string]any{"input_cost": req.InputCost, "output_cost": req.OutputCost})
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h Handlers) ListSettings(w http.ResponseWriter, r *http.Request) {
	set, err := h.Store.ListSettings(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": set})
}

func (h Handlers) UpdateSettings(w http.ResponseWriter, r *http.Request) {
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
	h.audit(r, "update_settings", "setting", "", nil)
	h.ListSettings(w, r)
}

func (h Handlers) Usage(w http.ResponseWriter, r *http.Request) {
	stats, err := h.Store.AdminStats(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, stats)
}

// Revenue reports platform profit and cache economics (admin analytics):
// gross revenue, margin %, cache hit rate, and dollars saved by the cache.
func (h Handlers) Revenue(w http.ResponseWriter, r *http.Request) {
	rev, err := h.Store.PlatformRevenue(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	pct := func(part, whole float64) float64 {
		if whole == 0 {
			return 0
		}
		return part / whole * 100
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"revenue":            rev,
		"margin_pct":         pct(rev.GrossRevenue, rev.TotalCharged),
		"cache_hit_rate_pct": pct(float64(rev.CacheHits), float64(rev.Requests)),
		"cache_saving_pct":   pct(rev.CacheSavings, rev.TotalCost+rev.CacheSavings),
	})
}

func (h Handlers) Payments(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	payments, err := h.Store.ListPayments(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": payments, "limit": limit, "offset": offset})
}

func (h Handlers) Audit(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 100)
	logs, err := h.Store.ListAudit(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": logs, "limit": limit, "offset": offset})
}

func (h Handlers) Health(w http.ResponseWriter, r *http.Request) {
	dbOK := h.Store.Ping(r.Context()) == nil
	stats, _ := h.Store.AdminStats(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"database":  map[string]bool{"ok": dbOK},
		"providers": h.Registry.List(),
		"stats":     stats,
	})
}
