// Package invoice serves a printable payment receipt a user can download.
package invoice

import (
	"html/template"
	"net/http"
	"strconv"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

const brand = "CheapestModel"

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

type receiptData struct {
	Brand     string
	ReceiptNo string
	Reference string
	Name      string
	Email     string
	Amount    string
	Currency  string
	Credits   string
	Status    string
	IssuedAt  string
	PaidAt    string
}

// Receipt renders a completed payment as a self-contained printable HTML page
// the browser downloads. Owner-checked; only settled payments have a receipt.
func (h Handlers) Receipt(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	pm, err := h.Store.GetUserPayment(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if pm.Status != "completed" {
		httpx.WriteError(w, http.StatusConflict, "not_paid", "a receipt is available only for completed payments")
		return
	}

	name, email := "", ""
	if u, uerr := h.Store.GetUserByID(r.Context(), userID); uerr == nil {
		email = u.Email
		if u.Name != nil {
			name = *u.Name
		}
	}
	if name == "" {
		name = email
	}
	paidAt := pm.CreatedAt
	if pm.PaidAt != nil {
		paidAt = *pm.PaidAt
	}
	ref := pm.ID
	if pm.ExternalPaymentID != nil && *pm.ExternalPaymentID != "" {
		ref = *pm.ExternalPaymentID
	}

	data := receiptData{
		Brand:     brand,
		ReceiptNo: shortID(pm.ID),
		Reference: ref,
		Name:      name,
		Email:     email,
		Amount:    money(pm.Amount),
		Currency:  pm.Currency,
		Credits:   money(pm.CreditsAwarded),
		Status:    "Paid",
		IssuedAt:  pm.CreatedAt.Format("Jan 2, 2006"),
		PaidAt:    paidAt.Format("Jan 2, 2006 15:04 MST"),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"receipt-"+data.ReceiptNo+".html\"")
	if err := receiptTemplate.Execute(w, data); err != nil {
		h.Logger.Warn("render receipt failed", "error", err, "payment", pm.ID)
	}
}

func shortID(id string) string {
	if len(id) >= 8 {
		return id[:8]
	}
	return id
}

func money(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

var receiptTemplate = template.Must(template.New("receipt").Parse(receiptHTML))
