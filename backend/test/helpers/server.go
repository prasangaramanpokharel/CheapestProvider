package helpers

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/pkg/auth"
)

// TestEnv bundles a fully wired in-memory gateway for handler tests.
type TestEnv struct {
	Server   *httptest.Server
	Store    *MemStore
	Tokens   *auth.TokenManager
	Provider *MockProvider
	Payments *FakePayments
	Khalti   *FakeKhalti
}

// NewTestEnv builds an httptest server backed by the in-memory store and a mock
// provider registered as "openai". No database or network is used. Accepts
// testing.TB so it works from both tests and benchmarks. Optional opts mutate
// the v1.Server before the router is built (e.g. to inject a response cache).
func NewTestEnv(t testing.TB, opts ...func(*v1.Server)) *TestEnv {
	t.Helper()
	st := NewMemStore()
	mock := &MockProvider{
		NameStr: "openai",
		Resp: provider.ChatResponse{
			ID: "resp-1", Model: "mock", Content: "ok", FinishReason: "stop",
			Usage: provider.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
		},
	}
	reg := registry.New()
	reg.Register(mock)
	tokens := auth.NewTokenManager("test-secret", time.Hour, 24*time.Hour)

	pay := &FakePayments{Invoice: payment.Invoice{TrackID: "trk_test", PaymentURL: "https://pay.mock/trk_test"}}
	khaltiPay := &FakeKhalti{Invoice: payment.Invoice{TrackID: "pidx_test", PaymentURL: "https://pay.mock/khalti/pidx_test"}}

	srv := &v1.Server{
		Store:           st,
		Registry:        reg,
		Tokens:          tokens,
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		DefaultProvider: "openai",
		Payments:        pay,
		PaymentProviders: map[string]payment.Provider{
			"oxapay": pay,
			"khalti": khaltiPay,
		},
		PublicBaseURL: "http://test.local",
	}
	for _, opt := range opts {
		opt(srv)
	}
	ts := httptest.NewServer(srv.NewRouter())
	t.Cleanup(ts.Close)

	return &TestEnv{Server: ts, Store: st, Tokens: tokens, Provider: mock, Payments: pay, Khalti: khaltiPay}
}

// FakePayments is a controllable payment.Provider for tests. VerifyWebhook
// returns true only when the "HMAC" header equals "valid".
type FakePayments struct {
	Invoice payment.Invoice
}

func (f *FakePayments) Name() string { return "oxapay" }

func (f *FakePayments) CreateInvoice(ctx context.Context, req payment.InvoiceRequest) (payment.Invoice, error) {
	return f.Invoice, nil
}

func (f *FakePayments) VerifyWebhook(rawBody []byte, headers http.Header) bool {
	return headers.Get("HMAC") == "valid"
}

func (f *FakePayments) ParseWebhook(rawBody []byte) (payment.WebhookEvent, error) {
	var p struct {
		TrackID  string  `json:"track_id"`
		OrderID  string  `json:"order_id"`
		Status   string  `json:"status"`
		Type     string  `json:"type"`
		Amount   float64 `json:"amount"`
		Currency string  `json:"currency"`
	}
	if err := json.Unmarshal(rawBody, &p); err != nil {
		return payment.WebhookEvent{}, err
	}
	return payment.WebhookEvent{
		TrackID: p.TrackID, OrderID: p.OrderID, Status: p.Status, Type: p.Type,
		Amount: p.Amount, Currency: p.Currency, Raw: rawBody,
	}, nil
}

func (f *FakePayments) IsPaid(status string) bool {
	return strings.ToLower(status) == "paid"
}

// IsFailed mirrors the real OxaPay provider so tests exercise the expiry path.
func (f *FakePayments) IsFailed(status string) bool {
	switch strings.ToLower(status) {
	case "expired", "failed", "canceled", "cancelled":
		return true
	default:
		return false
	}
}

// FakeKhalti is a controllable payment.Provider + payment.Verifier for tests.
// It settles via Lookup (no signed webhook), mirroring the real Khalti flow.
// LookupStatus controls what Lookup reports ("Completed" means paid).
type FakeKhalti struct {
	Invoice      payment.Invoice
	LookupStatus string
}

func (f *FakeKhalti) Name() string { return "khalti" }

func (f *FakeKhalti) CreateInvoice(ctx context.Context, req payment.InvoiceRequest) (payment.Invoice, error) {
	return f.Invoice, nil
}

func (f *FakeKhalti) VerifyWebhook(rawBody []byte, headers http.Header) bool { return false }

func (f *FakeKhalti) ParseWebhook(rawBody []byte) (payment.WebhookEvent, error) {
	return payment.WebhookEvent{}, io.EOF
}

func (f *FakeKhalti) IsPaid(status string) bool { return strings.EqualFold(status, "Completed") }

func (f *FakeKhalti) Lookup(ctx context.Context, ref string) (payment.WebhookEvent, error) {
	status := f.LookupStatus
	if status == "" {
		status = "Completed"
	}
	return payment.WebhookEvent{
		TrackID: ref, Status: status, Type: "epayment", Currency: "NPR",
		Raw: []byte(`{"pidx":"` + ref + `","status":"` + status + `"}`),
	}, nil
}

// URL returns the full URL for an API path (e.g. "/api/v1/health").
func (e *TestEnv) URL(path string) string { return e.Server.URL + path }

// MockProvider is a configurable provider.Provider for tests.
type MockProvider struct {
	NameStr string
	Resp    provider.ChatResponse
	Err     error
	Delay   time.Duration

	mu    sync.Mutex
	calls int
}

func (p *MockProvider) Name() string { return p.NameStr }

func (p *MockProvider) CreateMessage(ctx context.Context, _ provider.ChatRequest) (provider.ChatResponse, error) {
	p.mu.Lock()
	p.calls++
	p.mu.Unlock()

	if p.Delay > 0 {
		select {
		case <-time.After(p.Delay):
		case <-ctx.Done():
			return provider.ChatResponse{}, ctx.Err()
		}
	}
	if p.Err != nil {
		return provider.ChatResponse{}, p.Err
	}
	return p.Resp, nil
}

// CreateStream emits the configured Resp as a streamed completion: text deltas,
// then a Done event carrying the final usage and finish reason.
func (p *MockProvider) CreateStream(ctx context.Context, _ provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	p.mu.Lock()
	p.calls++
	p.mu.Unlock()

	if p.Delay > 0 {
		select {
		case <-time.After(p.Delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if p.Err != nil {
		return nil, p.Err
	}
	ch := make(chan provider.StreamEvent)
	go func() {
		defer close(ch)
		text := p.Resp.Content
		// Emit word-sized text deltas so stream assertions see multiple frames.
		for _, w := range strings.Fields(text) {
			select {
			case ch <- provider.StreamEvent{Text: w + " "}:
			case <-ctx.Done():
				return
			}
		}
		for _, tc := range p.Resp.ToolCalls {
			cp := tc
			select {
			case ch <- provider.StreamEvent{ToolCall: &cp}:
			case <-ctx.Done():
				return
			}
		}
		select {
		case ch <- provider.StreamEvent{Done: true, FinishReason: p.Resp.FinishReason, Usage: p.Resp.Usage}:
		case <-ctx.Done():
		}
	}()
	return ch, nil
}

// Calls returns how many times CreateMessage/CreateStream was invoked.
func (p *MockProvider) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

// WithNeon enables the Neon exchange endpoint against a test verifier.
func WithNeon(v *auth.NeonVerifier) func(*v1.Server) {
	return func(s *v1.Server) { s.Neon = v }
}

// FakeEmailer captures sent email for assertions. Safe for concurrent use.
type FakeEmailer struct {
	mu   sync.Mutex
	Sent []SentEmail
}

// SentEmail is one captured message.
type SentEmail struct {
	To      string
	Subject string
	HTML    string
}

func (f *FakeEmailer) Send(ctx context.Context, to, subject, html string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Sent = append(f.Sent, SentEmail{To: to, Subject: subject, HTML: html})
	return nil
}

// Messages returns a copy of the captured emails.
func (f *FakeEmailer) Messages() []SentEmail {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]SentEmail(nil), f.Sent...)
}

// WithEmailer wires a transactional email sender into the test gateway.
func WithEmailer(e *FakeEmailer) func(*v1.Server) {
	return func(s *v1.Server) { s.Emailer = e }
}
