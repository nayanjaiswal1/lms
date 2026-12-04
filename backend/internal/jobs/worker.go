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

const (
	unknownHandlerDelay = time.Minute
	unknownHandlerRuns  = 60
)

type WorkerPool struct {
	pool       *pgxpool.Pool
	rdb        *redis.Client
	registry   *Registry
	cfg        *config.Config
	instanceID string
	busy       atomic.Int64
}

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

func (p *WorkerPool) Start(ctx context.Context) {
	slog.Info("worker pool starting", "workers", p.cfg.WorkerPoolSize, "instance", p.instanceID)

	go p.runRegistration(ctx)

	go p.runHealthLog(ctx)

	var wg sync.WaitGroup
	wg.Add(p.cfg.WorkerPoolSize)
	for i := range p.cfg.WorkerPoolSize {
		go func(id int) {
			defer wg.Done()
			p.runWorker(ctx, id+1)
		}(i)
	}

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

func (p *WorkerPool) runWorker(ctx context.Context, workerID int) {
	slog.Info("worker started", "worker", workerID, "instance", p.instanceID)
	for {
		if ctx.Err() != nil {
			slog.Info("worker stopping", "worker", workerID, "instance", p.instanceID)
			return
		}

		claimed, err := ClaimOneCapped(ctx, p.pool, p.instanceID, p.registry)
		if err != nil {
			if ctx.Err() != nil {
				slog.Info("worker stopping", "worker", workerID, "instance", p.instanceID)
				return
			}
			slog.Error("worker: claim failed", "worker", workerID, "error", err, "instance", p.instanceID)

			select {
			case <-time.After(500 * time.Millisecond):
			case <-ctx.Done():
				return
			}
			continue
		}

		if claimed == nil {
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

func (p *WorkerPool) executeJob(ctx context.Context, workerID int, claimed *ClaimedJob) {
	job := claimed.Job
	runID := claimed.RunID
	start := time.Now()

	handler, ok := p.registry.Get(job.Handler)
	if !ok {
		slog.Error("worker: unknown handler",
			"job_id", job.ID, "handler", job.Handler, "worker", workerID)
		p.failUnknownHandler(ctx, job, runID)
		return
	}

	jobCtx, cancelJob := context.WithTimeout(ctx, time.Duration(job.TimeoutMS)*time.Millisecond)
	defer cancelJob()

	done := make(chan struct{})
	go p.runHeartbeat(jobCtx, done, runID, workerID)

	handlerErr := runHandler(jobCtx, handler, job)

	close(done)
	cancelJob()

	durationMS := int(time.Since(start).Milliseconds())

	writeCtx, cancelWrite := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelWrite()

	switch {
	case handlerErr == nil:
		if err := Complete(writeCtx, p.pool, job.ID, runID, durationMS); err != nil {
			slog.Error("worker: complete failed", "job_id", job.ID, "error", err, "worker", workerID)
		}
		p.logJobDone(job, StatusSuccess, durationMS)

	case ctx.Err() == context.Canceled && p.registry.isResumable(job.Handler):

		if err := Requeue(writeCtx, p.pool, job.ID, runID, "interrupted by worker shutdown"); err != nil {
			slog.Error("worker: requeue interrupted job failed; orphan reaper will reclaim",
				"job_id", job.ID, "handler", job.Handler, "error", err, "worker", workerID)
		} else {
			slog.Info("worker: job interrupted by shutdown, requeued without consuming a retry",
				"job_id", job.ID, "handler", job.Handler, "worker", workerID)
		}

	case ctx.Err() == context.Canceled:

		slog.Info("worker: job interrupted by shutdown, orphan reaper will reclaim",
			"job_id", job.ID, "handler", job.Handler, "worker", workerID)

	default:

		if err := Fail(writeCtx, p.pool, p.registry, job.ID, runID, handlerErr, durationMS); err != nil {
			slog.Error("worker: fail update failed", "job_id", job.ID, "error", err, "worker", workerID)
		}
		p.logJobDone(job, StatusFailed, durationMS)
	}
}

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
				slog.Warn("worker: heartbeat failed", "run_id", runID, "worker", workerID, "error", err)
			}
		}
	}
}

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

func (p *WorkerPool) failUnknownHandler(ctx context.Context, job Job, runID int64) {
	err := RetryAfterLimited(fmt.Errorf("unknown handler: %s", job.Handler), unknownHandlerDelay, unknownHandlerRuns)
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if dbErr := Fail(writeCtx, p.pool, p.registry, job.ID, runID, err, 0); dbErr != nil {
		slog.Error("worker: unknown handler — update failed",
			"job_id", job.ID, "handler", job.Handler, "error", dbErr)
	}
}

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

func runHandler(ctx context.Context, handler Handler, job Job) (err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("jobs: handler panic", "handler", job.Handler, "job_id", job.ID, "panic", r, "stack", string(debug.Stack()))
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	if job.OrgID != nil {
		ctx = ai.WithOrg(ctx, *job.OrgID)
	}
	return handler.Handle(ctx, job)
}
