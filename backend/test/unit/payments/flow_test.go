package payments

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/models"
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

// An OxaPay "Expired" webhook closes a pending payment out so it no longer
// shows as pending in history — without crediting the wallet.
func TestWebhookExpiredMarksExpired(t *testing.T) {
	e := helpers.NewTestEnv(t)
	access, userID, id := createPayment(t, e, 10)

	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/webhook"),
		map[string]string{"HMAC": "valid"}, webhookBody(id, "Expired"))
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	// No credit applied.
	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 0 {
		t.Fatalf("balance = %v, want 0 (expired must not credit)", w.Balance)
	}

	// Status flipped to expired.
	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/payments/"+id), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var pm struct{ Status string }
	helpers.Decode(t, body, &pm)
	if pm.Status != "expired" {
		t.Fatalf("payment status = %q, want expired", pm.Status)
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

// A plan purchase credits the wallet with the plan's bonus and enrolls the plan
// only once the payment settles.
func TestPlanPurchaseCreditsAndEnrolls(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, access := helpers.RegisterUser(t, e, "planbuy@test.local", "password123")
	plan := e.Store.SeedPlan(models.Plan{Name: "pro", Price: 8, DurationDays: 30, BonusPercent: 4, Status: "active"})

	// Buy the plan: server fixes amount to the plan price and grants the bonus.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments"), helpers.Bearer(access),
		map[string]any{"plan_id": plan.ID})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var pm struct {
		ID             string  `json:"id"`
		Amount         float64 `json:"amount"`
		CreditsAwarded float64 `json:"credits_awarded"`
	}
	helpers.Decode(t, body, &pm)
	if pm.Amount != 8 || pm.CreditsAwarded != 8.32 {
		t.Fatalf("plan payment amount=%v credits=%v, want 8 / 8.32", pm.Amount, pm.CreditsAwarded)
	}

	// Not enrolled and not credited before settlement.
	if _, err := e.Store.GetActiveEnrollment(t.Context(), userID); err == nil {
		t.Fatal("enrolled before payment settled")
	}

	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments/webhook"),
		map[string]string{"HMAC": "valid"}, webhookBody(pm.ID, "Paid"))
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	w, _ := e.Store.GetWalletByUser(t.Context(), userID)
	if w.Balance != 8.32 {
		t.Fatalf("balance after plan purchase = %v, want 8.32", w.Balance)
	}
	enr, err := e.Store.GetActiveEnrollment(t.Context(), userID)
	if err != nil || enr.PlanID != plan.ID {
		t.Fatalf("enrollment after settle: %+v err=%v", enr, err)
	}
}

// A still-pending payment exposes a resume URL in the list, rebuilt from the
// stored track id, so the user can continue paying after a reload.
func TestPendingPaymentExposesResumeURL(t *testing.T) {
	e := helpers.NewTestEnv(t)
	access, _, id := createPayment(t, e, 10)

	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/payments"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var res struct {
		Data []struct {
			ID         string `json:"id"`
			Status     string `json:"status"`
			PaymentURL string `json:"payment_url"`
		} `json:"data"`
	}
	helpers.Decode(t, body, &res)
	var found bool
	for _, p := range res.Data {
		if p.ID == id {
			found = true
			if p.Status != "pending" || p.PaymentURL == "" {
				t.Fatalf("pending row = %+v, want status=pending with a payment_url", p)
			}
		}
	}
	if !found {
		t.Fatalf("payment %s not in list: %s", id, body)
	}
}

// A plain top-up below the admin-configured minimum is rejected; at or above it
// succeeds. Plan/package purchases (server-fixed price) bypass the floor.
func TestMinTopUpEnforced(t *testing.T) {
	e := helpers.NewTestEnv(t)
	e.Store.MinTopUp = 5
	_, access := helpers.RegisterUser(t, e, "mintopup@test.local", "password123")

	// Below the minimum → 400.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments"), helpers.Bearer(access),
		map[string]any{"amount": 3})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
	helpers.AssertErrorCode(t, body, "amount_too_low")

	// At the minimum → created.
	status, body = helpers.Do(t, http.MethodPost, e.URL("/api/v1/payments"), helpers.Bearer(access),
		map[string]any{"amount": 5})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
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
