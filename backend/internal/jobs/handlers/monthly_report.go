package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/orgreports"
)

type MonthlyReportHandler struct {
	pool     *pgxpool.Pool
	cfg      *config.Config
	registry *jobs.Registry
	reports  *orgreports.Service
	holders  *authz.Repo
	now      func() time.Time
}

func NewMonthlyReportHandler(pool *pgxpool.Pool, cfg *config.Config, registry *jobs.Registry) *MonthlyReportHandler {
	return &MonthlyReportHandler{
		pool: pool, cfg: cfg, registry: registry,
		reports: orgreports.NewService(pool), holders: authz.NewRepo(pool), now: time.Now,
	}
}

func (h *MonthlyReportHandler) Handle(ctx context.Context, _ jobs.Job) error {
	now := h.now().UTC()
	lastDay := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	rows, err := h.pool.Query(ctx,
		`SELECT id::text, name FROM organizations o WHERE status = 'active'
		   AND EXISTS (SELECT 1 FROM user_active_days a WHERE a.org_id = o.id AND a.day > $1::date - 60) ORDER BY id`, lastDay)
	if err != nil {
		return fmt.Errorf("handlers.monthly_report: orgs: %w", err)
	}
	type org struct{ ID, Name string }
	orgs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[org])
	if err != nil {
		return fmt.Errorf("handlers.monthly_report: org rows: %w", err)
	}
	sent := 0
	var failed error
	for _, o := range orgs {
		n, err := h.sendOrg(ctx, o.ID, o.Name, lastDay)
		if err != nil {
			slog.ErrorContext(ctx, "handlers.monthly_report: org failed", "org_id", o.ID, "error", err)
			failed = errors.Join(failed, err)
		}
		sent += n
	}
	slog.InfoContext(ctx, "handlers.monthly_report: emails queued", "sent", sent, "orgs", len(orgs))
	return failed
}

func (h *MonthlyReportHandler) sendOrg(ctx context.Context, orgID, name string, lastDay time.Time) (int, error) {
	report, err := h.reports.Engagement(ctx, orgID, lastDay, lastDay.Day())
	if err != nil {
		return 0, fmt.Errorf("handlers.monthly_report: build: %w", err)
	}
	ids, err := h.holders.OrgPermissionHolders(ctx, orgID, orgreports.Permission)
	if err != nil {
		return 0, fmt.Errorf("handlers.monthly_report: recipients: %w", err)
	}
	month := lastDay.Format("2006-01")
	text := orgreports.RenderMonthly(name, lastDay, report, h.cfg.FrontendURL+"/org/reports/engagement")
	sent := 0
	for _, id := range ids {
		var email, userName string
		var raw []byte
		if err := h.pool.QueryRow(ctx,
			`SELECT u.email, u.name, up.notifications FROM users u LEFT JOIN user_profiles up ON up.user_id = u.id
			 WHERE u.id = $1 AND u.status = 'active'`, id).Scan(&email, &userName, &raw); errors.Is(err, pgx.ErrNoRows) {
			continue
		} else if err != nil {
			return sent, fmt.Errorf("handlers.monthly_report: contact: %w", err)
		}
		var prefs map[string]any
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &prefs); err != nil {
				return sent, fmt.Errorf("handlers.monthly_report: preferences: %w", err)
			}
		}
		if email == "" || optedOut(prefs, notifications.KeyMonthlyReport) {
			continue
		}
		link := notifications.UnsubscribeURLFor(h.cfg.BackendURL, h.cfg.DigestUnsubscribeSecret, notifications.KeyMonthlyReport, id)
		body, headers := notifications.WithUnsubscribe(text, link)
		key := fmt.Sprintf("monthly_report:%s:%s:%s", month, orgID, id)
		_, err := jobs.Enqueue(ctx, h.pool, h.registry, jobs.EnqueueParams{
			Handler: HandlerEmailSend, Priority: jobs.PriorityBackground, OrgID: &orgID, IdempotencyKey: &key,
			Payload: EmailPayload{Type: emailTypeNotification, To: email, ToName: userName, TemplateData: map[string]any{
				"subject": "Monthly learning report: " + name, "body": body, "headers": headers,
			}},
		})
		if errors.Is(err, jobs.ErrDuplicateKey) {
			continue
		}
		if err != nil {
			return sent, fmt.Errorf("handlers.monthly_report: enqueue: %w", err)
		}
		sent++
	}
	return sent, nil
}
