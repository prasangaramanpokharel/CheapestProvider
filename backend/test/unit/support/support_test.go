package support

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/test/helpers"
)

func TestTicketLifecycle(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, access := helpers.RegisterUser(t, e, "sup@test.local", "password123")

	// Create.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/support/tickets"), helpers.Bearer(access),
		map[string]any{"subject": "Cannot log in", "message": "Help, my key fails."})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var tk struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	helpers.Decode(t, body, &tk)
	if tk.ID == "" || tk.Status != "open" {
		t.Fatalf("bad ticket: %s", body)
	}

	// List.
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/support/tickets"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var list struct {
		Data []struct{ ID string } `json:"data"`
	}
	helpers.Decode(t, body, &list)
	if len(list.Data) != 1 {
		t.Fatalf("list len = %d, want 1", len(list.Data))
	}

	// Get with messages.
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/support/tickets/"+tk.ID), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var full struct {
		Messages []struct {
			Body    string `json:"body"`
			IsStaff bool   `json:"is_staff"`
		} `json:"messages"`
	}
	helpers.Decode(t, body, &full)
	if len(full.Messages) != 1 || full.Messages[0].Body != "Help, my key fails." {
		t.Fatalf("messages: %s", body)
	}

	// Reply.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/support/tickets/"+tk.ID+"/replies"), helpers.Bearer(access),
		map[string]any{"message": "Still broken."})
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/support/tickets/"+tk.ID), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	helpers.Decode(t, body, &full)
	if len(full.Messages) != 2 {
		t.Fatalf("after reply messages = %d, want 2", len(full.Messages))
	}
}

func TestTicketValidationAndAuth(t *testing.T) {
	e := helpers.NewTestEnv(t)
	// No auth.
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/support/tickets"), nil, nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)

	_, access := helpers.RegisterUser(t, e, "sup2@test.local", "password123")
	// Missing subject/message.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/support/tickets"), helpers.Bearer(access),
		map[string]any{"subject": ""})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
}

func TestTicketOwnershipIsolation(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, a1 := helpers.RegisterUser(t, e, "owner@test.local", "password123")
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/support/tickets"), helpers.Bearer(a1),
		map[string]any{"subject": "mine", "message": "secret"})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var tk struct{ ID string }
	helpers.Decode(t, body, &tk)

	// A different user cannot read it.
	_, a2 := helpers.RegisterUser(t, e, "intruder@test.local", "password123")
	status, _ = helpers.Do(t, http.MethodGet, e.URL("/api/v1/support/tickets/"+tk.ID), helpers.Bearer(a2), nil)
	helpers.AssertStatus(t, http.StatusNotFound, status, nil)
}

func TestAdminTicketReplyAndStatus(t *testing.T) {
	e := helpers.NewTestEnv(t)
	userID, uAccess := helpers.RegisterUser(t, e, "cust@test.local", "password123")
	_ = userID
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/support/tickets"), helpers.Bearer(uAccess),
		map[string]any{"subject": "billing", "message": "charge wrong"})
	helpers.AssertStatus(t, http.StatusCreated, status, body)
	var tk struct{ ID string }
	helpers.Decode(t, body, &tk)

	// Admin.
	adminID, aAccess := helpers.RegisterUser(t, e, "admin@test.local", "password123")
	_ = adminID
	if err := e.Store.AssignRole(t.Context(), adminID, "admin"); err != nil {
		t.Fatal(err)
	}

	// Admin lists + replies (staff) + closes.
	status, _ = helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/tickets"), helpers.Bearer(aAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/tickets/"+tk.ID+"/replies"), helpers.Bearer(aAccess),
		map[string]any{"message": "Refunded, sorry!"})
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	status, _ = helpers.Do(t, http.MethodPatch, e.URL("/api/v1/admin/tickets/"+tk.ID), helpers.Bearer(aAccess),
		map[string]any{"status": "resolved"})
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	// User sees the staff reply + resolved status.
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/support/tickets/"+tk.ID), helpers.Bearer(uAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var full struct {
		Status   string `json:"status"`
		Messages []struct {
			IsStaff bool `json:"is_staff"`
		} `json:"messages"`
	}
	helpers.Decode(t, body, &full)
	if full.Status != "resolved" {
		t.Fatalf("status = %q, want resolved", full.Status)
	}
	staff := false
	for _, m := range full.Messages {
		if m.IsStaff {
			staff = true
		}
	}
	if !staff {
		t.Fatal("expected a staff reply")
	}

	// Non-admin cannot access admin tickets.
	status, _ = helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/tickets"), helpers.Bearer(uAccess), nil)
	helpers.AssertStatus(t, http.StatusForbidden, status, nil)
}

// TestTicketListReportsMessageCount: the list endpoint omits message bodies but
// must report how many there are, so the UI can show a real count instead of 0.
// The detail endpoint is what carries the thread.
func TestTicketListReportsMessageCount(t *testing.T) {
	e := helpers.NewTestEnv(t)
	_, access := helpers.RegisterUser(t, e, "ticket-count@test.local", "password123")

	status, resp := helpers.Do(t, http.MethodPost, e.URL("/api/v1/support/tickets"), helpers.Bearer(access),
		map[string]any{"subject": "Billing", "message": "First message"})
	helpers.AssertStatus(t, http.StatusCreated, status, resp)
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	status, resp = helpers.Do(t, http.MethodPost,
		e.URL("/api/v1/support/tickets/"+created.ID+"/replies"), helpers.Bearer(access),
		map[string]any{"message": "Second message"})
	helpers.AssertStatus(t, http.StatusOK, status, resp)

	status, resp = helpers.Do(t, http.MethodGet, e.URL("/api/v1/support/tickets"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, resp)
	var list struct {
		Data []models.Ticket `json:"data"`
	}
	if err := json.Unmarshal(resp, &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Data) != 1 {
		t.Fatalf("want 1 ticket, got %d", len(list.Data))
	}
	if list.Data[0].MessageCount != 2 {
		t.Fatalf("message_count = %d, want 2", list.Data[0].MessageCount)
	}

	// The detail endpoint still carries the bodies.
	status, resp = helpers.Do(t, http.MethodGet, e.URL("/api/v1/support/tickets/"+created.ID), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusOK, status, resp)
	var detail models.Ticket
	if err := json.Unmarshal(resp, &detail); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if len(detail.Messages) != 2 {
		t.Fatalf("detail messages = %d, want 2", len(detail.Messages))
	}
}
