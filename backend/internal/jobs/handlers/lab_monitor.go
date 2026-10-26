package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/labheartbeat"
	"github.com/mindforge/backend/internal/labs"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"
)

const (
	HandlerLabMonitorResources = "lab.monitor_resources"
	monitorParallelism         = 8
)

// LabMonitorHandler kills hosted lab containers that sit at high CPU with no
// student activity — the crypto-miner / runaway-process guard that keeps a
// free tier from becoming free compute for strangers.
type LabMonitorHandler struct {
	pool    *pgxpool.Pool
	rdb     *redis.Client
	runtime labs.ContainerRuntime
	repo    *labs.Repo
}

func NewLabMonitorHandler(pool *pgxpool.Pool, rdb *redis.Client, runtime labs.ContainerRuntime) *LabMonitorHandler {
	return &LabMonitorHandler{pool: pool, rdb: rdb, runtime: runtime, repo: labs.NewRepo(pool)}
}

type monitoredSession struct {
	id, userID, orgID, containerID, image string
	strikes                               int
	idle                                  bool
}

// Handle samples every running session's CPU once per tick. A sample at or
// above the session image profile's AbuseCPUPercent on an idle session adds a strike; any other
// sample resets it. labs.AbuseStrikeLimit consecutive strikes terminate the
// session. Student activity (terminal, verify, edits bump last_active_at)
// keeps a legitimate long build or test run alive.
func (h *LabMonitorHandler) Handle(ctx context.Context, _ jobs.Job) error {
	// The idle check below reads last_active_at; flush Redis heartbeats first
	// so a student typing right now is never struck as idle.
	if _, err := labheartbeat.Flush(ctx, h.rdb, h.pool); err != nil {
		slog.Error("lab.monitor_resources: flush heartbeats failed", "error", err)
	}
	rows, err := h.pool.Query(ctx,
		`SELECT s.id, s.user_id, s.org_id, s.container_id, ld.environment, s.cpu_strikes,
		        s.last_active_at < now() - make_interval(mins => $2)
		 FROM lab_sessions s
		 JOIN lab_definitions ld ON ld.id = s.lab_id
		 WHERE s.status = $1 AND s.container_id IS NOT NULL AND s.container_id <> ''
		 LIMIT 500`,
		labs.SessionStatusRunning, labs.AbuseIdleMinutes,
	)
	if err != nil {
		return fmt.Errorf("lab.monitor_resources: query running sessions: %w", err)
	}
	var sessions []monitoredSession
	for rows.Next() {
		var s monitoredSession
		if err := rows.Scan(&s.id, &s.userID, &s.orgID, &s.containerID, &s.image, &s.strikes, &s.idle); err != nil {
			rows.Close()
			return fmt.Errorf("lab.monitor_resources: scan session: %w", err)
		}
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("lab.monitor_resources: rows: %w", err)
	}

	// docker stats --no-stream takes ~1-2s per container, so sample in parallel
	// to stay inside the job timeout.
	var g errgroup.Group
	g.SetLimit(monitorParallelism)
	for _, s := range sessions {
		g.Go(func() error {
			h.sample(ctx, s)
			return nil
		})
	}
	_ = g.Wait()
	return nil
}

// sample takes one CPU reading for s and applies the strike rules.
func (h *LabMonitorHandler) sample(ctx context.Context, s monitoredSession) {
	cpu, err := h.runtime.CPUPercent(ctx, s.containerID)
	if errors.Is(err, labs.ErrStatsUnsupported) {
		return // runtime-wide: this runtime never reports CPU
	}
	if err != nil {
		slog.Warn("lab.monitor_resources: sample failed", "session_id", s.id, "error", err)
		return
	}
	strikes := 0
	if cpu >= h.runtime.Classify(s.image).AbuseCPUPercent() && s.idle {
		strikes = s.strikes + 1
	}
	if strikes >= labs.AbuseStrikeLimit {
		if err := h.terminate(ctx, s, cpu); err != nil {
			slog.Error("lab.monitor_resources: terminate failed", "session_id", s.id, "error", err)
		}
		return
	}
	if strikes != s.strikes {
		if _, err := h.pool.Exec(ctx,
			`UPDATE lab_sessions SET cpu_strikes = $2 WHERE id = $1 AND status = $3`,
			s.id, strikes, labs.SessionStatusRunning,
		); err != nil {
			slog.Error("lab.monitor_resources: record strikes failed", "session_id", s.id, "error", err)
		}
	}
}

// terminate marks the session terminated_abuse and writes the flag row in one
// transaction, then kills the container. Kill failure is safe: with no active
// session row, lab.cleanup_containers reaps the orphan.
func (h *LabMonitorHandler) terminate(ctx context.Context, s monitoredSession, cpu float64) error {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx,
		`UPDATE lab_sessions
		 SET status = $2, end_reason = $3, completed_at = now(), paused_at = NULL
		 WHERE id = $1 AND status = $4`,
		s.id, labs.SessionStatusTerminatedAbuse, labs.EndReasonCPUAbuse, labs.SessionStatusRunning,
	)
	if err != nil {
		return fmt.Errorf("mark terminated: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil // closed by another path since the SELECT
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO lab_abuse_flags (session_id, user_id, org_id, reason, cpu_pct)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (session_id, reason) DO NOTHING`,
		s.id, s.userID, s.orgID, labs.EndReasonCPUAbuse, cpu,
	); err != nil {
		return fmt.Errorf("insert abuse flag: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	if err := h.runtime.Kill(ctx, s.containerID); err != nil {
		slog.Error("lab.monitor_resources: kill failed", "session_id", s.id, "container", s.containerID, "error", err)
	}
	if err := h.repo.RecordSessionContainerUsage(ctx, s.id); err != nil {
		slog.Error("lab.monitor_resources: record usage", "session_id", s.id, "error", err)
	}
	slog.Warn("lab.monitor_resources: terminated session for cpu abuse", "session_id", s.id, "user_id", s.userID, "cpu_pct", cpu)
	return nil
}
