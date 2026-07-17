package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

const creditPackageCols = `id, name, price_usd, bonus_percent, sort_order, status, created_at, updated_at`

func scanCreditPackage(row pgx.Row) (models.CreditPackage, error) {
	var p models.CreditPackage
	err := row.Scan(&p.ID, &p.Name, &p.Price, &p.BonusPercent, &p.SortOrder,
		&p.Status, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// ListCreditPackages returns packages ordered for display. When activeOnly,
// inactive packages are hidden (the user-facing catalog).
func (s *Store) ListCreditPackages(ctx context.Context, activeOnly bool) ([]models.CreditPackage, error) {
	sql := `SELECT ` + creditPackageCols + ` FROM credit_packages`
	if activeOnly {
		sql += ` WHERE status = 'active'`
	}
	sql += ` ORDER BY sort_order ASC, price_usd ASC`
	rows, err := s.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.CreditPackage, 0)
	for rows.Next() {
		p, err := scanCreditPackage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetCreditPackage loads an active package by id. Used at payment time to apply
// the bonus, so inactive packages are treated as absent.
func (s *Store) GetCreditPackage(ctx context.Context, id string) (models.CreditPackage, error) {
	p, err := scanCreditPackage(s.pool.QueryRow(ctx,
		`SELECT `+creditPackageCols+` FROM credit_packages WHERE id = $1 AND status = 'active'`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.CreditPackage{}, ErrNotFound
	}
	return p, err
}

// CreditPackageParams describes a package's editable fields.
type CreditPackageParams struct {
	Name         string
	Price        float64
	BonusPercent float64
	SortOrder    int
	Status       string
}

// CreateCreditPackage inserts a new package.
func (s *Store) CreateCreditPackage(ctx context.Context, p CreditPackageParams) (models.CreditPackage, error) {
	return scanCreditPackage(s.pool.QueryRow(ctx,
		`INSERT INTO credit_packages (name, price_usd, bonus_percent, sort_order, status)
		 VALUES ($1, $2, $3, $4, COALESCE(NULLIF($5,''), 'active'))
		 RETURNING `+creditPackageCols,
		p.Name, p.Price, p.BonusPercent, p.SortOrder, p.Status))
}

// UpdateCreditPackage overwrites a package's editable fields.
func (s *Store) UpdateCreditPackage(ctx context.Context, id string, p CreditPackageParams) (models.CreditPackage, error) {
	pkg, err := scanCreditPackage(s.pool.QueryRow(ctx,
		`UPDATE credit_packages SET name = $2, price_usd = $3, bonus_percent = $4,
		        sort_order = $5, status = COALESCE(NULLIF($6,''), status)
		   WHERE id = $1
		 RETURNING `+creditPackageCols,
		id, p.Name, p.Price, p.BonusPercent, p.SortOrder, p.Status))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.CreditPackage{}, ErrNotFound
	}
	return pkg, err
}

// DeleteCreditPackage removes a package.
func (s *Store) DeleteCreditPackage(ctx context.Context, id string) error {
	return s.execOwned(ctx, `DELETE FROM credit_packages WHERE id = $1`, id)
}
