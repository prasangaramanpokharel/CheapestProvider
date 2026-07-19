// Package payment defines the pluggable payment-gateway contract. Adding a
// gateway = implement Provider (see internal/payment/oxapay).
package payment

import (
	"context"
	"encoding/json"
	"net/http"
)

// InvoiceRequest asks a gateway to create a hosted payment.
type InvoiceRequest struct {
	AmountUSD   float64
	Currency    string // fiat currency of the amount, e.g. "USD"
	OrderID     string // our payments.id
	Description string
	CallbackURL string // webhook (IPN) URL
	ReturnURL   string // where the payer lands after paying
	Email       string
	LifetimeMin int
}

// Invoice is the gateway's response: a link to send the payer to.
type Invoice struct {
	TrackID    string // gateway's payment id
	PaymentURL string
	ExpiresAt  int64
}

// WebhookEvent is a normalized inbound payment notification.
type WebhookEvent struct {
	TrackID  string
	OrderID  string
	Status   string // provider status, e.g. "Paid"
	Type     string // e.g. "invoice"
	Amount   float64
	Currency string
	Raw      json.RawMessage
}

// Provider is a pluggable payment gateway.
type Provider interface {
	Name() string
	CreateInvoice(ctx context.Context, req InvoiceRequest) (Invoice, error)
	// VerifyWebhook authenticates a raw callback body against its headers.
	VerifyWebhook(rawBody []byte, headers http.Header) bool
	ParseWebhook(rawBody []byte) (WebhookEvent, error)
	// IsPaid reports whether a provider status means funds were received.
	IsPaid(status string) bool
}

// Verifier is implemented by gateways that confirm payment by server-side
// lookup (Khalti) instead of a signed webhook (OxaPay). ref is the gateway's
// tracking id (Khalti's pidx).
type Verifier interface {
	Lookup(ctx context.Context, ref string) (WebhookEvent, error)
}

// FailureReporter is implemented by gateways that can tell, from a status, that
// an invoice is terminally dead (expired/failed) so a pending payment can be
// closed out immediately instead of waiting for the sweeper.
type FailureReporter interface {
	IsFailed(status string) bool
}
