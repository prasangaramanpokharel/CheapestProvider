package store

import "context"

// HasRole reports whether the user holds the given role slug.
func (s *Store) HasRole(ctx context.Context, userID, slug string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (
		    SELECT 1 FROM user_roles ur
		    JOIN roles r ON r.id = ur.role_id
		    WHERE ur.user_id = $1 AND r.slug = $2)`,
		userID, slug).Scan(&exists)
	return exists, err
}

// UserRoles returns the role slugs held by a user.
func (s *Store) UserRoles(ctx context.Context, userID string) ([]string, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT r.slug FROM user_roles ur
		   JOIN roles r ON r.id = ur.role_id
		  WHERE ur.user_id = $1 ORDER BY r.slug`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// AssignRole grants a role (by slug) to a user. Idempotent.
func (s *Store) AssignRole(ctx context.Context, userID, slug string) error {
	ct, err := s.pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id)
		 SELECT $1, r.id FROM roles r WHERE r.slug = $2
		 ON CONFLICT (user_id, role_id) DO NOTHING`,
		userID, slug)
	if err != nil {
		return err
	}
	// Zero rows can mean either the role slug is unknown or it was already granted.
	if ct.RowsAffected() == 0 {
		var roleExists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM roles WHERE slug=$1)`, slug).Scan(&roleExists); err != nil {
			return err
		}
		if !roleExists {
			return ErrNotFound
		}
	}
	return nil
}

// RevokeRole removes a role (by slug) from a user.
func (s *Store) RevokeRole(ctx context.Context, userID, slug string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM user_roles ur USING roles r
		  WHERE ur.role_id = r.id AND ur.user_id = $1 AND r.slug = $2`,
		userID, slug)
	return err
}
