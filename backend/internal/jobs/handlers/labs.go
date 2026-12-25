package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/labheartbeat"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/redis/go-redis/v9"
)

const (
	HandlerLabExpire  = "lab.expire_sessions"
	HandlerLabCleanup = "lab.cleanup_containers"
)

type LabExpireHandler struct {
	pool          *pgxpool.Pool
	rdb           *redis.Client
	runtime       labs.ContainerRuntime
	repo          *labs.Repo
	closer        *labs.SandboxCloser
	notifications *notifications.Service
}

func NewLabExpireHandler(pool *pgxpool.Pool, rdb *redis.Client, runtime labs.ContainerRuntime, notifSvc *notifications.Service) *LabExpireHandler {
	repo := labs.NewRepo(pool)
	return &LabExpireHandler{pool: pool, rdb: rdb, runtime: runtime, repo: repo, closer: labs.NewSandboxCloser(repo, runtime), notifications: notifSvc}
}

func (h *LabExpireHandler) Handle(ctx context.Context, job jobs.Job) error {
	if _, err := labheartbeat.Flush(ctx, h.rdb, h.pool); err != nil {
		slog.Error("lab.expire_sessions: flush heartbeats failed", "error", err)
	}
	if err := h.reapStuckProvisioning(ctx); err != nil {
		slog.Error("lab.expire_sessions: reap stuck provisioning failed", "error", err)
	}
	if err := h.hardExpireOverdue(ctx); err != nil {
		slog.Error("lab.expire_sessions: hard expire failed", "error", err)
	}
	if err := h.pauseIdleRunning(ctx); err != nil {
		slog.Error("lab.expire_sessions: pause idle running failed", "error", err)
	}
	if err := h.reapLongPaused(ctx); err != nil {
		slog.Error("lab.expire_sessions: reap long-paused failed", "error", err)
	}
	return nil
}

type sessionRow struct {
	id          string
	containerID *string
}

type idleSession struct {
	sessionRow
	pastReap bool
}

func (h *LabExpireHandler) closeSessions(ctx context.Context, sessions []sessionRow, endReason string) error {
	if len(sessions) == 0 {
		return nil
	}
	ids := make([]string, len(sessions))
	loaded := make(map[string]*labs.LabSession, len(sessions))
	for i, s := range sessions {
		ids[i] = s.id
		if s.containerID == nil || *s.containerID == "" {
			continue
		}
		full, err := h.repo.GetSessionByID(ctx, s.id)
		if err != nil {
			slog.Error("lab.expire_sessions: load session for close", "session_id", s.id, "error", err)
			full = &labs.LabSession{ID: s.id, ContainerID: s.containerID}
		}
		loaded[s.id] = full
	}

	// Only rows this call really moved are killed, snapshotted and billed; rows that lost the race are skipped.
	rows, err := h.pool.Query(ctx,
		`UPDATE lab_sessions
		 SET status = CASE WHEN required_passed_at IS NOT NULL THEN $4 ELSE $2 END,
		     completed_at = CASE WHEN required_passed_at IS NOT NULL THEN now() ELSE completed_at END,
		     end_reason=$3, paused_at=NULL
		 WHERE id = ANY($1) AND `+labs.NonTerminalStatusSQL+`
		 RETURNING id`,
		ids, labs.SessionStatusExpired, endReason, labs.SessionStatusCompleted,
	)
	if err != nil {
		return fmt.Errorf("batch update status: %w", err)
	}
	moved := make([]string, 0, len(ids))
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("scan moved session: %w", err)
		}
		moved = append(moved, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("moved sessions rows: %w", err)
	}
	toClose := make([]*labs.LabSession, 0, len(moved))
	for _, id := range moved {
		if full := loaded[id]; full != nil {
			toClose = append(toClose, full)
		}
	}
	h.closer.SnapshotAndKillAll(ctx, toClose)
	if len(moved) == 0 {
		return nil
	}
	if err := labs.NewRepo(h.pool).RecordSessionContainerUsageBatch(ctx, moved); err != nil {
		slog.Error("lab.expire_sessions: record usage batch", "error", err)
	}
	slog.Info("lab.expire_sessions: closed sessions", "count", len(moved), "reason", endReason)
	return nil
}

func (h *LabExpireHandler) hardExpireOverdue(ctx context.Context) error {
	rows, err := h.pool.Query(ctx,
		`SELECT id, container_id FROM lab_sessions
		 WHERE status IN ($1, $2) AND expires_at < now()
		 LIMIT 100`,
		labs.SessionStatusRunning, labs.SessionStatusPaused,
	)
	if err != nil {
		return fmt.Errorf("query overdue sessions: %w", err)
	}
	sessions, err := scanIDContainerRows(rows)
	if err != nil {
		return err
	}
	return h.closeSessions(ctx, sessions, labs.EndReasonTimeLimit)
}

func (h *LabExpireHandler) pauseIdleRunning(ctx context.Context) error {
	rows, err := h.pool.Query(ctx,
		`SELECT id, container_id, last_active_at < now() - make_interval(mins => $3) FROM lab_sessions
		 WHERE status = $1
		   AND container_id IS NOT NULL
		   AND expires_at >= now()
		   AND last_active_at < now() - make_interval(mins => $2)
		 LIMIT 100`,
		labs.SessionStatusRunning, labs.IdleTimeoutMinutes, labs.IdleTimeoutMinutes+labs.IdleReapMinutes,
	)
	if err != nil {
		return fmt.Errorf("query idle running sessions: %w", err)
	}
	sessions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (idleSession, error) {
		var s idleSession
		err := row.Scan(&s.id, &s.containerID, &s.pastReap)
		return s, err
	})
	if err != nil {
		return fmt.Errorf("scan idle running sessions: %w", err)
	}
	if len(sessions) == 0 {
		return nil
	}

	var paused []sessionRow
	var fallbackKill []sessionRow
	for _, s := range sessions {
		pauseErr := h.runtime.Pause(ctx, *s.containerID)
		switch {
		case pauseErr == nil:
			paused = append(paused, s.sessionRow)
		case errors.Is(pauseErr, labs.ErrPauseUnsupported):
			if s.pastReap {
				fallbackKill = append(fallbackKill, s.sessionRow)
			}
		default:
			slog.Error("lab.expire_sessions: pause failed, falling back to kill",
				"session_id", s.id, "container", *s.containerID, "error", pauseErr)
			fallbackKill = append(fallbackKill, s.sessionRow)
		}
	}

	if len(paused) > 0 {
		ids := make([]string, len(paused))
		for i, s := range paused {
			ids[i] = s.id
		}
		if _, err := h.pool.Exec(ctx,
			`UPDATE lab_sessions SET status=$2, paused_at=now() WHERE id = ANY($1) AND status=$3`,
			ids, labs.SessionStatusPaused, labs.SessionStatusRunning,
		); err != nil {
			return fmt.Errorf("batch update paused: %w", err)
		}
	}
	if err := h.closeSessions(ctx, fallbackKill, labs.EndReasonIdleTimeout); err != nil {
		return fmt.Errorf("fallback kill: %w", err)
	}

	slog.Info("lab.expire_sessions: paused idle sessions", "paused", len(paused), "fallback_killed", len(fallbackKill))
	return nil
}

func (h *LabExpireHandler) reapLongPaused(ctx context.Context) error {
	rows, err := h.pool.Query(ctx,
		`SELECT id, container_id FROM lab_sessions
		 WHERE status = $1 AND paused_at < now() - make_interval(mins => $2)
		 LIMIT 100`,
		labs.SessionStatusPaused, labs.IdleReapMinutes,
	)
	if err != nil {
		return fmt.Errorf("query long-paused sessions: %w", err)
	}
	sessions, err := scanIDContainerRows(rows)
	if err != nil {
		return err
	}
	return h.closeSessions(ctx, sessions, labs.EndReasonIdleTimeout)
}

func scanIDContainerRows(rows pgx.Rows) ([]sessionRow, error) {
	defer rows.Close()
	var out []sessionRow
	for rows.Next() {
		var s sessionRow
		if err := rows.Scan(&s.id, &s.containerID); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (h *LabExpireHandler) reapStuckProvisioning(ctx context.Context) error {
	thresholdSeconds := labs.ProvisionTimeoutSeconds + labs.ProvisionReapGraceSeconds

	rows, err := h.pool.Query(ctx,
		`SELECT id, lab_id, org_id, container_id
		 FROM lab_sessions
		 WHERE status = $1
		   AND started_at < now() - make_interval(secs => $2)
		 LIMIT 100`,
		labs.SessionStatusProvisioning, thresholdSeconds,
	)
	if err != nil {
		return fmt.Errorf("query stuck provisioning sessions: %w", err)
	}

	type stuckSession struct {
		id, labID, orgID string
		containerID      *string
	}
	var stuck []stuckSession
	for rows.Next() {
		var s stuckSession
		if err := rows.Scan(&s.id, &s.labID, &s.orgID, &s.containerID); err != nil {
			rows.Close()
			return fmt.Errorf("scan stuck provisioning session: %w", err)
		}
		stuck = append(stuck, s)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("stuck provisioning rows: %w", err)
	}
	rows.Close()
	if len(stuck) == 0 {
		return nil
	}

	reason := labs.ProvisionFailedMessage
	slog.Info("lab.expire_sessions: reaping sessions stuck provisioning", "threshold_seconds", thresholdSeconds, "count", len(stuck))
	affectedLabs := map[string]string{}

	for _, s := range stuck {
		// Kill first: if it fails the row stays 'provisioning' and the next tick retries, so the pod cannot leak.
		if s.containerID != nil && *s.containerID != "" {
			if rmErr := h.runtime.Kill(ctx, *s.containerID); rmErr != nil {
				slog.Error("lab.expire_sessions: kill stuck-provisioning sandbox failed, will retry",
					"session_id", s.id, "container", *s.containerID, "error", rmErr)
				continue
			}
		}
		tag, err := h.pool.Exec(ctx,
			`UPDATE lab_sessions SET status=$2, end_reason=$3, provision_error=$4 WHERE id=$1 AND status=$5`,
			s.id, labs.SessionStatusFailed, labs.EndReasonProvisionTimeout, reason, labs.SessionStatusProvisioning,
		)
		if err != nil {
			slog.Error("lab.expire_sessions: mark stuck provisioning failed",
				"session_id", s.id, "error", err)
			continue
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		affectedLabs[s.labID] = s.orgID
	}

	slog.Info("lab.expire_sessions: reaped stuck provisioning sessions", "count", len(stuck))

	for labID, orgID := range affectedLabs {
		h.notifyRepeatedProvisionFailures(ctx, labID, orgID)
	}
	return nil
}

func (h *LabExpireHandler) notifyRepeatedProvisionFailures(ctx context.Context, labID, orgID string) {
	if h.notifications == nil {
		return
	}

	var failures int
	if err := h.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM lab_sessions
		 WHERE lab_id=$1
		   AND end_reason IN ('provision_timeout', 'provision_failed')
		   AND started_at > now() - $2::interval`,
		labID, fmt.Sprintf("%d seconds", int(labs.ProvisionFailureCircuitBreakerWindow.Seconds())),
	).Scan(&failures); err != nil {
		slog.Error("lab.expire_sessions: count recent provision failures", "lab_id", labID, "error", err)
		return
	}
	if failures < labs.ProvisionFailureCircuitBreakerThreshold {
		return
	}

	var labTitle string
	if err := h.pool.QueryRow(ctx, `SELECT title FROM lab_definitions WHERE id=$1`, labID).Scan(&labTitle); err != nil {
		slog.Error("lab.expire_sessions: get lab title", "lab_id", labID, "error", err)
		return
	}

	recipients, err := authz.NewRepo(h.pool).OrgPermissionHolders(ctx, orgID, "admin.manage_org")
	if err != nil {
		slog.Error("lab.expire_sessions: get org admins", "org_id", orgID, "error", err)
		return
	}
	if len(recipients) == 0 {
		return
	}

	windowBucket := time.Now().UTC().Truncate(labs.ProvisionFailureCircuitBreakerWindow).Unix()
	body := fmt.Sprintf(
		"\"%s\" has failed to provision %d times in the last %s and is temporarily blocked from starting new sessions until fixed. Check the lab's image and setup_script.",
		labTitle, failures, labs.ProvisionFailureCircuitBreakerWindow,
	)
	entityType := "lab_definition"

	tx, err := h.pool.Begin(ctx)
	if err != nil {
		slog.Error("lab.expire_sessions: begin notify tx", "error", err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := h.notifications.NotifyMany(ctx, tx, notifications.New{
		OrgID:      orgID,
		Type:       "lab_provisioning_unstable",
		Title:      fmt.Sprintf("Lab \"%s\" is repeatedly failing to start", labTitle),
		Body:       &body,
		EntityType: &entityType,
		EntityID:   &labID,
		Priority:   notifications.PriorityHigh,
		DedupeKey:  fmt.Sprintf("lab-provision-incident:%s:%d", labID, windowBucket),
		AlsoEmail:  true,
	}, recipients); err != nil {
		slog.Error("lab.expire_sessions: notify repeated provision failures", "lab_id", labID, "error", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		slog.Error("lab.expire_sessions: commit notify tx", "error", err)
	}
}

type LabCleanupHandler struct {
	pool    *pgxpool.Pool
	runtime labs.ContainerRuntime
}

func NewLabCleanupHandler(pool *pgxpool.Pool, runtime labs.ContainerRuntime) *LabCleanupHandler {
	return &LabCleanupHandler{pool: pool, runtime: runtime}
}

func (h *LabCleanupHandler) Handle(ctx context.Context, job jobs.Job) error {
	removed := 0

	labSandboxes, labErr := h.runtime.List(ctx, "mindforge-lab-")
	if labErr != nil {
		slog.Warn("lab.cleanup_containers: list (lab)", "error", labErr)
	} else {
		for _, sb := range labSandboxes {
			trimmed := strings.TrimPrefix(sb.Name, "mindforge-lab-")
			if len(trimmed) < 36 {
				continue
			}
			sessionID := trimmed[:36]

			if time.Since(sb.CreatedAt) < 2*time.Minute {
				continue
			}

			var activeID string
			qErr := h.pool.QueryRow(ctx,
				`SELECT id FROM lab_sessions
				 WHERE id=$1 AND status IN ('provisioning','running','paused')
				 LIMIT 1`,
				sessionID,
			).Scan(&activeID)
			if qErr == nil {
				continue
			}
			if !errors.Is(qErr, pgx.ErrNoRows) {
				slog.Warn("lab.cleanup_containers: query active session",
					"session", sessionID, "error", qErr)
				continue
			}

			if rmErr := h.runtime.Kill(ctx, sb.ID); rmErr != nil {
				slog.Error("lab.cleanup_containers: kill (lab)",
					"container", sb.ID, "error", rmErr)
				continue
			}
			removed++
		}
	}

	validateSandboxes, vErr := h.runtime.List(ctx, labs.ValidationContainerNamePrefix)
	if vErr != nil {
		slog.Warn("lab.cleanup_containers: list (validate)", "error", vErr)
	} else {
		for _, sb := range validateSandboxes {
			if validateSandboxLive(sb, time.Now()) {
				continue
			}
			if rmErr := h.runtime.Kill(ctx, sb.ID); rmErr != nil {
				slog.Error("lab.cleanup_containers: kill (validate)",
					"container", sb.ID, "error", rmErr)
				continue
			}
			removed++
		}
	}

	warmSandboxes, wErr := h.runtime.List(ctx, "mindforge-warm-")
	if wErr != nil {
		slog.Warn("lab.cleanup_containers: list (warm)", "error", wErr)
	} else {
		warmRepo := labs.NewRepo(h.pool)
		for _, sb := range warmSandboxes {
			trimmed := strings.TrimPrefix(sb.Name, "mindforge-warm-")
			if len(trimmed) < 36 {
				continue
			}
			warmID := trimmed[:36]

			if time.Since(sb.CreatedAt) < 2*time.Minute {
				continue
			}

			exists, qErr := warmRepo.WarmContainerExists(ctx, warmID)
			if qErr != nil {
				slog.Warn("lab.cleanup_containers: query warm row", "warm_id", warmID, "error", qErr)
				continue
			}
			if exists {
				continue
			}

			if rmErr := h.runtime.Kill(ctx, sb.ID); rmErr != nil {
				slog.Error("lab.cleanup_containers: kill (warm)",
					"container", sb.ID, "error", rmErr)
				continue
			}
			removed++
		}
	}

	slog.Info("lab.cleanup_containers: removed orphaned containers", "count", removed)
	return nil
}

const validateSandboxMaxAge = 15 * time.Minute

func validateSandboxLive(sb labs.ContainerInfo, now time.Time) bool {
	ref := sb.StartedAt
	if ref.IsZero() {
		ref = sb.CreatedAt
	}
	return now.Sub(ref) < validateSandboxMaxAge
}

const (
	HandlerLabWarmPool = "lab.warm_pool_reconcile"
	HandlerLabResume   = "lab.resume_provisioning"
)

type LabResumeHandler struct {
	svc *labs.Service
}

func NewLabResumeHandler(svc *labs.Service) *LabResumeHandler {
	return &LabResumeHandler{svc: svc}
}

func (h *LabResumeHandler) Handle(ctx context.Context, _ jobs.Job) error {
	n, err := h.svc.ResumeProvisioning(ctx)
	if n > 0 {
		slog.Info("lab.resume_provisioning: resumed interrupted setups", "count", n)
	}
	return err
}

type LabWarmPoolHandler struct {
	planner *labs.WarmPoolPlanner
}

func NewLabWarmPoolHandler(pool *pgxpool.Pool, runtime labs.ContainerRuntime, globalMax int, overrides map[string]labs.WarmPoolOverride) *LabWarmPoolHandler {
	return &LabWarmPoolHandler{planner: labs.NewWarmPoolPlanner(pool, runtime, globalMax, overrides)}
}

func (h *LabWarmPoolHandler) Handle(ctx context.Context, job jobs.Job) error {
	return h.planner.Tick(ctx)
}
