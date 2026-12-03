// Package orgdata lets an org owner take the organisation's data with them
// (a zip of CSV/JSON built by a background job, behind an expiring download)
// and set how long activity and attempt-event history is kept. Every query is
// scoped to one org id.
package orgdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/storage"
)

const (
	// HandlerExport builds one org's export zip; HandlerHousekeeping expires old
	// exports and applies every org's retention setting.
	HandlerExport       = "org.data_export"
	HandlerHousekeeping = "org.data_housekeeping"

	// DownloadTTL is how long a finished export stays downloadable.
	DownloadTTL = 72 * time.Hour

	// MinRetentionDays and MaxRetentionDays mirror the org_retention check.
	MinRetentionDays = 30
	MaxRetentionDays = 3650

	auditExportRequested  = "org_data_export.requested"
	auditExportDownloaded = "org_data_export.downloaded"
	auditRetentionUpdated = "org_retention.updated"

	exportStatusQueued  = "queued"
	exportStatusRunning = "running"
	exportStatusReady   = "ready"
	exportStatusFailed  = "failed"
	exportStatusExpired = "expired"

	// exportJobTimeoutMS bounds one build; a big org's tables stream through a temp file.
	exportJobTimeoutMS = 30 * 60 * 1000
	listLimit          = 20
)

var (
	// ErrExportInProgress means the org already has a queued or running export.
	ErrExportInProgress = errors.New("an export is already in progress")
	// ErrExportNotFound covers a missing export, another org's export, and one that is not downloadable.
	ErrExportNotFound = errors.New("export not found")
	// ErrInvalidRetention means history_days is outside the allowed range.
	ErrInvalidRetention = fmt.Errorf("history_days must be between %d and %d", MinRetentionDays, MaxRetentionDays)
)

// Export is one export as shown to the owner.
type Export struct {
	ID          string     `json:"id"`
	Status      string     `json:"status"`
	SizeBytes   *int64     `json:"size_bytes"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	// RequestedByName is empty when the requesting account has since been deleted.
	RequestedByName string `json:"requested_by_name"`
	// Downloadable is true while the file exists and its link has not expired.
	Downloadable bool `json:"downloadable"`
}

// Retention is an org's history retention setting; a nil HistoryDays keeps everything.
type Retention struct {
	HistoryDays *int `json:"history_days"`
}

// Validate checks the days are within the allowed range.
func (r Retention) Validate() error {
	if r.HistoryDays != nil && (*r.HistoryDays < MinRetentionDays || *r.HistoryDays > MaxRetentionDays) {
		return ErrInvalidRetention
	}
	return nil
}

// Service owns export requests, downloads and the retention setting.
type Service struct {
	pool     *pgxpool.Pool
	store    storage.PrivateStore
	registry *jobs.Registry
	audit    *authz.AuditRepo
	now      func() time.Time
}

// NewService builds the service.
func NewService(pool *pgxpool.Pool, store storage.PrivateStore, registry *jobs.Registry) *Service {
	return &Service{pool: pool, store: store, registry: registry, audit: authz.NewAuditRepo(pool), now: time.Now}
}

type exportPayload struct {
	ExportID string `json:"export_id"`
	OrgID    string `json:"org_id"`
}

// Request records an export for orgID and queues the job that builds it. It
// returns ErrExportInProgress while another is queued or running.
func (s *Service) Request(ctx context.Context, orgID, userID string) (Export, error) {
	var e Export
	err := s.pool.QueryRow(ctx,
		`INSERT INTO org_data_exports (org_id, requested_by) VALUES ($1, $2)
		 RETURNING id, status, created_at`, orgID, userID,
	).Scan(&e.ID, &e.Status, &e.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Export{}, ErrExportInProgress
	}
	if err != nil {
		return Export{}, fmt.Errorf("orgdata: record export: %w", err)
	}

	// The request is part of the audit trail: if it cannot be recorded, withdraw it.
	if err := s.audit.Write(ctx, orgID, userID, auditExportRequested, "org_data_export", e.ID, nil); err != nil {
		s.discard(ctx, e.ID)
		return Export{}, fmt.Errorf("orgdata: audit export request: %w", err)
	}
	key := "org-data-export:" + e.ID
	if _, err := jobs.Enqueue(ctx, s.pool, s.registry, jobs.EnqueueParams{
		Handler:        HandlerExport,
		Priority:       jobs.PriorityBackground,
		Payload:        exportPayload{ExportID: e.ID, OrgID: orgID},
		TimeoutMS:      intPtr(exportJobTimeoutMS),
		MaxRetries:     intPtr(2),
		IdempotencyKey: &key,
		OrgID:          &orgID,
		CreatedBy:      &userID,
	}); err != nil {
		s.discard(ctx, e.ID)
		return Export{}, fmt.Errorf("orgdata: enqueue export: %w", err)
	}
	return e, nil
}

// discard marks a request that could not be queued as failed so it stops blocking the org.
func (s *Service) discard(ctx context.Context, id string) {
	_, _ = s.pool.Exec(context.WithoutCancel(ctx),
		`UPDATE org_data_exports SET status = 'failed', error = 'could not be queued', completed_at = now()
		 WHERE id = $1 AND status = 'queued'`, id)
}

// List returns the org's most recent exports, newest first.
func (s *Service) List(ctx context.Context, orgID string) ([]Export, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT e.id, e.status, e.size_bytes, e.created_at, e.completed_at, e.expires_at, COALESCE(u.name, ''),
		        e.status = 'ready' AND e.expires_at > now()
		 FROM org_data_exports e LEFT JOIN users u ON u.id = e.requested_by
		 WHERE e.org_id = $1 ORDER BY e.created_at DESC LIMIT $2`, orgID, listLimit)
	if err != nil {
		return nil, fmt.Errorf("orgdata: list exports: %w", err)
	}
	defer rows.Close()
	out := []Export{}
	for rows.Next() {
		var e Export
		if err := rows.Scan(&e.ID, &e.Status, &e.SizeBytes, &e.CreatedAt, &e.CompletedAt, &e.ExpiresAt, &e.RequestedByName, &e.Downloadable); err != nil {
			return nil, fmt.Errorf("orgdata: scan export: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Download returns the zip of a ready, unexpired export of orgID and records
// the download in the audit log.
func (s *Service) Download(ctx context.Context, orgID, userID, exportID string) ([]byte, error) {
	var key string
	err := s.pool.QueryRow(ctx,
		`SELECT storage_key FROM org_data_exports
		 WHERE id = $1 AND org_id = $2 AND status = 'ready' AND expires_at > now()`, exportID, orgID,
	).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrExportNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("orgdata: find export: %w", err)
	}
	// The download is audited before any bytes leave.
	if err := s.audit.Write(ctx, orgID, userID, auditExportDownloaded, "org_data_export", exportID, nil); err != nil {
		return nil, fmt.Errorf("orgdata: audit export download: %w", err)
	}
	data, err := s.store.Download(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("orgdata: read export: %w", err)
	}
	return data, nil
}

// Retention returns the org's retention setting.
func (s *Service) Retention(ctx context.Context, orgID string) (Retention, error) {
	var r Retention
	err := s.pool.QueryRow(ctx, `SELECT history_days FROM org_retention WHERE org_id = $1`, orgID).Scan(&r.HistoryDays)
	if errors.Is(err, pgx.ErrNoRows) {
		return Retention{}, nil
	}
	if err != nil {
		return Retention{}, fmt.Errorf("orgdata: load retention: %w", err)
	}
	return r, nil
}

// SetRetention saves the setting and audit-logs the change, in one transaction.
func (s *Service) SetRetention(ctx context.Context, orgID, userID string, next Retention) error {
	if err := next.Validate(); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("orgdata: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var before Retention
	err = tx.QueryRow(ctx, `SELECT history_days FROM org_retention WHERE org_id = $1 FOR UPDATE`, orgID).Scan(&before.HistoryDays)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("orgdata: load retention: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO org_retention (org_id, history_days, updated_by) VALUES ($1, $2, $3)
		 ON CONFLICT (org_id) DO UPDATE SET history_days = EXCLUDED.history_days,
		   updated_by = EXCLUDED.updated_by, updated_at = now()`, orgID, next.HistoryDays, userID); err != nil {
		return fmt.Errorf("orgdata: save retention: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state)
		 VALUES ($1, $2, $3, 'org_retention', $1, $4::jsonb, $5::jsonb)`,
		orgID, userID, auditRetentionUpdated, jsonOf(before), jsonOf(next)); err != nil {
		return fmt.Errorf("orgdata: audit retention: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("orgdata: commit: %w", err)
	}
	return nil
}

func intPtr(n int) *int { return &n }

// jsonOf renders v for a jsonb audit column; the types passed here always marshal.
func jsonOf(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}
