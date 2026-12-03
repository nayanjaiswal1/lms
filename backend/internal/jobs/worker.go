package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/metrics"
	"github.com/redis/go-redis/v9"
)

// About an hour of patience for a job type this process does not know.
const (
	unknownHandlerDelay = time.Minute
	unknownHandlerRuns  = 60
)

// WorkerPool pulls jobs from the database and executes them concurrently.
// Start blocks until all goroutines have exited (SIGTERM + drain).
type WorkerPool struct {
	pool       *pgxpool.Pool
	rdb        *redis.Client
	registry   *Registry
	cfg        *config.Config
	instanceID string
	busy       atomic.Int64
}

// NewWorkerPool constructs a WorkerPool with all dependencies injected.
func NewWorkerPool(
	pool *pgxpool.Pool,
	rdb *redis.Client,
	registry *Registry,
	cfg *config.Config,
	instanceID string,
) *WorkerPool {
	return &WorkerPool{
		pool:       pool,
		rdb:        rdb,
		registry:   registry,
		cfg:        cfg,
		instanceID: instanceID,
	}
}

// Start launches cfg.WorkerPoolSize worker goroutines plus background maintenance
// goroutines (Redis registration, health logging). It blocks until all worker
// goroutines have exited after the context is cancelled, or until the drain
// timeout elapses.
func (p *WorkerPool) Start(ctx context.Context) {
	slog.Info("worker pool starting", "workers", p.cfg.WorkerPoolSize, "instance", p.instanceID)

	// Background: publish slot usage to Redis every 10 seconds.
	go p.runRegistration(ctx)

	// Background: log pool health every 60 seconds.
	go p.runHealthLog(ctx)

	var wg sync.WaitGroup
	wg.Add(p.cfg.WorkerPoolSize)
	for i := range p.cfg.WorkerPoolSize {
		go func(id int) {
			defer wg.Done()
			p.runWorker(ctx, id+1)
		}(i)
	}

	// Wait for all workers to acknowledge context cancellation.
	workersDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(workersDone)
	}()

	select {
	case <-workersDone:
		slog.Info("worker pool stopped cleanly", "instance", p.instanceID)
	case <-time.After(p.cfg.WorkerDrainTimeout):
		slog.Warn("worker pool drain timeout elapsed; some jobs may be reclaimed by orphan reaper",
			"drain_timeout", p.cfg.WorkerDrainTimeout, "instance", p.instanceID)
	}
}

// ─── internal goroutines ──────────────────────────────────────────────────────

// runWorker is the main loop for a single worker slot.
func (p *WorkerPool) runWorker(ctx context.Context, workerID int) {
	slog.Info("worker started", "worker", workerID, "instance", p.instanceID)
	for {
		// Stop claiming new work as soon as the context is done.
		if ctx.Err() != nil {
			slog.Info("worker stopping", "worker", workerID, "instance", p.instanceID)
			return
		}

		claimed, err := ClaimOneCapped(ctx, p.pool, p.instanceID, p.registry)
		if err != nil {
			// Context cancelled during claim — exit cleanly.
			if ctx.Err() != nil {
				slog.Info("worker stopping", "worker", workerID, "instance", p.instanceID)
				return
			}
			slog.Error("worker: claim failed", "worker", workerID, "error", err, "instance", p.instanceID)
			// Brief pause to avoid a hot error loop.
			select {
			case <-time.After(500 * time.Millisecond):
			case <-ctx.Done():
				return
			}
			continue
		}

		if claimed == nil {
			// No queued job — back off and retry.
			select {
			case <-time.After(500 * time.Millisecond):
			case <-ctx.Done():
				slog.Info("worker stopping", "worker", workerID, "instance", p.instanceID)
				return
			}
			continue
		}

		p.busy.Add(1)
		p.executeJob(ctx, workerID, claimed)
		p.busy.Add(-1)
	}
}

// executeJob runs a single claimed job end-to-end: handler lookup, heartbeat,
// handler execution with panic recovery, and final state update.
func (p *WorkerPool) executeJob(ctx context.Context, workerID int, claimed *ClaimedJob) {
	job := claimed.Job
	runID := claimed.RunID
	start := time.Now()

	// Resolve handler before doing any further work.
	handler, ok := p.registry.Get(job.Handler)
	if !ok {
		slog.Error("worker: unknown handler",
			"job_id", job.ID, "handler", job.Handler, "worker", workerID)
		p.failUnknownHandler(ctx, job, runID)
		return
	}

	// Job-scoped timeout context.
	jobCtx, cancelJob := context.WithTimeout(ctx, time.Duration(job.TimeoutMS)*time.Millisecond)
	defer cancelJob()

	// Heartbeat goroutine: keeps job_runs.heartbeat_at fresh so the orphan
	// reaper does not reclaim a running job. Stops when done is closed.
	done := make(chan struct{})
	go p.runHeartbeat(jobCtx, done, runID, workerID)

	// Execute handler with panic recovery.
	handlerErr := runHandler(jobCtx, handler, job)

	// Stop heartbeat before updating final state.
	close(done)
	cancelJob()

	durationMS := int(time.Since(start).Milliseconds())

	// Outcome writes must land even during shutdown, or a finished job runs again.
	writeCtx, cancelWrite := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelWrite()

	// Determine outcome and update DB accordingly.
	switch {
	case handlerErr == nil:
		if err := Complete(writeCtx, p.pool, job.ID, runID, durationMS); err != nil {
			slog.Error("worker: complete failed", "job_id", job.ID, "error", err, "worker", workerID)
		}
		p.logJobDone(job, StatusSuccess, durationMS)

	case ctx.Err() == context.Canceled && p.registry.isResumable(job.Handler):
		// Shutdown (SIGTERM / dev reload) interrupted an idempotent handler:
		// requeue it now without consuming a retry. ctx is already cancelled,
		// so the update uses its own short-lived context.
		if err := Requeue(writeCtx, p.pool, job.ID, runID, "interrupted by worker shutdown"); err != nil {
			slog.Error("worker: requeue interrupted job failed; orphan reaper will reclaim",
				"job_id", job.ID, "handler", job.Handler, "error", err, "worker", workerID)
		} else {
			slog.Info("worker: job interrupted by shutdown, requeued without consuming a retry",
				"job_id", job.ID, "handler", job.Handler, "worker", workerID)
		}

	case ctx.Err() == context.Canceled:
		// Parent context cancelled (SIGTERM). Do NOT call Fail — the orphan
		// reaper will reclaim the job once the heartbeat stops being refreshed
		// (consuming a retry: see Registry.SetResumable for why that is the
		// safe default for handlers not known to be idempotent).
		slog.Info("worker: job interrupted by shutdown, orphan reaper will reclaim",
			"job_id", job.ID, "handler", job.Handler, "worker", workerID)

	default:
		// Handler returned an error (including DeadlineExceeded from the job-level
		// timeout context). Call Fail to handle retry or dead transition.
		if err := Fail(writeCtx, p.pool, p.registry, job.ID, runID, handlerErr, durationMS); err != nil {
			slog.Error("worker: fail update failed", "job_id", job.ID, "error", err, "worker", workerID)
		}
		p.logJobDone(job, StatusFailed, durationMS)
	}
}

// runHeartbeat ticks every cfg.WorkerHeartbeatInterval and refreshes the
// job_run heartbeat timestamp. It exits when done is closed or jobCtx expires.
func (p *WorkerPool) runHeartbeat(jobCtx context.Context, done <-chan struct{}, runID int64, workerID int) {
	ticker := time.NewTicker(p.cfg.WorkerHeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-jobCtx.Done():
			return
		case <-ticker.C:
			if err := Heartbeat(jobCtx, p.pool, runID); err != nil {
				// Non-fatal — log and continue. A missed beat does not immediately
				// kill the job; the orphan reaper threshold provides a grace window.
				slog.Warn("worker: heartbeat failed", "run_id", runID, "worker", workerID, "error", err)
			}
		}
	}
}

// runRegistration publishes worker slot usage to Redis every 10 seconds.
func (p *WorkerPool) runRegistration(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := RegisterWorker(ctx, p.rdb, p.instanceID, int(p.busy.Load()), p.cfg.WorkerPoolSize); err != nil {
				slog.Warn("worker: register worker failed", "instance", p.instanceID, "error", err)
			}
		}
	}
}

// runHealthLog logs pool utilisation every 60 seconds.
func (p *WorkerPool) runHealthLog(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			slog.Info("worker pool", "busy", p.busy.Load(), "total", p.cfg.WorkerPoolSize, "instance", p.instanceID)
		}
	}
}

// failUnknownHandler handles a job whose handler this process has not
// registered. During a rolling deploy the old process can claim a job type only
// the new one knows, so it is put back for a while before it can go dead.
func (p *WorkerPool) failUnknownHandler(ctx context.Context, job Job, runID int64) {
	err := RetryAfterLimited(fmt.Errorf("unknown handler: %s", job.Handler), unknownHandlerDelay, unknownHandlerRuns)
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if dbErr := Fail(writeCtx, p.pool, p.registry, job.ID, runID, err, 0); dbErr != nil {
		slog.Error("worker: unknown handler — update failed",
			"job_id", job.ID, "handler", job.Handler, "error", dbErr)
	}
}

// logJobDone emits the structured completion log entry and records the
// same outcome as a Prometheus counter/histogram (see internal/metrics).
func (p *WorkerPool) logJobDone(job Job, finalStatus Status, durationMS int) {
	slog.Info("jobs",
		"event", "job_done",
		"job_id", job.ID,
		"handler", job.Handler,
		"status", finalStatus,
		"attempt", job.Attempt,
		"org_id", job.OrgID,
		"duration_ms", durationMS,
	)
	metrics.RecordJobRun(job.Handler, string(finalStatus), time.Duration(durationMS)*time.Millisecond)
}

// ─── handler execution ────────────────────────────────────────────────────────

// runHandler calls handler.Handle and converts any panic into an error so the
// worker can call Fail rather than crashing the goroutine.
func runHandler(ctx context.Context, handler Handler, job Job) (err error) {
	defer func() {
		if r := recover(); r != nil {
			// The stack goes to the log only: the job error is visible to org admins.
			slog.Error("jobs: handler panic", "handler", job.Handler, "job_id", job.ID, "panic", r, "stack", string(debug.Stack()))
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	if job.OrgID != nil {
		// LLM calls the handler makes count against the job's org (usage + budget).
		ctx = ai.WithOrg(ctx, *job.OrgID)
	}
	return handler.Handle(ctx, job)
}
