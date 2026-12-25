package cohort

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/notifications"
)

var (
	ErrNotFound       = errors.New("cohort: not found")
	ErrClosed         = errors.New("cohort: past the due date")
	ErrGraded         = errors.New("cohort: already graded")
	ErrHasSubmissions = errors.New("cohort: homework has submissions")
	ErrTooManyPoints  = errors.New("cohort: score above the maximum")
	ErrNoPeerReview   = errors.New("cohort: peer review is off")
	ErrStillOpen      = errors.New("cohort: submissions are still open")
	ErrNotRequested   = errors.New("cohort: showcase not requested")
	ErrAlreadyApplied = errors.New("cohort: already applied")
	ErrAdmissionsShut = errors.New("cohort: admissions are closed")
	ErrBadTransition  = errors.New("cohort: decision not allowed from this status")
	ErrAlreadyMember  = errors.New("cohort: already a member")
	ErrSessionClosed  = errors.New("cohort: session is not running")
	ErrNotStudent     = errors.New("cohort: not a student of this group")
	ErrForbidden      = errors.New("cohort: forbidden")
)

type FieldError map[string]string

func (FieldError) Error() string { return "cohort: invalid input" }

type Service struct {
	pool  *pgxpool.Pool
	notif *notifications.Service
	now   func() time.Time
}

func NewService(pool *pgxpool.Pool, notif *notifications.Service) *Service {
	return &Service{pool: pool, notif: notif, now: time.Now}
}

func one[T any](ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, what, sql string, args ...any) (T, error) {
	var v T
	err := q.QueryRow(ctx, sql, args...).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, ErrNotFound
	}
	if err != nil {
		return v, fmt.Errorf("cohort: %s: %w", what, err)
	}
	return v, nil
}

func list[T any](ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, what, sql string, args ...any) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("cohort: %s: %w", what, err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[T])
	if err != nil {
		return nil, fmt.Errorf("cohort: %s rows: %w", what, err)
	}
	if out == nil {
		out = []T{}
	}
	return out, nil
}

func (s *Service) notify(ctx context.Context, tx pgx.Tx, orgID, kind, title, body, link, dedupe string, email bool, users ...string) error {
	if len(users) == 0 {
		return nil
	}
	if err := s.notif.NotifyMany(ctx, tx, notifications.New{
		OrgID: orgID, Type: kind, Title: title, Body: &body, LinkURL: &link, DedupeKey: dedupe, AlsoEmail: email,
	}, users); err != nil {
		return fmt.Errorf("cohort: notify: %w", err)
	}
	return nil
}

func audit(ctx context.Context, tx pgx.Tx, orgID, actorID, action, targetType, targetID string, before, after any) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		orgID, actorID, action, targetType, targetID, before, after); err != nil {
		return fmt.Errorf("cohort: audit: %w", err)
	}
	return nil
}
