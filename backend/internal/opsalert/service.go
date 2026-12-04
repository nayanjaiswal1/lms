package opsalert

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
)

const (
	DefaultRuleHandler = "*"

	AdminJobsLink = "/platform/jobs"

	TypeJobDead  = "ops.job_dead"
	TypeJobStorm = "ops.job_storm"
	TypeHealth   = "ops.health"
	TypeDigest   = "ops.digest"

	emailSendHandler = "email.send"
)

const (
	SeverityLow    = "low"
	SeverityNormal = "normal"
	SeverityHigh   = "high"
)

type Alert struct {
	Type      string
	Title     string
	Body      string
	LinkURL   string
	DedupeKey string
	Priority  string
	AlsoEmail bool
}

type recipient struct{ UserID, OrgID string }

type Service struct {
	pool  *pgxpool.Pool
	notif *notifications.Service
}

func NewService(pool *pgxpool.Pool, notif *notifications.Service) *Service {
	return &Service{pool: pool, notif: notif}
}

func (s *Service) OnJobDead(ctx context.Context, job jobs.Job) {
	if err := s.onJobDead(ctx, job); err != nil {
		slog.ErrorContext(ctx, "opsalert: dead job alert failed", "handler", job.Handler, "job_id", job.ID, "error", err)
	}
}

func (s *Service) onJobDead(ctx context.Context, job jobs.Job) error {
	rule, err := s.Rule(ctx, job.Handler)
	if err != nil {
		return err
	}
	if !rule.Enabled {
		return nil
	}

	scope := "platform"
	if job.OrgID != nil {
		scope = *job.OrgID
	}

	alsoEmail := rule.Severity == SeverityHigh && job.Handler != emailSendHandler
	priority := notifications.PriorityNormal
	switch rule.Severity {
	case SeverityHigh:
		priority = notifications.PriorityHigh
	case SeverityLow:
		priority = notifications.PriorityLow
	}

	var dead int
	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM jobs
		 WHERE handler = $1 AND status = 'dead' AND updated_at > NOW() - make_interval(mins => $2)`,
		job.Handler, rule.StormWindowMinutes,
	).Scan(&dead); err != nil {
		return fmt.Errorf("count dead jobs: %w", err)
	}

	alert := Alert{LinkURL: AdminJobsLink, Priority: priority, AlsoEmail: alsoEmail, Body: lastErrorBody(job)}
	now := time.Now().Unix()
	if dead > rule.StormThreshold {
		alert.Type = TypeJobStorm
		alert.Title = fmt.Sprintf("%d dead %s jobs in %d min — likely systemic outage", dead, job.Handler, rule.StormWindowMinutes)
		alert.DedupeKey = fmt.Sprintf("deadstorm:%s:%s:%d", job.Handler, scope, now/int64(rule.StormWindowMinutes*60))
		alert.Priority = notifications.PriorityHigh
	} else {
		alert.Type = TypeJobDead
		alert.Title = fmt.Sprintf("Job %s died after %d/%d attempts", job.Handler, job.RetryCount, job.MaxRetries)
		alert.DedupeKey = fmt.Sprintf("deadjob:%s:%s:%d", job.Handler, scope, now/int64(rule.DedupeWindowMinutes*60))
	}

	recips, err := s.recipients(ctx, job.OrgID)
	if err != nil {
		return err
	}
	return s.send(ctx, recips, alert)
}

func lastErrorBody(job jobs.Job) string {
	if job.LastError == nil {
		return "No error recorded."
	}
	return *job.LastError
}

func (s *Service) NotifyPlatformAdmins(ctx context.Context, alert Alert) error {
	recips, err := s.recipients(ctx, nil)
	if err != nil {
		return err
	}
	return s.send(ctx, recips, alert)
}

func (s *Service) NotifyOrgAdmins(ctx context.Context, orgID string, alert Alert) error {
	recips, err := s.recipients(ctx, &orgID)
	if err != nil {
		return err
	}
	return s.send(ctx, recips, alert)
}

func (s *Service) recipients(ctx context.Context, orgID *string) ([]recipient, error) {
	if orgID != nil {
		ids, err := authz.NewRepo(s.pool).OrgPermissionHolders(ctx, *orgID, "admin.manage_org")
		if err != nil {
			return nil, fmt.Errorf("query recipients: %w", err)
		}
		out := make([]recipient, 0, len(ids))
		for _, id := range ids {
			out = append(out, recipient{UserID: id, OrgID: *orgID})
		}
		return out, nil
	}
	rows, err := s.pool.Query(ctx,
		`SELECT u.id, (SELECT m.org_id FROM org_members m
		               WHERE m.user_id = u.id AND m.status = 'active'
		               ORDER BY m.joined_at LIMIT 1)
		 FROM users u WHERE u.platform_role = 'super_admin'`)
	if err != nil {
		return nil, fmt.Errorf("query recipients: %w", err)
	}
	defer rows.Close()

	var out []recipient
	for rows.Next() {
		var userID string
		var org *string
		if err := rows.Scan(&userID, &org); err != nil {
			return nil, fmt.Errorf("scan recipient: %w", err)
		}
		if org == nil {
			slog.WarnContext(ctx, "opsalert: super admin has no active org membership; skipping", "user_id", userID)
			continue
		}
		out = append(out, recipient{UserID: userID, OrgID: *org})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recipients: %w", err)
	}
	return out, nil
}

func (s *Service) send(ctx context.Context, recips []recipient, a Alert) error {
	if len(recips) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	body, link := a.Body, a.LinkURL
	for _, r := range recips {
		n := notifications.New{
			OrgID: r.OrgID, UserID: r.UserID, Type: a.Type, Title: a.Title,
			Body: &body, LinkURL: &link, Priority: a.Priority,
			DedupeKey: a.DedupeKey, AlsoEmail: a.AlsoEmail,
		}
		if err := s.notif.Notify(ctx, tx, n); err != nil {
			return fmt.Errorf("notify %s: %w", r.UserID, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
