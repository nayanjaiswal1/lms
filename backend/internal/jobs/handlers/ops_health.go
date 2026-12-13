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
	"github.com/mindforge/backend/internal/backuprun"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/opsalert"
)

const (
	emailDeadRateWindow = 15 * time.Minute

	aiErrorRateWindow  = 24 * time.Hour
	aiErrorMinSample   = 5
	aiErrorRatePercent = 80

	healthAlertBucket = time.Hour

	stuckRunningTimeoutFactor = 2
)

type OpsHealthHandler struct {
	pool  *pgxpool.Pool
	cfg   *config.Config
	alert *opsalert.Service
}

func NewOpsHealthHandler(pool *pgxpool.Pool, cfg *config.Config, alert *opsalert.Service) *OpsHealthHandler {
	return &OpsHealthHandler{pool: pool, cfg: cfg, alert: alert}
}

func (h *OpsHealthHandler) Handle(ctx context.Context, _ jobs.Job) error {
	var firstErr error
	for _, check := range []func(context.Context) error{h.checkQueueAge, h.checkEmailDeadRate, h.checkStuckRunning, h.checkBackupAge, h.checkAIErrorRate} {
		if err := check(ctx); err != nil {
			slog.ErrorContext(ctx, "handlers.ops_health: check failed", "error", err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (h *OpsHealthHandler) raise(ctx context.Context, condition, title, body string) error {
	bucket := time.Now().Unix() / int64(healthAlertBucket.Seconds())
	return h.alert.NotifyPlatformAdmins(ctx, opsalert.Alert{
		Type: opsalert.TypeHealth, Title: title, Body: body, LinkURL: opsalert.AdminJobsLink,
		DedupeKey: fmt.Sprintf("opshealth:%s:%d", condition, bucket),
		Priority:  notifications.PriorityHigh,
	})
}

func (h *OpsHealthHandler) checkQueueAge(ctx context.Context) error {
	var queued int
	var oldest *time.Time
	if err := h.pool.QueryRow(ctx,
		`SELECT COUNT(*), MIN(run_at) FROM jobs
		 WHERE status = 'queued' AND job_type = 'one_time' AND deleted_at IS NULL
		   AND run_at < NOW() - make_interval(mins => $1)`,
		h.cfg.OpsQueueStaleMinutes,
	).Scan(&queued, &oldest); err != nil {
		return fmt.Errorf("handlers.ops_health: queue age: %w", err)
	}
	if queued == 0 || oldest == nil {
		return nil
	}
	return h.raise(ctx, "queue_stale",
		fmt.Sprintf("Job queue backed up: %d jobs waiting over %d min", queued, h.cfg.OpsQueueStaleMinutes),
		fmt.Sprintf("Oldest queued job has been waiting since %s. Workers may be down or saturated.", oldest.UTC().Format(time.RFC3339)))
}

func (h *OpsHealthHandler) checkEmailDeadRate(ctx context.Context) error {
	var dead, total int
	if err := h.pool.QueryRow(ctx,
		`SELECT COUNT(*) FILTER (WHERE status = 'dead'), COUNT(*) FROM jobs
		 WHERE handler = $1 AND status IN ('dead', 'success')
		   AND updated_at > NOW() - make_interval(secs => $2)`,
		HandlerEmailSend, emailDeadRateWindow.Seconds(),
	).Scan(&dead, &total); err != nil {
		return fmt.Errorf("handlers.ops_health: email dead rate: %w", err)
	}
	if total < h.cfg.OpsEmailDeadMinSample || dead*100 < h.cfg.OpsEmailDeadRatePercent*total {
		return nil
	}
	return h.raise(ctx, "email_dead_rate",
		fmt.Sprintf("Email delivery failing: %d of %d email jobs dead in %d min", dead, total, int(emailDeadRateWindow.Minutes())),
		"Likely SMTP outage or credential problem. Check the mail provider and SMTP settings.")
}

func (h *OpsHealthHandler) checkAIErrorRate(ctx context.Context) error {
	failing, err := aiFailingFeatures(ctx, h.pool)
	if err != nil || len(failing) == 0 {
		return err
	}
	noun := "features"
	if len(failing) == 1 {
		noun = "feature"
	}
	return h.raise(ctx, "ai_error_rate",
		fmt.Sprintf("AI calls failing in %d %s over the last 24 h", len(failing), noun),
		strings.Join(failing, "; ")+". Check the model name and the provider API key.")
}

func aiFailingFeatures(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	rows, err := pool.Query(ctx,
		`SELECT feature, model, COUNT(*) FILTER (WHERE outcome = 'error'), COUNT(*) FROM ai_usage_events
		 WHERE created_at > NOW() - make_interval(secs => $1)
		 GROUP BY feature, model
		 HAVING COUNT(*) >= $2 AND COUNT(*) FILTER (WHERE outcome = 'error') * 100 >= $3 * COUNT(*)
		 ORDER BY COUNT(*) DESC`,
		aiErrorRateWindow.Seconds(), aiErrorMinSample, aiErrorRatePercent)
	if err != nil {
		return nil, fmt.Errorf("handlers.ops_health: ai error rate: %w", err)
	}
	defer rows.Close()
	var failing []string
	for rows.Next() {
		var feature, model string
		var failed, total int
		if err := rows.Scan(&feature, &model, &failed, &total); err != nil {
			return nil, fmt.Errorf("handlers.ops_health: ai error rate scan: %w", err)
		}
		failing = append(failing, fmt.Sprintf("%s on %s: %d of %d failed", feature, model, failed, total))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("handlers.ops_health: ai error rate rows: %w", err)
	}
	return failing, nil
}

func (h *OpsHealthHandler) checkBackupAge(ctx context.Context) error {
	if h.cfg.OpsBackupStaleHours <= 0 {
		return nil
	}
	last, err := backuprun.LastSuccess(ctx, h.pool, backuprun.KindBackup)
	if err != nil {
		return fmt.Errorf("handlers.ops_health: %w", err)
	}
	if last == nil || time.Since(*last) > time.Duration(h.cfg.OpsBackupStaleHours)*time.Hour {
		since := "never"
		if last != nil {
			since = last.UTC().Format(time.RFC3339)
		}
		if err := h.raise(ctx, "backup_stale",
			fmt.Sprintf("No successful backup in %d h", h.cfg.OpsBackupStaleHours),
			fmt.Sprintf("Last good backup: %s. See docs/backup-dr.md.", since)); err != nil {
			return err
		}
	}
	var drillStatus string
	if err := h.pool.QueryRow(ctx,
		`SELECT status FROM backup_runs WHERE kind = $1 ORDER BY finished_at DESC LIMIT 1`,
		backuprun.KindDrill).Scan(&drillStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("handlers.ops_health: latest drill: %w", err)
	}
	if drillStatus != "failed" {
		return nil
	}
	return h.raise(ctx, "drill_failed", "Backup restore drill failed",
		"The latest restore-to-scratch drill failed, so the backups may not be restorable. See docs/backup-dr.md.")
}

func (h *OpsHealthHandler) checkStuckRunning(ctx context.Context) error {
	var stuck int
	if err := h.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM jobs
		 WHERE status = 'running' AND deleted_at IS NULL AND claimed_at IS NOT NULL
		   AND claimed_at < NOW() - make_interval(secs => timeout_ms * $1 / 1000.0)`,
		stuckRunningTimeoutFactor,
	).Scan(&stuck); err != nil {
		return fmt.Errorf("handlers.ops_health: stuck running: %w", err)
	}
	if stuck == 0 {
		return nil
	}
	return h.raise(ctx, "stuck_running",
		fmt.Sprintf("%d jobs stuck running beyond %dx their timeout", stuck, stuckRunningTimeoutFactor),
		"A worker may have hung or crashed without releasing the job.")
}
