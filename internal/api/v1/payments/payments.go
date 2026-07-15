// Package payments implements crypto top-ups (OxaPay) and the IPN webhook.
package payments

import (
	"io"
	"net/http"
	"strings"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

const maxWebhookBody = 1 << 20 // 1 MiB

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// frontendURL is where the web app lives (payment return page). Falls back to
// the gateway's public URL when unset.
func (h Handlers) frontendURL() string {
	if u := h.Config.FrontendBaseURL; u != "" {
		return u
	}
	return h.PublicBaseURL
}

type createRequest struct {
	Amount float64 `json:"amount"` // USD
}

func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	if h.Payments == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "payments_unavailable", "no payment provider configured")
		return
	}
	userID := middleware.UserID(r.Context())

	var req createRequest
	if err := httpx.Decode(r, &req); err != nil || req.Amount <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "a positive amount is required")
		return
	}

	rate, err := h.Store.GetUSDToCreditRate(r.Context())
	if err != nil || rate <= 0 {
		rate = 1.0
	}

	pm, err := h.Store.CreatePayment(r.Context(), store.CreatePaymentParams{
		UserID: userID, ProviderSlug: h.Payments.Name(), Amount: req.Amount,
		Currency: "USD", CreditsAwarded: req.Amount * rate, ExchangeRate: rate,
	})
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}

	inv, err := h.Payments.CreateInvoice(r.Context(), payment.InvoiceRequest{
		AmountUSD:   req.Amount,
		Currency:    "USD",
		OrderID:     pm.ID,
		Description: "Credit top-up",
		CallbackURL: h.PublicBaseURL + "/api/v1/payments/webhook",
		ReturnURL:   h.frontendURL() + "/payments/return?id=" + pm.ID,
	})
	if err != nil {
		h.Logger.Warn("create invoice failed", "error", err, "payment", pm.ID)
		httpx.WriteError(w, http.StatusBadGateway, "provider_error", "could not create payment")
		return
	}
	if err := h.Store.SetPaymentExternalID(r.Context(), pm.ID, inv.TrackID); err != nil {
		h.Logger.Warn("set external id failed", "error", err, "payment", pm.ID)
	}

	pm.PaymentURL = inv.PaymentURL
	pm.ExternalPaymentID = &inv.TrackID
	httpx.WriteJSON(w, http.StatusCreated, pm)
}

func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	limit, offset := core.Pagination(r, 50)
	payments, err := h.Store.ListUserPayments(r.Context(), userID, limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": payments, "limit": limit, "offset": offset})
}

func (h Handlers) Get(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	pm, err := h.Store.GetUserPayment(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pm)
}

// Webhook processes an OxaPay IPN. Public, but HMAC-verified.
// Must return 200 with body "OK" so the gateway stops retrying.
func (h Handlers) Webhook(w http.ResponseWriter, r *http.Request) {
	if h.Payments == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "payments_unavailable", "no payment provider configured")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "could not read body")
		return
	}

	if !h.Payments.VerifyWebhook(raw, r.Header) {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_signature", "webhook signature mismatch")
		return
	}

	event, err := h.Payments.ParseWebhook(raw)
	if err != nil || event.OrderID == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "unparseable webhook")
		return
	}

	pm, err := h.Store.GetPaymentByID(r.Context(), event.OrderID)
	if err != nil {
		// Unknown payment: acknowledge so the provider stops retrying.
		writeOK(w)
		return
	}

	// Idempotency: record this (payment, status) event exactly once.
	eventKey := strings.ToLower(event.Status)
	inserted, err := h.Store.RecordPaymentEvent(r.Context(), pm.ID, eventKey, "payment."+eventKey, event.Raw)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not record event")
		return
	}
	if inserted && h.Payments.IsPaid(event.Status) {
		credited, err := h.Store.SettlePayment(r.Context(), pm.ID)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not settle payment")
			return
		}
		// First successful top-up releases the referral bonus to both sides.
		if credited {
			reward, rerr := h.Store.GetReferralReward(r.Context())
			if rerr != nil || reward <= 0 {
				reward = 5
			}
			if _, err := h.Store.RewardReferralOnFirstTopUp(r.Context(), pm.UserID, reward); err != nil {
				h.Logger.Warn("referral reward failed", "error", err, "user", pm.UserID)
			}
		}
	}
	writeOK(w)
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}
