// Package usage holds the background worker that persists a usage_logs row off
// the HTTP request path. The chat pipeline builds the record after billing and
// hands it here; the actual INSERT then runs on the queue's worker pool so the
// response returns without waiting on the write.
package usage

import (
	"context"

	"github.com/prasanga/ai-gateway/internal/store"
)

// Recorder is the slice of the datastore this worker needs.
type Recorder interface {
	InsertUsageLog(ctx context.Context, p store.UsageParams) (string, error)
}

// Job is a queued usage-log insert. It satisfies queue.Job.
type Job struct {
	Store  Recorder
	Params store.UsageParams
}

func (j Job) Name() string { return "usage.insert" }

func (j Job) Run(ctx context.Context) error {
	_, err := j.Store.InsertUsageLog(ctx, j.Params)
	return err
}
