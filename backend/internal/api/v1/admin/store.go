// Package admin is the admin control plane entry point. Each feature lives in
// its own subpackage (users, catalog, plans, creditpackages, redeemcodes,
// settings, analytics, tickets), with that module's routes in its own store.go.
// This central store.go only fans out to each module's Register.
package admin

import (
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/analytics"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/catalog"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/creditpackages"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/plans"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/providersettings"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/records"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/redeemcodes"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/settings"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/tickets"
	"github.com/prasanga/ai-gateway/internal/api/v1/admin/users"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
)

// Register mounts every admin feature module on the admin (JWT + admin role)
// registration plane.
func Register(admin core.Register, d *core.Deps) {
	users.Register(admin, d)
	catalog.Register(admin, d)
	plans.Register(admin, d)
	creditpackages.Register(admin, d)
	redeemcodes.Register(admin, d)
	settings.Register(admin, d)
	analytics.Register(admin, d)
	tickets.Register(admin, d)
	records.Register(admin, d)
	providersettings.Register(admin, d)
}
