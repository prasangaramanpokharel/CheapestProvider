package core

import (
	"context"
	"errors"
	"time"

	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/internal/store"
)

// Spend-limit windows. Fixed by product spec (5-hour and 7-day rolling caps);
// the per-plan dollar cap for each is stored on the plan.
const (
	Window5h = 5 * time.Hour
	Window7d = 7 * 24 * time.Hour
)

// EffectivePlan returns the user's active plan, falling back to the built-in
// 'free' tier when the user has no active enrollment. A zero Plan is returned
// (no error) only if neither an enrollment nor a 'free' plan exists, in which
// case limits are treated as unlimited by callers.
func (d *Deps) EffectivePlan(ctx context.Context, userID string) (models.Plan, error) {
	e, err := d.Store.GetActiveEnrollment(ctx, userID)
	if err == nil && e.Plan != nil {
		return *e.Plan, nil
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return models.Plan{}, err
	}
	free, ferr := d.Store.GetPlanByName(ctx, "free")
	if errors.Is(ferr, store.ErrNotFound) {
		return models.Plan{}, nil
	}
	return free, ferr
}

// UsageLimits reports the user's spend in each window against their plan caps.
func (d *Deps) UsageLimits(ctx context.Context, userID string) (models.UsageLimits, error) {
	plan, err := d.EffectivePlan(ctx, userID)
	if err != nil {
		return models.UsageLimits{}, err
	}
	spent5h, err := d.Store.WindowSpendUSD(ctx, userID, Window5h)
	if err != nil {
		return models.UsageLimits{}, err
	}
	spent7d, err := d.Store.WindowSpendUSD(ctx, userID, Window7d)
	if err != nil {
		return models.UsageLimits{}, err
	}
	return models.UsageLimits{
		Plan: plan.Name,
		Windows: []models.UsageWindow{
			window("5h", spent5h, plan.Limit5hUSD),
			window("7d", spent7d, plan.Limit7dUSD),
		},
	}, nil
}

func window(name string, spent, limit float64) models.UsageWindow {
	remaining := limit - spent
	if remaining < 0 {
		remaining = 0
	}
	return models.UsageWindow{Window: name, SpentUSD: spent, LimitUSD: limit, Remaining: remaining}
}

// CheckSpendLimit returns a non-nil window when the user has already met or
// exceeded a plan cap in that window; nil means the request may proceed. A cap
// of 0 means unlimited for that window.
func (d *Deps) CheckSpendLimit(ctx context.Context, userID string) (*models.UsageWindow, error) {
	plan, err := d.EffectivePlan(ctx, userID)
	if err != nil {
		return nil, err
	}
	return d.CheckSpendLimitForPlan(ctx, userID, plan)
}

// CheckSpendLimitForPlan is CheckSpendLimit with the plan already resolved, so
// the hot path can look the plan up once and reuse it here.
func (d *Deps) CheckSpendLimitForPlan(ctx context.Context, userID string, plan models.Plan) (*models.UsageWindow, error) {
	checks := []struct {
		name  string
		win   time.Duration
		limit float64
	}{
		{"5h", Window5h, plan.Limit5hUSD},
		{"7d", Window7d, plan.Limit7dUSD},
	}
	for _, c := range checks {
		if c.limit <= 0 {
			continue // unlimited window
		}
		spent, err := d.Store.WindowSpendUSD(ctx, userID, c.win)
		if err != nil {
			return nil, err
		}
		if spent >= c.limit {
			exceeded := window(c.name, spent, c.limit)
			return &exceeded, nil
		}
	}
	return nil, nil
}
