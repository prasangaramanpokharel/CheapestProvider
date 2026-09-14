// Package plans holds the periodic worker that expires stale plan enrollments.
// A plan whose expiry_date has passed but whose status is still 'active' would
// continue to appear as active in the UI; the scheduler fires this job to flip
// such rows to 'expired' so the billing history and plan page stay accurate.
package plans

import "context"

// Expirer is the slice of the datastore this worker needs.
type Expirer interface {
	ExpireStaleEnrollments(ctx context.Context) (int64, error)
}

// ExpireJob marks expired plan enrollments. It satisfies queue.Job.
type ExpireJob struct {
	Store Expirer
}

func (j ExpireJob) Name() string { return "plans.expire_stale" }

func (j ExpireJob) Run(ctx context.Context) error {
	_, err := j.Store.ExpireStaleEnrollments(ctx)
	return err
}
