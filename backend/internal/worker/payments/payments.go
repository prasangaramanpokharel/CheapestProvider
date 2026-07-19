// Package payments holds the periodic worker that expires abandoned top-ups.
// An unpaid OxaPay invoice (~60 min lifetime) would otherwise sit 'pending'
// forever; the scheduler fires this job to flip stale rows to 'expired' so the
// billing history reflects reality.
package payments

import (
	"context"
	"time"
)

// staleAfter is how long a pending payment may live before it is considered a
// dead invoice. Comfortably past the OxaPay invoice lifetime.
const staleAfter = 2 * time.Hour

// Expirer is the slice of the datastore this worker needs.
type Expirer interface {
	ExpireStalePayments(ctx context.Context, olderThan time.Duration) (int64, error)
}

// ExpireJob marks stale pending payments expired. It satisfies queue.Job.
type ExpireJob struct {
	Store Expirer
}

func (j ExpireJob) Name() string { return "payments.expire_stale" }

func (j ExpireJob) Run(ctx context.Context) error {
	_, err := j.Store.ExpireStalePayments(ctx, staleAfter)
	return err
}
