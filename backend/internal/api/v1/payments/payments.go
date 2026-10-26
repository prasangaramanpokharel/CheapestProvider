// Package payments implements crypto top-ups (OxaPay) and the IPN webhook.
package payments

import (
	"context"
	"fmt"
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
	Amount    float64 `json:"amount"`               // USD
	Method    string  `json:"method,omitempty"`     // "oxapay" (default) | "khalti"
	PackageID string  `json:"package_id,omitempty"` // optional admin package for bonus credits
	PlanID    string  `json:"plan_id,omitempty"`    // optional plan to buy (enrolls on settle)
}

// provider resolves the gateway for a method slug, falling back to the default
// Payments provider. Returns nil if nothing is configured for that method.
func (h Handlers) provider(method string) payment.Provider {
	if method == "" {
		return h.Payments
	}
	if p := h.PaymentBySlug(method); p != nil {
		return p
	}
	// Back-compat: the default provider may be registered without a map entry.
	if h.Payments != nil && h.Payments.Name() == method {
		return h.Payments
	}
	return nil
}

func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())

	var req createRequest
	// amount is optional when buying a plan/package (the server fixes the price);
	// a plain top-up must carry a positive amount.
	if err := httpx.Decode(r, &req); err != nil ||
		(req.Amount <= 0 && req.PlanID == "" && req.PackageID == "") {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "a positive amount is required")
		return
	}

	prov := h.provider(req.Method)
	if prov == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "payments_unavailable", "payment method not configured")
		return
	}

	// A plain top-up (no plan/package) must meet the admin-configured minimum.
	// Plan/package purchases have server-fixed prices, so the floor doesn't apply.
	if req.PlanID == "" && req.PackageID == "" {
		if min, merr := h.Store.GetMinTopUpUSD(r.Context()); merr == nil && min > 0 && req.Amount < min {
			httpx.WriteError(w, http.StatusBadRequest, "amount_too_low",
				fmt.Sprintf("minimum top-up is %.2f USD", min))
			return
		}
	}

	rate, err := h.Store.GetUSDToCreditRate(r.Context())
	if err != nil || rate <= 0 {
		rate = 1.0
	}

	// A selected package fixes the paid amount to its price and grants bonus
	// credits on top (price * (1 + bonus%)). Custom top-ups carry no bonus.
	// bonusMult stays 1.0 unless a valid active package is chosen.
	bonusMult := 1.0
	if req.PackageID != "" {
		pkg, perr := h.Store.GetCreditPackage(r.Context(), req.PackageID)
		if perr != nil {
			core.WriteStoreError(w, perr)
			return
		}
		req.Amount = pkg.Price
		bonusMult = 1 + pkg.BonusPercent/100
	}

	// Buying a plan works exactly like a package (fixed price + bonus credit) but
	// also carries the plan id so settlement enrolls it. The wallet is credited
	// price*(1+bonus%); pay-as-you-go billing then spends that balance.
	var planID *string
	if req.PlanID != "" {
		plan, perr := h.Store.GetPlan(r.Context(), req.PlanID)
		if perr != nil {
			core.WriteStoreError(w, perr)
			return
		}
		req.Amount = plan.Price
		bonusMult = 1 + plan.BonusPercent/100
		planID = &plan.ID
	}

	// Khalti is priced in NPR; OxaPay (and default) in USD. Credits always
	// derive from the USD amount so top-up value is provider-independent.
	currency := "USD"
	invoiceAmount := req.Amount
	if prov.Name() == "khalti" {
		npr, nerr := h.Store.GetUSDToNPR(r.Context())
		if nerr != nil || npr <= 0 {
			npr = 152
		}
		currency = "NPR"
		invoiceAmount = req.Amount * npr
	}

	pm, err := h.Store.CreatePayment(r.Context(), store.CreatePaymentParams{
		UserID: userID, ProviderSlug: prov.Name(), Amount: invoiceAmount,
		Currency: currency, CreditsAwarded: req.Amount * rate * bonusMult, ExchangeRate: rate,
		PlanID: planID,
	})
	if err != nil {
		h.Logger.Error("create payment record failed", "error", err, "user", userID, "provider", prov.Name())
		core.WriteStoreError(w, err)
		return
	}

	inv, err := prov.CreateInvoice(r.Context(), payment.InvoiceRequest{
		AmountUSD:   invoiceAmount,
		Currency:    currency,
		OrderID:     pm.ID,
		Description: "Credit top-up",
		CallbackURL: h.PublicBaseURL + "/api/v1/payments/webhook",
		ReturnURL:   h.frontendURL() + "/payments/return?id=" + pm.ID,
	})
	if err != nil {
		h.Logger.Error("create invoice failed", "error", err, "payment", pm.ID, "provider", prov.Name())
		// Clean up the orphaned pending record so history stays accurate.
		if delErr := h.Store.ExpirePendingPayment(r.Context(), pm.ID); delErr != nil {
			h.Logger.Warn("expire orphaned payment failed", "error", delErr, "payment", pm.ID)
		}
		httpx.WriteError(w, http.StatusBadGateway, "provider_error", "could not create payment with the selected provider")
		return
	}
	if err := h.Store.SetPaymentExternalID(r.Context(), pm.ID, inv.TrackID, inv.PaymentURL); err != nil {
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

// Verify confirms a payment by server-side lookup (Khalti has no signed
// webhook). Owner-checked; idempotent — settling twice credits once.
func (h Handlers) Verify(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	pm, err := h.Store.GetUserPayment(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}

	prov := h.provider(pm.Provider)
	if prov == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "payments_unavailable", "payment method not configured")
		return
	}
	verifier, ok := prov.(payment.Verifier)
	if !ok {
		// No lookup capability (e.g. OxaPay settles via webhook): return as-is.
		httpx.WriteJSON(w, http.StatusOK, pm)
		return
	}
	if pm.ExternalPaymentID == nil || *pm.ExternalPaymentID == "" {
		httpx.WriteError(w, http.StatusConflict, "no_reference", "payment has no gateway reference yet")
		return
	}

	event, err := verifier.Lookup(r.Context(), *pm.ExternalPaymentID)
	if err != nil {
		h.Logger.Warn("payment lookup failed", "error", err, "payment", pm.ID)
		httpx.WriteError(w, http.StatusBadGateway, "provider_error", "could not verify payment")
		return
	}
	if err := h.settle(r.Context(), pm.ID, pm.UserID, event, prov); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not settle payment")
		return
	}

	updated, err := h.Store.GetUserPayment(r.Context(), userID, pm.ID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}

// settle records a payment event idempotently and, when the status means paid,
// credits the wallet once and releases the referral bonus. Shared by the
// webhook (OxaPay) and lookup (Khalti) paths.
func (h Handlers) settle(ctx context.Context, paymentID, payUserID string, event payment.WebhookEvent, prov payment.Provider) error {
	eventKey := strings.ToLower(event.Status)
	inserted, err := h.Store.RecordPaymentEvent(ctx, paymentID, eventKey, "payment."+eventKey, event.Raw)
	if err != nil {
		return err
	}
	if !inserted {
		return nil
	}
	// A terminal-failure status (OxaPay "Expired"/"Failed") closes the pending
	// payment out at once, so history stops showing a dead invoice as pending.
	if fr, ok := prov.(payment.FailureReporter); ok && fr.IsFailed(event.Status) {
		return h.Store.ExpirePendingPayment(ctx, paymentID)
	}
	if !prov.IsPaid(event.Status) {
		return nil
	}
	credited, err := h.Store.SettlePayment(ctx, paymentID)
	if err != nil {
		return err
	}
	// First successful top-up releases the referral bonus to both sides.
	if credited {
		reward, rerr := h.Store.GetReferralReward(ctx)
		if rerr != nil || reward <= 0 {
			reward = 5
		}
		if _, err := h.Store.RewardReferralOnFirstTopUp(ctx, payUserID, reward); err != nil {
			h.Logger.Warn("referral reward failed", "error", err, "user", payUserID)
		}
	}
	return nil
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

	if err := h.settle(r.Context(), pm.ID, pm.UserID, event, h.Payments); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not process webhook")
		return
	}
	writeOK(w)
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}
