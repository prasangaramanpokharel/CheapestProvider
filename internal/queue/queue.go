// Package queue is an in-process background job system: a bounded channel fed
// by Publish() and drained by a pool of worker goroutines. It exists to keep
// slow, non-critical work (usage logging, analytics) off the HTTP request path
// so responses return as soon as the provider answers.
//
// It is deliberately in-process (no Redis/broker): the gateway runs as a single
// server, so channels give the lowest latency with zero new infrastructure.
// Jobs are best-effort — a hard crash drops whatever is still buffered, which is
// acceptable for the non-critical work routed here (never for wallet billing,
// which stays synchronous in the chat pipeline).
package queue

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Job is a single unit of background work. It receives a fresh context (not the
// request's) so it survives the client disconnecting, and returns an error only
// for logging — the queue does not retry.
type Job interface {
	Run(ctx context.Context) error
	// Name labels the job in logs and metrics.
	Name() string
}

// JobFunc adapts a plain function into a Job.
type JobFunc struct {
	Label string
	Fn    func(ctx context.Context) error
}

func (j JobFunc) Run(ctx context.Context) error { return j.Fn(ctx) }
func (j JobFunc) Name() string                  { return j.Label }

// Queue is a fixed-size worker pool over a buffered channel.
type Queue struct {
	jobs    chan Job
	logger  *slog.Logger
	workers int
	// jobTimeout bounds a single job's run so a stuck job can't pin a worker.
	jobTimeout time.Duration

	wg       sync.WaitGroup
	stopOnce sync.Once
}

// Config tunes the pool. Zero values fall back to sane defaults.
type Config struct {
	Workers    int           // number of draining goroutines (default 4)
	Buffer     int           // channel capacity (default 1024)
	JobTimeout time.Duration // per-job deadline (default 15s)
}

// New builds a Queue. Call Start to spin up workers.
func New(cfg Config, logger *slog.Logger) *Queue {
	if cfg.Workers <= 0 {
		cfg.Workers = 4
	}
	if cfg.Buffer <= 0 {
		cfg.Buffer = 1024
	}
	if cfg.JobTimeout <= 0 {
		cfg.JobTimeout = 15 * time.Second
	}
	return &Queue{
		jobs:       make(chan Job, cfg.Buffer),
		logger:     logger,
		workers:    cfg.Workers,
		jobTimeout: cfg.JobTimeout,
	}
}

// Start launches the worker goroutines. Each drains jobs until the channel is
// closed by Shutdown.
func (q *Queue) Start() {
	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go q.worker()
	}
	q.logger.Info("queue started", "workers", q.workers, "buffer", cap(q.jobs))
}

func (q *Queue) worker() {
	defer q.wg.Done()
	for job := range q.jobs {
		q.run(job)
	}
}

// run executes one job under its own timeout, recovering from panics so a bad
// job never takes down a worker goroutine.
func (q *Queue) run(job Job) {
	defer func() {
		if r := recover(); r != nil {
			q.logger.Error("queue job panicked", "job", job.Name(), "panic", r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), q.jobTimeout)
	defer cancel()
	if err := job.Run(ctx); err != nil {
		q.logger.Warn("queue job failed", "job", job.Name(), "error", err)
	}
}

// Publish enqueues a job without blocking. If the buffer is full the job is
// dropped (and logged) rather than stalling the caller — the HTTP request must
// never wait on the queue. Returns false when the job was dropped.
func (q *Queue) Publish(job Job) bool {
	select {
	case q.jobs <- job:
		return true
	default:
		q.logger.Warn("queue full; job dropped", "job", job.Name())
		return false
	}
}

// Shutdown stops accepting work and waits for in-flight jobs to finish, up to
// the context deadline. Safe to call once; further calls are no-ops.
func (q *Queue) Shutdown(ctx context.Context) {
	q.stopOnce.Do(func() {
		close(q.jobs)
	})
	done := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		q.logger.Info("queue drained")
	case <-ctx.Done():
		q.logger.Warn("queue shutdown timed out; some jobs may be dropped")
	}
}
