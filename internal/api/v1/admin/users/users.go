// Package users implements admin user management: listing, drill-down,
// status/role changes, and manual credit adjustments.
package users

import (
	"errors"
	"net/http"
	"strings"

	"github.com/prasanga/ai-gateway/internal/api/v1/admin/audit"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	search := r.URL.Query().Get("search")
	status := r.URL.Query().Get("status")
	users, err := h.Store.ListUsers(r.Context(), limit, offset, search, status)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, _ := h.Store.CountUsers(r.Context(), search, status)
	counts, _ := h.Store.CountUsersByStatus(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": users, "total": total, "counts": counts, "limit": limit, "offset": offset})
}

type createUserRequest struct {
	Email    string  `json:"email"`
	Name     *string `json:"name"`
	Password string  `json:"password"`
	Status   string  `json:"status"`
}

// Create provisions a user (and wallet) from the admin console.
func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || len(req.Password) < 8 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "email required and password must be >= 8 chars")
		return
	}
	if req.Status != "" && req.Status != "active" && req.Status != "suspended" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not hash password")
		return
	}
	user, err := h.Store.CreateUser(r.Context(), req.Email, hash, req.Name)
	if errors.Is(err, store.ErrDuplicate) {
		httpx.WriteError(w, http.StatusConflict, "email_taken", "email already registered")
		return
	}
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if req.Status != "" && req.Status != "active" {
		if err := h.Store.UpdateUserStatus(r.Context(), user.ID, req.Status); err != nil {
			core.WriteStoreError(w, err)
			return
		}
		user.Status = req.Status
	}
	audit.Record(r, h.Deps, "create_user", "user", user.ID, map[string]any{"email": user.Email})
	httpx.WriteJSON(w, http.StatusCreated, user)
}

func (h Handlers) Get(w http.ResponseWriter, r *http.Request) {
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

// Logs returns a paginated request-log view for one user (admin drill-down).
func (h Handlers) Logs(w http.ResponseWriter, r *http.Request) {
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

// Transactions returns a user's wallet ledger (admin drill-down).
func (h Handlers) Transactions(w http.ResponseWriter, r *http.Request) {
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

func (h Handlers) Update(w http.ResponseWriter, r *http.Request) {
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
	audit.Record(r, h.Deps, "update_user_status", "user", id, map[string]any{"status": req.Status})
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
	audit.Record(r, h.Deps, "assign_role", "user", id, map[string]any{"role": req.Role})
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "assigned"})
}

func (h Handlers) RevokeRole(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	slug := r.PathValue("slug")
	if err := h.Store.RevokeRole(r.Context(), id, slug); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	audit.Record(r, h.Deps, "revoke_role", "user", id, map[string]any{"role": slug})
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
	audit.Record(r, h.Deps, "adjust_credits", "user", req.UserID, map[string]any{"amount": req.Amount})
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "user_id": req.UserID, "amount": req.Amount})
}
