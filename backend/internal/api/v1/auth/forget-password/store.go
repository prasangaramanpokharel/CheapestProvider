package forgetpassword

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the public forgot-password / reset-password endpoints.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Pub("POST /api/v1/auth/forgot-password", h.ForgotPassword)
	rt.Pub("POST /api/v1/auth/reset-password", h.ResetPassword)
}
