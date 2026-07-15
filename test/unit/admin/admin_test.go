package admin

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/helpers"
)

// makeAdmin registers a user and grants them the admin role.
func makeAdmin(t *testing.T, e *helpers.TestEnv, email string) string {
	t.Helper()
	userID, access := helpers.RegisterUser(t, e, email, "password123")
	if err := e.Store.AssignRole(t.Context(), userID, "admin"); err != nil {
		t.Fatalf("assign admin: %v", err)
	}
	return access
}

func TestAdminRoutesRequireAdminRole(t *testing.T) {
	e := helpers.NewTestEnv(t)

	// No token → 401.
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/users"), nil, nil)
	helpers.AssertStatus(t, http.StatusUnauthorized, status, nil)

	// Authenticated non-admin → 403.
	_, access := helpers.RegisterUser(t, e, "plain@test.local", "password123")
	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/users"), helpers.Bearer(access), nil)
	helpers.AssertStatus(t, http.StatusForbidden, status, body)
	helpers.AssertErrorCode(t, body, "forbidden")

	// Admin → 200.
	adminAccess := makeAdmin(t, e, "admin@test.local")
	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/users"), helpers.Bearer(adminAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
}

func TestAdminCreditWallet(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "admin@test.local")
	targetID, _ := helpers.RegisterUser(t, e, "target@test.local", "password123")

	// Credit 50.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/credits"), helpers.Bearer(adminAccess),
		map[string]any{"user_id": targetID, "amount": 50, "description": "welcome bonus"})
	helpers.AssertStatus(t, http.StatusOK, status, body)

	w, _ := e.Store.GetWalletByUser(t.Context(), targetID)
	if w.Balance != 50 {
		t.Fatalf("balance = %v, want 50", w.Balance)
	}
	if e.Store.LedgerCount() != 1 {
		t.Fatalf("ledger entries = %d, want 1", e.Store.LedgerCount())
	}

	// Debit 20 (negative amount).
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/credits"), helpers.Bearer(adminAccess),
		map[string]any{"user_id": targetID, "amount": -20})
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	w, _ = e.Store.GetWalletByUser(t.Context(), targetID)
	if w.Balance != 30 {
		t.Fatalf("balance after debit = %v, want 30", w.Balance)
	}
}

func TestAdminCreditValidation(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "admin@test.local")
	// Missing user_id / zero amount → 400.
	status, body := helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/credits"), helpers.Bearer(adminAccess),
		map[string]any{"amount": 0})
	helpers.AssertStatus(t, http.StatusBadRequest, status, body)
}

func TestAdminAssignRevokeRole(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "admin@test.local")
	targetID, targetAccess := helpers.RegisterUser(t, e, "promote@test.local", "password123")

	// Target can't hit admin routes yet.
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/users"), helpers.Bearer(targetAccess), nil)
	helpers.AssertStatus(t, http.StatusForbidden, status, nil)

	// Admin promotes target.
	status, _ = helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/users/"+targetID+"/roles"),
		helpers.Bearer(adminAccess), map[string]any{"role": "admin"})
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	// Now target can.
	status, _ = helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/users"), helpers.Bearer(targetAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, nil)

	// Revoke.
	status, _ = helpers.Do(t, http.MethodDelete, e.URL("/api/v1/admin/users/"+targetID+"/roles/admin"),
		helpers.Bearer(adminAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, nil)
	status, _ = helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/users"), helpers.Bearer(targetAccess), nil)
	helpers.AssertStatus(t, http.StatusForbidden, status, nil)
}

func TestAuthMeIncludesRoles(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "admin@test.local")
	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/auth/me"), helpers.Bearer(adminAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var me struct {
		Roles []string `json:"roles"`
	}
	helpers.Decode(t, body, &me)
	found := false
	for _, r := range me.Roles {
		if r == "admin" {
			found = true
		}
	}
	if !found {
		t.Fatalf("/auth/me roles = %v, want to include admin", me.Roles)
	}
}

func TestAdminUsageAndAudit(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "admin@test.local")
	targetID, _ := helpers.RegisterUser(t, e, "t@test.local", "password123")

	// A credit action should be auditable.
	helpers.Do(t, http.MethodPost, e.URL("/api/v1/admin/credits"), helpers.Bearer(adminAccess),
		map[string]any{"user_id": targetID, "amount": 10})

	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/usage"), helpers.Bearer(adminAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)

	status, body = helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/audit"), helpers.Bearer(adminAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var audit struct {
		Data []struct{ Action string } `json:"data"`
	}
	helpers.Decode(t, body, &audit)
	if len(audit.Data) == 0 {
		t.Fatal("expected at least one audit entry after crediting")
	}
}
