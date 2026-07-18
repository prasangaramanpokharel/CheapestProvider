package store

import (
	"context"
	"encoding/json"

	"github.com/prasanga/ai-gateway/internal/models"
)

// AuditParams describes one admin action to record.
type AuditParams struct {
	ActorUserID *string
	Action      string
	TargetType  *string
	TargetID    *string
	Metadata    json.RawMessage
}

// InsertAudit appends an audit-log entry.
func (s *Store) InsertAudit(ctx context.Context, p AuditParams) error {
	meta := p.Metadata
	if len(meta) == 0 {
		meta = json.RawMessage(`{}`)
	}
	_, err := s.pool.Exec(ctx,
		`INSERT INTO audit_logs (actor_user_id, action, target_type, target_id, metadata)
		 VALUES ($1, $2, $3, $4, $5)`,
		p.ActorUserID, p.Action, p.TargetType, p.TargetID, meta)
	return err
}

// ListAudit returns audit entries, newest first.
func (s *Store) ListAudit(ctx context.Context, limit, offset int) ([]models.AuditLog, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT id, actor_user_id, action, target_type, target_id, metadata, created_at
		   FROM audit_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.AuditLog, 0)
	for rows.Next() {
		var a models.AuditLog
		if err := rows.Scan(&a.ID, &a.ActorUserID, &a.Action, &a.TargetType, &a.TargetID, &a.Metadata, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
