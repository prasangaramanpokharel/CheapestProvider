package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/payment/oxapay"
)

func TestOxaPayCreateInvoice(t *testing.T) {
	var gotKey string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/payment/invoice" {
			t.Errorf("path = %q", r.URL.Path)
		}
		gotKey = r.Header.Get("merchant_api_key")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		// OxaPay returns "error":{} (empty object) on success — regression guard.
		w.Write([]byte(`{"data":{"track_id":"trk_9","payment_url":"https://pay.oxapay.com/trk_9","expired_at":1710000000},"error":{},"message":"Operation completed successfully!","status":200}`))
	}))
	defer srv.Close()

	c := oxapay.New("secret-key", srv.URL)
	inv, err := c.CreateInvoice(context.Background(), payment.InvoiceRequest{
		AmountUSD: 10, Currency: "USD", OrderID: "pay_1", CallbackURL: "http://cb", ReturnURL: "http://rt",
	})
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	if inv.TrackID != "trk_9" || inv.PaymentURL != "https://pay.oxapay.com/trk_9" {
		t.Fatalf("invoice = %+v", inv)
	}
	if gotKey != "secret-key" {
		t.Fatalf("merchant_api_key header = %q", gotKey)
	}
	if gotBody["amount"].(float64) != 10 || gotBody["order_id"] != "pay_1" {
		t.Fatalf("request body = %v", gotBody)
	}
}

func TestOxaPayCreateInvoiceError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"data":{},"error":{"message":"bad amount"},"status":400}`))
	}))
	defer srv.Close()
	c := oxapay.New("k", srv.URL)
	if _, err := c.CreateInvoice(context.Background(), payment.InvoiceRequest{AmountUSD: -1}); err == nil {
		t.Fatal("expected error on 400")
	}
}

func TestOxaPayVerifyWebhook(t *testing.T) {
	key := "my-merchant-key"
	c := oxapay.New(key, "")
	body := []byte(`{"track_id":"t","status":"Paid","type":"invoice","order_id":"o"}`)

	mac := hmac.New(sha512.New, []byte(key))
	mac.Write(body)
	valid := hex.EncodeToString(mac.Sum(nil))

	h := http.Header{}
	h.Set("HMAC", valid)
	if !c.VerifyWebhook(body, h) {
		t.Fatal("valid HMAC rejected")
	}

	h.Set("HMAC", "deadbeef")
	if c.VerifyWebhook(body, h) {
		t.Fatal("invalid HMAC accepted")
	}

	if c.VerifyWebhook(body, http.Header{}) {
		t.Fatal("missing HMAC accepted")
	}
}

func TestOxaPayIsPaidAndParse(t *testing.T) {
	c := oxapay.New("k", "")
	if !c.IsPaid("Paid") || !c.IsPaid("paid") || !c.IsPaid("manual_accept") {
		t.Fatal("paid statuses not recognized")
	}
	if c.IsPaid("Paying") || c.IsPaid("expired") {
		t.Fatal("non-paid status treated as paid")
	}
	ev, err := c.ParseWebhook([]byte(`{"track_id":"t1","order_id":"o1","status":"Paid","type":"invoice","amount":10,"currency":"USD"}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if ev.OrderID != "o1" || ev.Status != "Paid" {
		t.Fatalf("event = %+v", ev)
	}
}
