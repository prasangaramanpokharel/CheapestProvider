# Skill: Background queue & workers

In-process job system that keeps slow, non-critical work off the HTTP request
path. **No broker** — the gateway is a single server, so a buffered channel +
worker goroutines give the lowest latency with zero new infrastructure.

## Pieces
- `internal/queue/queue.go` — `Queue`: fixed pool of workers draining a buffered
  channel. `New(Config, logger)` → `Start()` → `Publish(job)` → `Shutdown(ctx)`.
- `internal/queue/scheduler.go` — `Scheduler`: fires jobs on fixed intervals onto
  the same pool. `NewScheduler(q).Every(d, job)` then `Start()`. First run is
  immediate (warm at boot), one ticker goroutine per task, `Stop()` on shutdown.
- `internal/worker/usage` — `usage.Job` (`usage.insert`): writes one `usage_logs`
  row. Published per request from `chat.logUsage` ([[billing]]).
- `internal/worker/analytics` — `analytics.RollupJob` (`analytics.rollup_daily`):
  rolls usage into `usage_daily`. Scheduled every 10m in `cmd/gateway/main.go`.

## Config defaults (`queue.Config`, zero → default)
- `Workers` 4 · `Buffer` 1024 · `JobTimeout` 15s.
- Wired in `cmd/gateway/main.go`: `queue.New(Config{Workers:4, Buffer:1024}, logger)`.

## Contract
- **`Publish` never blocks.** Buffer full → job dropped + logged, returns `false`.
  The request must never wait on the queue.
- Each job runs under its own `context.Background()` with `JobTimeout`; a fresh
  context (not the request's) so it survives client disconnect.
- Panics are recovered per job — a bad job never kills a worker.
- No retries: `Run` returning an error is logged only. Jobs are **best-effort**;
  a hard crash drops whatever is buffered.
- `Shutdown` closes the channel and waits for in-flight jobs up to the deadline.

## Invariants
- **Wallet billing never goes through the queue** — the debit stays synchronous
  in the chat pipeline (`billing.go`). Only non-critical work (usage logs,
  analytics rollups) is queued.
- The usage log has a **sync fallback**: `chat.logUsage` publishes to the queue,
  but if `Publish` returns false (or `Queue` is nil) it inserts inline so no
  record is lost. See [[logging]].
- The `core.JobQueue` port (`Publish(core.Job) bool`) keeps `core` free of the
  `queue` package; `nil` Queue = run work inline.

## Related
[[logging]] [[billing]] [[architecture]] [[database]]
