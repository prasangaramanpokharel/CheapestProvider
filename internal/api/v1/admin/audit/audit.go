// Package audit records admin actions to the audit log. It lives in its own
// leaf package so every admin feature subpackage can record actions without
// importing the parent admin package (which imports them for Register).
package audit

import (
	"encoding/json"
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/store"
)

// Record logs an admin action (best-effort — never blocks the response).
func Record(r *http.Request, d *core.Deps, action, targetType, targetID string, meta map[string]any) {
	actor := middleware.UserID(r.Context())
	var raw json.RawMessage
	if meta != nil {
		raw, _ = json.Marshal(meta)
	}
	_ = d.Store.InsertAudit(r.Context(), store.AuditParams{
		ActorUserID: &actor, Action: action,
		TargetType: &targetType, TargetID: &targetID, Metadata: raw,
	})
}
