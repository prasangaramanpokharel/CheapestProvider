// Package khalti implements payment.Provider + payment.Verifier against the
// Khalti KPG-2 ePayment API. Unlike OxaPay, Khalti has no signed webhook:
// payment is confirmed by a server-side lookup after the payer is redirected
// back. The base URL is injectable for tests (sandbox by default).
package khalti

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// DefaultBaseURL is the Khalti sandbox API root. Production is
// https://khalti.com/api/v2.
const DefaultBaseURL = "https://dev.khalti.com/api/v2"

// Client is a Khalti-backed payment provider.
type Client struct {
	secretKey  string
	baseURL    string
	httpClient *http.Client
}

// New constructs a Client. If baseURL is empty, DefaultBaseURL (sandbox) is used.
func New(secretKey, baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		secretKey:  secretKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpx.Client(30 * time.Second),
	}
}

func (c *Client) Name() string { return "khalti" }

// post sends a JSON body to path with the Khalti key auth header.
func (c *Client) post(ctx context.Context, path string, body any) ([]byte, int, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, 0, fmt.Errorf("khalti: marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Key "+c.secretKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("khalti: request failed: %w", err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("khalti: read body: %w", err)
	}
	return out, resp.StatusCode, nil
}

type initiateResponse struct {
	PIDX       string `json:"pidx"`
	PaymentURL string `json:"payment_url"`
	ExpiresAt  string `json:"expires_at"`
	Detail     string `json:"detail"` // populated on error
}

// CreateInvoice initiates a Khalti ePayment. req.AmountUSD carries the NPR
// rupee amount (the handler converts USD→NPR); Khalti expects paisa.
func (c *Client) CreateInvoice(ctx context.Context, req payment.InvoiceRequest) (payment.Invoice, error) {
	paisa := int64(math.Round(req.AmountUSD * 100))
	name := req.Description
	if name == "" {
		name = "Credit top-up"
	}
	raw, status, err := c.post(ctx, "/epayment/initiate/", map[string]any{
		"return_url":          req.ReturnURL,
		"website_url":         req.ReturnURL,
		"amount":              paisa,
		"purchase_order_id":   req.OrderID,
		"purchase_order_name": name,
	})
	if err != nil {
		return payment.Invoice{}, err
	}

	var d initiateResponse
	if uerr := json.Unmarshal(raw, &d); uerr != nil {
		return payment.Invoice{}, fmt.Errorf("khalti: decode initiate (status %d): %w", status, uerr)
	}
	if status != http.StatusOK || d.PIDX == "" || d.PaymentURL == "" {
		msg := d.Detail
		if msg == "" {
			msg = string(raw)
		}
		return payment.Invoice{}, fmt.Errorf("khalti: initiate error (status %d): %s", status, msg)
	}
	return payment.Invoice{TrackID: d.PIDX, PaymentURL: d.PaymentURL}, nil
}

type lookupResponse struct {
	PIDX          string `json:"pidx"`
	Status        string `json:"status"`
	TotalAmount   int64  `json:"total_amount"`
	TransactionID string `json:"transaction_id"`
	Detail        string `json:"detail"`
}

// Lookup confirms a payment by pidx via the Khalti lookup endpoint.
func (c *Client) Lookup(ctx context.Context, ref string) (payment.WebhookEvent, error) {
	raw, status, err := c.post(ctx, "/epayment/lookup/", map[string]any{"pidx": ref})
	if err != nil {
		return payment.WebhookEvent{}, err
	}
	var d lookupResponse
	if uerr := json.Unmarshal(raw, &d); uerr != nil {
		return payment.WebhookEvent{}, fmt.Errorf("khalti: decode lookup (status %d): %w", status, uerr)
	}
	if status != http.StatusOK || d.PIDX == "" {
		msg := d.Detail
		if msg == "" {
			msg = string(raw)
		}
		return payment.WebhookEvent{}, fmt.Errorf("khalti: lookup error (status %d): %s", status, msg)
	}
	return payment.WebhookEvent{
		TrackID:  d.PIDX,
		Status:   d.Status,
		Type:     "epayment",
		Amount:   float64(d.TotalAmount) / 100, // paisa → NPR
		Currency: "NPR",
		Raw:      append([]byte(nil), raw...),
	}, nil
}

// VerifyWebhook is unused for Khalti (no signed webhook); always false so the
// webhook route rejects any spoofed Khalti callback.
func (c *Client) VerifyWebhook(rawBody []byte, headers http.Header) bool { return false }

// ParseWebhook is unused for Khalti; kept to satisfy payment.Provider.
func (c *Client) ParseWebhook(rawBody []byte) (payment.WebhookEvent, error) {
	return payment.WebhookEvent{}, fmt.Errorf("khalti: webhooks unsupported; use Lookup")
}

// IsPaid reports whether a Khalti status means funds were received. Only
// "Completed" is settled money.
func (c *Client) IsPaid(status string) bool {
	return strings.EqualFold(status, "Completed")
}
