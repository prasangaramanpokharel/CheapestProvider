package payments

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/helpers"
)

// createPayment registers a user and creates a pending payment, returning
// (access token, userID, paymentID).
func createPayment(t *testing.T, e *helpers.TestEnv, amount float64) (string, string, string) {
	t.Helper()
	userID, access := helpers.RegisterUser(t, e, fmt.Sprintf("pay-%.0f@test.local", amount*1000+float64(len(t.Name()))), "password123")
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments"), helpers.Bearer(access),
		map[string]any{"amount": amount})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var pm struct {
		ID             string  `json:"id"`
		PaymentURL     string  `json:"payment_url"`
		CreditsAwarded float64 `json:"credits_awarded"`
	}
	helpers.Decode(t, body, &pm)
	if pm.PaymentURL == "" || pm.ID == "" {
		t.Fatalf("missing payment url/id: %s", body)
	}
	return access, userID, pm.ID
}

func webhookBody(orderID, status string) string {
	return fmt.Sprintf(`{"track_id":"trk_test","order_id":%q,"status":%q,"type":"invoice","amount":10,"currency":"USD"}`, orderID, status)
}

func TestPaymentCreateReturnsURL(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, _, id := createPayment(t, e, 10)
	if id == "" {
		t.Fatal("no payment id")
	}
}

func TestPaymentCreateValidation(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, access := helpers.RegisterUser(t, e, "v@test.local", "password123")
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments"), helpers.Bearer(access),
		map[string]any{"amount": 0})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
}

func TestWebhookCreditsWalletOnPaid(t *testing.T) {
	e := helpers.NewTestEnv(t)
	access, userID, id := createPayment(t, e, 10) // 10 USD × rate 1 = 10 credits

	// Balance is 0 before payment.
	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 0 {
		t.Fatalf("starting balance = %v", w.Balance)
	}

	// Valid webhook with status Paid.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/webhook"),
		map[string]string{"HMAC": "valid"}, webhookBody(id, "Paid"))
	helpers.AssertStatus(t, http.StatusOK, status, body)
	if string(body) != "OK" {
		t.Fatalf("webhook body = %q, want OK", body)
	}

	// Wallet credited.
	w, _ = e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 10 {
		t.Fatalf("balance after paid = %v, want 10", w.Balance)
	}

	// Payment marked completed.
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/payments/"+id), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var pm struct{ Status string }
	helpers.Decode(t, body, &pm)
	if pm.Status != "completed" {
		t.Fatalf("payment status = %q, want completed", pm.Status)
	}
}

func TestWebhookIdempotent(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, userID, id := createPayment(t, e, 10)

	// Deliver the same Paid webhook three times.
	for i := 0; i < 3; i++ {
		status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/webhook"),
			map[string]string{"HMAC": "valid"}, webhookBody(id, "Paid"))
		helpers.AssertStatus(t, http.StatusOK, status, nil)
	}
	// Credited exactly once.
	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 10 {
		t.Fatalf("balance = %v, want 10 (credited once despite 3 callbacks)", w.Balance)
	}
}

func TestWebhookRejectsBadSignature(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, userID, id := createPayment(t, e, 10)

	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/webhook"),
		map[string]string{"HMAC": "wrong"}, webhookBody(id, "Paid"))
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)

	// No credit applied.
	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 0 {
		t.Fatalf("balance = %v, want 0 (bad signature must not credit)", w.Balance)
	}
}

func TestWebhookPayingDoesNotCredit(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, userID, id := createPayment(t, e, 10)

	// "Paying" (not paid) → acknowledged but no credit.
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/webhook"),
		map[string]string{"HMAC": "valid"}, webhookBody(id, "Paying"))
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 0 {
		t.Fatalf("balance = %v, want 0 (Paying must not credit)", w.Balance)
	}
}

func TestPaymentsRequireAuth(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/payments"), nil, nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)
}

// createKhaltiPayment registers a user and creates a Khalti payment, returning
// (access token, userID, paymentID).
func createKhaltiPayment(t *testing.T, e *helpers.TestEnv, amount float64) (string, string, string) {
	t.Helper()
	userID, access := helpers.RegisterUser(t, e, fmt.Sprintf("khalti-%.0f@test.local", amount*1000+float64(len(t.Name()))), "password123")
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments"), helpers.Bearer(access),
		map[string]any{"amount": amount, "method": "khalti"})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var pm struct {
		ID         string `json:"id"`
		PaymentURL string `json:"payment_url"`
		Provider   string `json:"provider"`
		Currency   string `json:"currency"`
	}
	helpers.Decode(t, body, &pm)
	if pm.PaymentURL == "" || pm.ID == "" {
		t.Fatalf("missing payment url/id: %s", body)
	}
	if pm.Provider != "khalti" || pm.Currency != "NPR" {
		t.Fatalf("khalti payment = %+v, want provider=khalti currency=NPR", pm)
	}
	return access, userID, pm.ID
}

func TestKhaltiVerifyCreditsWalletOnce(t *testing.T) {
	e := helpers.NewTestEnv(t)
	e.Khalti.LookupStatus = "Completed"
	access, userID, id := createKhaltiPayment(t, e, 10) // 10 USD × rate 1 = 10 credits

	// Verify → lookup returns Completed → wallet credited.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/"+id+"/verify"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var pm struct{ Status string }
	helpers.Decode(t, body, &pm)
	if pm.Status != "completed" {
		t.Fatalf("payment status = %q, want completed", pm.Status)
	}

	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 10 {
		t.Fatalf("balance after verify = %v, want 10", w.Balance)
	}

	// Second verify is idempotent — no double credit.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/"+id+"/verify"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	w, _ = e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 10 {
		t.Fatalf("balance after second verify = %v, want 10 (credited once)", w.Balance)
	}
}

func TestKhaltiVerifyPendingDoesNotCredit(t *testing.T) {
	e := helpers.NewTestEnv(t)
	e.Khalti.LookupStatus = "Pending"
	access, userID, id := createKhaltiPayment(t, e, 10)

	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/"+id+"/verify"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 0 {
		t.Fatalf("balance = %v, want 0 (Pending must not credit)", w.Balance)
	}
}
