package auth

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts auth (public register/login/refresh/logout + password/email
// stubs) and the JWT-protected profile handlers, including their /api/v1/user
// aliases.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)

	rt.Pub("POST /api/v1/auth/register", h.Register)
	rt.Pub("POST /api/v1/auth/login", h.Login)
	rt.Pub("POST /api/v1/auth/neon", h.NeonExchange)
	rt.Pub("POST /api/v1/auth/refresh", h.Refresh)
	rt.Pub("POST /api/v1/auth/logout", h.Logout)
	rt.Authed("GET /api/v1/auth/me", h.Me)
	rt.Authed("PATCH /api/v1/auth/profile", h.UpdateProfile)
	rt.Authed("DELETE /api/v1/auth/account", h.DeleteAccount)
	rt.Pub("POST /api/v1/auth/forgot-password", core.Stub)
	rt.Pub("POST /api/v1/auth/reset-password", core.Stub)
	rt.Pub("POST /api/v1/auth/verify-email", core.Stub)
	rt.Pub("POST /api/v1/auth/resend-verification", core.Stub)

	// User (aliases of the auth profile handlers)
	rt.Authed("GET /api/v1/user", h.Me)
	rt.Authed("PATCH /api/v1/user", h.UpdateProfile)
	rt.Authed("DELETE /api/v1/user", h.DeleteAccount)
}
