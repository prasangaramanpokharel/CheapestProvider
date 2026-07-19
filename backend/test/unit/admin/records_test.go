package admin

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/helpers"
)

// The platform-wide admin record endpoints all require the admin role and
// return a paginated {data,...} envelope.
func TestAdminRecordEndpoints(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "admin@test.local")

	paths := []string{
		"/api/v1/admin/logs",
		"/api/v1/admin/errors",
		"/api/v1/admin/transactions",
		"/api/v1/admin/api-keys",
		"/api/v1/admin/referrals",
		"/api/v1/admin/webhooks",
		"/api/v1/admin/roles",
		"/api/v1/admin/admins",
	}
	for _, p := range paths {
		// Non-admin is forbidden.
		_, access := helpers.RegisterUser(t, e, "u"+p[len(p)-4:]+"@test.local", "password123")
		status, body := helpers.Do(t, http.MethodGet, e.URL(p), helpers.Bearer(access), nil)
		helpers.AssertStatus(t, http.StatusForbidden, status, body)

		// Admin gets a 200 with a data array.
		status, body = helpers.Do(t, http.MethodGet, e.URL(p), helpers.Bearer(adminAccess), nil)
		helpers.AssertStatus(t, http.StatusOK, status, body)
		var res struct {
			Data []map[string]any `json:"data"`
		}
		helpers.Decode(t, body, &res)
		if res.Data == nil {
			t.Fatalf("%s: expected a data array, got %s", p, body)
		}
	}
}

// The admins endpoint lists users holding the admin role.
func TestAdminAdminsListsRoleHolders(t *testing.T) {
	e := helpers.NewTestEnv(t)
	adminAccess := makeAdmin(t, e, "boss@test.local")

	status, body := helpers.Do(t, http.MethodGet, e.URL("/api/v1/admin/admins"), helpers.Bearer(adminAccess), nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
	var res struct {
		Data []struct {
			Email string   `json:"email"`
			Roles []string `json:"roles"`
		} `json:"data"`
	}
	helpers.Decode(t, body, &res)
	var found bool
	for _, m := range res.Data {
		if m.Email == "boss@test.local" {
			found = true
		}
	}
	if !found {
		t.Fatalf("admin not listed among admins: %s", body)
	}
}
