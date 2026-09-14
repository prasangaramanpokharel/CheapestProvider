package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

const planCols = `id, name, price, duration_days, description,
	limit_5h_usd, limit_7d_usd, bonus_percent, status, created_at, updated_at`

func scanPlan(row pgx.Row) (models.Plan, error) {
	var p models.Plan
	err := row.Scan(&p.ID, &p.Name, &p.Price, &p.DurationDays, &p.Description,
		&p.Limit5hUSD, &p.Limit7dUSD, &p.BonusPercent, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// ListPlans returns plans, active first. When activeOnly, inactive plans are
// hidden (the user-facing catalog); admins pass false to see everything.
func (s *Store) ListPlans(ctx context.Context, activeOnly bool) ([]models.Plan, error) {
	sql := `SELECT ` + planCols + ` FROM plans`
	if activeOnly {
		sql += ` WHERE status = 'active'`
	}
	sql += ` ORDER BY price ASC, created_at ASC`
	rows, err := s.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Plan, 0)
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetPlan loads a plan by id.
func (s *Store) GetPlan(ctx context.Context, id string) (models.Plan, error) {
	p, err := scanPlan(s.pool.QueryRow(ctx, `SELECT `+planCols+` FROM plans WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Plan{}, ErrNotFound
	}
	return p, err
}

// GetPlanByName loads a plan by its unique name (used for the 'free' default).
func (s *Store) GetPlanByName(ctx context.Context, name string) (models.Plan, error) {
	p, err := scanPlan(s.pool.QueryRow(ctx, `SELECT `+planCols+` FROM plans WHERE name = $1`, name))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Plan{}, ErrNotFound
	}
	return p, err
}

// PlanParams describes a plan's editable fields.
type PlanParams struct {
	Name         string
	Price        float64
	DurationDays int
	Description  *string
	Limit5hUSD   float64
	Limit7dUSD   float64
	BonusPercent float64
	Status       string
}

// CreatePlan inserts a new plan. Returns ErrDuplicate on a name collision.
func (s *Store) CreatePlan(ctx context.Context, p PlanParams) (models.Plan, error) {
	plan, err := scanPlan(s.pool.QueryRow(ctx,
		`INSERT INTO plans (name, price, duration_days, description, limit_5h_usd, limit_7d_usd, bonus_percent, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE(NULLIF($8,''), 'active'))
		 RETURNING `+planCols,
		p.Name, p.Price, p.DurationDays, p.Description, p.Limit5hUSD, p.Limit7dUSD, p.BonusPercent, p.Status))
	if isUniqueViolation(err) {
		return models.Plan{}, ErrDuplicate
	}
	return plan, err
}

// UpdatePlan overwrites a plan's editable fields. Returns ErrNotFound if absent.
func (s *Store) UpdatePlan(ctx context.Context, id string, p PlanParams) (models.Plan, error) {
	plan, err := scanPlan(s.pool.QueryRow(ctx,
		`UPDATE plans SET name = $2, price = $3, duration_days = $4, description = $5,
		        limit_5h_usd = $6, limit_7d_usd = $7, bonus_percent = $8,
		        status = COALESCE(NULLIF($9,''), status)
		   WHERE id = $1
		 RETURNING `+planCols,
		id, p.Name, p.Price, p.DurationDays, p.Description, p.Limit5hUSD, p.Limit7dUSD, p.BonusPercent, p.Status))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Plan{}, ErrNotFound
	}
	if isUniqueViolation(err) {
		return models.Plan{}, ErrDuplicate
	}
	return plan, err
}

// DeletePlan removes a plan. The FK from plan_enrollments is ON DELETE RESTRICT,
// so a plan with enrollments cannot be deleted (returns the raw FK error).
func (s *Store) DeletePlan(ctx context.Context, id string) error {
	return s.execOwned(ctx, `DELETE FROM plans WHERE id = $1`, id)
}

const enrollCols = `e.id, e.user_id, e.plan_id, e.started_at, e.expiry_date,
	e.status, e.created_at, e.updated_at`

// EnrollUser activates a plan for a user. Any existing active enrollment is
// cancelled first so a user holds at most one active plan at a time. expiry is
// now + plan.duration_days.
func (s *Store) EnrollUser(ctx context.Context, userID, planID string) (models.PlanEnrollment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.PlanEnrollment{}, err
	}
	defer tx.Rollback(ctx)

	var duration int
	err = tx.QueryRow(ctx, `SELECT duration_days FROM plans WHERE id = $1 AND status = 'active'`, planID).Scan(&duration)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.PlanEnrollment{}, ErrNotFound
	}
	if err != nil {
		return models.PlanEnrollment{}, err
	}

	if _, err := tx.Exec(ctx,
		`UPDATE plan_enrollments SET status = 'cancelled' WHERE user_id = $1 AND status = 'active'`,
		userID); err != nil {
		return models.PlanEnrollment{}, err
	}

	var e models.PlanEnrollment
	err = tx.QueryRow(ctx,
		`INSERT INTO plan_enrollments (user_id, plan_id, expiry_date, status)
		 VALUES ($1, $2, now() + make_interval(days => $3), 'active')
		 RETURNING id, user_id, plan_id, started_at, expiry_date, status, created_at, updated_at`,
		userID, planID, duration).
		Scan(&e.ID, &e.UserID, &e.PlanID, &e.StartedAt, &e.ExpiryDate, &e.Status, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return models.PlanEnrollment{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.PlanEnrollment{}, err
	}
	return e, nil
}

// GetActiveEnrollment returns a user's current (unexpired, active) enrollment
// with its plan joined. Returns ErrNotFound when the user has no active plan.
func (s *Store) GetActiveEnrollment(ctx context.Context, userID string) (models.PlanEnrollment, error) {
	var e models.PlanEnrollment
	var p models.Plan
	err := s.pool.QueryRow(ctx,
		`SELECT `+enrollCols+`,
		        p.id, p.name, p.price, p.duration_days, p.description,
		        p.limit_5h_usd, p.limit_7d_usd, p.bonus_percent, p.status, p.created_at, p.updated_at
		   FROM plan_enrollments e
		   JOIN plans p ON p.id = e.plan_id
		  WHERE e.user_id = $1 AND e.status = 'active' AND e.expiry_date > now()
		  ORDER BY e.expiry_date DESC
		  LIMIT 1`, userID).
		Scan(&e.ID, &e.UserID, &e.PlanID, &e.StartedAt, &e.ExpiryDate, &e.Status, &e.CreatedAt, &e.UpdatedAt,
			&p.ID, &p.Name, &p.Price, &p.DurationDays, &p.Description,
			&p.Limit5hUSD, &p.Limit7dUSD, &p.BonusPercent, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.PlanEnrollment{}, ErrNotFound
	}
	if err != nil {
		return models.PlanEnrollment{}, err
	}
	e.Plan = &p
	return e, nil
}

// WindowSpendUSD returns the user's total usage spend (credits_charged, which is
// USD-denominated) in the trailing window ending now.
func (s *Store) WindowSpendUSD(ctx context.Context, userID string, window time.Duration) (float64, error) {
	var spent float64
	err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(sum(credits_charged), 0)
		   FROM usage_logs
		  WHERE user_id = $1 AND created_at > now() - make_interval(secs => $2)`,
		userID, window.Seconds()).Scan(&spent)
	return spent, err
}

// ExpireStaleEnrollments flips active plan enrollments whose expiry_date is in
// the past to status='expired'. Returns the number of rows updated. Called by
// the background scheduler so the DB reflects reality and GetActiveEnrollment
// (which already gates on expiry_date > now()) is in sync with the status column.
func (s *Store) ExpireStaleEnrollments(ctx context.Context) (int64, error) {
	ct, err := s.pool.Exec(ctx,
		`UPDATE plan_enrollments
		    SET status = 'expired', updated_at = now()
		  WHERE status = 'active' AND expiry_date < now()`)
	if err != nil {
		return 0, err
	}
	return ct.RowsAffected(), nil
}

