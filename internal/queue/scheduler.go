package queue

import (
	"context"
	"sync"
	"time"
)

// Scheduler fires registered tasks on fixed intervals by publishing them to the
// Queue, so periodic work (analytics rollups, future cache refresh) runs on the
// same worker pool without its own goroutine per task.
type Scheduler struct {
	queue  *Queue
	tasks  []scheduledTask
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

type scheduledTask struct {
	every time.Duration
	job   Job
}

// NewScheduler builds a scheduler that dispatches onto q.
func NewScheduler(q *Queue) *Scheduler {
	return &Scheduler{queue: q}
}

// Every registers a job to run on the given interval. Must be called before Start.
func (s *Scheduler) Every(d time.Duration, job Job) {
	s.tasks = append(s.tasks, scheduledTask{every: d, job: job})
}

// Start launches one ticker goroutine per task. Each fire publishes the job to
// the worker pool. The first run happens immediately so caches/rollups warm at
// boot rather than after the first interval.
func (s *Scheduler) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	for _, t := range s.tasks {
		s.wg.Add(1)
		go func(t scheduledTask) {
			defer s.wg.Done()
			s.queue.Publish(t.job)
			ticker := time.NewTicker(t.every)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					s.queue.Publish(t.job)
				}
			}
		}(t)
	}
}

// Stop halts all tickers and waits for the goroutines to exit.
func (s *Scheduler) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
}
