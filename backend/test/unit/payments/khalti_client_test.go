package payments

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/payment/khalti"
)

func TestKhaltiCreateInvoice(t *testing.T) {
	var gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/epayment/initiate/" {
			t.Errorf("path = %q", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Write([]byte(`{"pidx":"pidx_9","payment_url":"https://test-pay.khalti.com/?pidx=pidx_9","expires_at":"2026-01-01"}`))
	}))
	defer srv.Close()

	c := khalti.New("secret-key", srv.URL)
	// AmountUSD carries the NPR rupee amount; Khalti expects paisa (×100).
	inv, err := c.CreateInvoice(context.Background(), payment.InvoiceRequest{
		AmountUSD: 1520, Currency: "NPR", OrderID: "pay_1", ReturnURL: "http://rt",
	})
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	if inv.TrackID != "pidx_9" || inv.PaymentURL != "https://test-pay.khalti.com/?pidx=pidx_9" {
		t.Fatalf("invoice = %+v", inv)
	}
	if gotAuth != "Key secret-key" {
		t.Fatalf("Authorization header = %q", gotAuth)
	}
	if gotBody["amount"].(float64) != 152000 { // 1520 NPR × 100 = paisa
		t.Fatalf("amount paisa = %v, want 152000", gotBody["amount"])
	}
	if gotBody["purchase_order_id"] != "pay_1" {
		t.Fatalf("purchase_order_id = %v", gotBody["purchase_order_id"])
	}
}

func TestKhaltiCreateInvoiceError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"detail":"invalid amount"}`))
	}))
	defer srv.Close()
	c := khalti.New("k", srv.URL)
	if _, err := c.CreateInvoice(context.Background(), payment.InvoiceRequest{AmountUSD: -1}); err == nil {
		t.Fatal("expected error on 400")
	}
}

func TestKhaltiLookup(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/epayment/lookup/" {
			t.Errorf("path = %q", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Write([]byte(`{"pidx":"pidx_9","status":"Completed","total_amount":152000,"transaction_id":"txn_1"}`))
	}))
	defer srv.Close()

	c := khalti.New("k", srv.URL)
	ev, err := c.Lookup(context.Background(), "pidx_9")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if gotBody["pidx"] != "pidx_9" {
		t.Fatalf("lookup body pidx = %v", gotBody["pidx"])
	}
	if ev.Status != "Completed" || ev.Amount != 1520 || ev.Currency != "NPR" {
		t.Fatalf("event = %+v", ev)
	}
	if !c.IsPaid(ev.Status) {
		t.Fatal("Completed not treated as paid")
	}
}

func TestKhaltiIsPaid(t *testing.T) {
	c := khalti.New("k", "")
	if !c.IsPaid("Completed") || !c.IsPaid("completed") {
		t.Fatal("Completed not recognized as paid")
	}
	if c.IsPaid("Pending") || c.IsPaid("Refunded") || c.IsPaid("Expired") {
		t.Fatal("non-completed status treated as paid")
	}
	// Khalti satisfies both Provider and Verifier.
	var _ payment.Provider = c
	var _ payment.Verifier = c
}
