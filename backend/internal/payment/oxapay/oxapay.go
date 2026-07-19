// Package oxapay implements payment.Provider against the OxaPay v1 crypto API.
// See .skills/oxapay/skill.md. The base URL is injectable for tests.
package oxapay

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// DefaultBaseURL is the OxaPay v1 API root.
const DefaultBaseURL = "https://api.oxapay.com/v1"

// Client is an OxaPay-backed payment provider.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// New constructs a Client. If baseURL is empty, DefaultBaseURL is used.
func New(apiKey, baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpx.Client(30 * time.Second),
	}
}

func (c *Client) Name() string { return "oxapay" }

type envelope struct {
	Data    json.RawMessage `json:"data"`
	Message string          `json:"message"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error"`
	Status int `json:"status"`
}

type invoiceData struct {
	TrackID    string `json:"track_id"`
	PaymentURL string `json:"payment_url"`
	ExpiredAt  int64  `json:"expired_at"`
}

// CreateInvoice creates a hosted payment and returns its URL + track id.
func (c *Client) CreateInvoice(ctx context.Context, req payment.InvoiceRequest) (payment.Invoice, error) {
	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}
	lifetime := req.LifetimeMin
	if lifetime < 15 || lifetime > 2880 {
		lifetime = 60
	}
	body, _ := json.Marshal(map[string]any{
		"amount":       req.AmountUSD,
		"currency":     currency,
		"lifetime":     lifetime,
		"callback_url": req.CallbackURL,
		"return_url":   req.ReturnURL,
		"order_id":     req.OrderID,
		"description":  req.Description,
		"email":        req.Email,
	})

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/payment/invoice", bytes.NewReader(body))
	if err != nil {
		return payment.Invoice{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("merchant_api_key", c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return payment.Invoice{}, fmt.Errorf("oxapay: request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return payment.Invoice{}, fmt.Errorf("oxapay: read response (status %d): %w", resp.StatusCode, err)
	}

	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return payment.Invoice{}, fmt.Errorf("oxapay: decode (status %d): %w", resp.StatusCode, err)
	}
	// OxaPay returns "error":{} (empty object) on success and a populated
	// {type,key,message} on failure — so only a non-empty message is an error.
	if resp.StatusCode != http.StatusOK || (env.Error != nil && env.Error.Message != "") {
		msg := env.Message
		if env.Error != nil && env.Error.Message != "" {
			msg = env.Error.Message
		}
		return payment.Invoice{}, fmt.Errorf("oxapay: invoice error (status %d): %s", resp.StatusCode, msg)
	}

	var d invoiceData
	if err := json.Unmarshal(env.Data, &d); err != nil {
		return payment.Invoice{}, fmt.Errorf("oxapay: decode data: %w", err)
	}
	if d.TrackID == "" || d.PaymentURL == "" {
		return payment.Invoice{}, fmt.Errorf("oxapay: empty invoice response")
	}
	return payment.Invoice{TrackID: d.TrackID, PaymentURL: d.PaymentURL, ExpiresAt: d.ExpiredAt}, nil
}

// VerifyWebhook checks the HMAC header: HMAC-SHA512(rawBody, apiKey) in hex.
func (c *Client) VerifyWebhook(rawBody []byte, headers http.Header) bool {
	sig := headers.Get("HMAC")
	if sig == "" {
		return false
	}
	mac := hmac.New(sha512.New, []byte(c.apiKey))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(strings.ToLower(sig)), []byte(expected))
}

type webhookPayload struct {
	TrackID  string  `json:"track_id"`
	OrderID  string  `json:"order_id"`
	Status   string  `json:"status"`
	Type     string  `json:"type"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// ParseWebhook decodes a raw OxaPay callback body.
func (c *Client) ParseWebhook(rawBody []byte) (payment.WebhookEvent, error) {
	var p webhookPayload
	if err := json.Unmarshal(rawBody, &p); err != nil {
		return payment.WebhookEvent{}, err
	}
	return payment.WebhookEvent{
		TrackID: p.TrackID, OrderID: p.OrderID, Status: p.Status, Type: p.Type,
		Amount: p.Amount, Currency: p.Currency, Raw: append([]byte(nil), rawBody...),
	}, nil
}

// IsPaid reports whether an OxaPay status means funds were received.
func (c *Client) IsPaid(status string) bool {
	switch strings.ToLower(status) {
	case "paid", "manual_accept":
		return true
	default:
		return false
	}
}

// IsFailed reports whether an OxaPay status means the invoice is terminally
// dead (payer never funded it), so the pending payment can be expired at once.
func (c *Client) IsFailed(status string) bool {
	switch strings.ToLower(status) {
	case "expired", "failed", "canceled", "cancelled":
		return true
	default:
		return false
	}
}
