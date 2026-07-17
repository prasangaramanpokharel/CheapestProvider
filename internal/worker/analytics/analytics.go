// Package analytics holds the periodic worker that pre-aggregates usage_logs
// into the usage_daily table. The scheduler fires it on an interval; each run
// recomputes today's (and yesterday's, to catch late-settling rows) totals so
// dashboards can read one row per day instead of scanning raw usage.
package analytics

import (
	"context"
	"time"
)

// Roller is the slice of the datastore this worker needs.
type Roller interface {
	RollupUsageDaily(ctx context.Context, day time.Time) (int64, error)
}

// RollupJob recomputes the daily usage aggregate. It satisfies queue.Job.
type RollupJob struct {
	Store Roller
}

func (j RollupJob) Name() string { return "analytics.rollup_daily" }

// Run refreshes today and yesterday (UTC). Yesterday is included because rows
// billed just before midnight, or settled on a detached context after the
// client disconnected, can land slightly after the day rolls over.
func (j RollupJob) Run(ctx context.Context) error {
	now := time.Now().UTC()
	for _, day := range []time.Time{now, now.AddDate(0, 0, -1)} {
		if _, err := j.Store.RollupUsageDaily(ctx, day); err != nil {
			return err
		}
	}
	return nil
}
