package emaillog

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit"
)

var (
	ErrNotFound       = errors.New("emaillog: not found")
	ErrNotResendable  = errors.New("emaillog: email cannot be resent")
	ErrAlreadyBlocked = errors.New("emaillog: address is already suppressed")
	ErrInvalidAddress = errors.New("emaillog: invalid email address")
)

// Platform audit actions.
const (
	actionResent            = "email.resent"
	actionSuppressionAdded  = "email.suppression_added"
	actionSuppressionLifted = "email.suppression_removed"
)

// Item is one row of the delivery log.
type Item struct {
	ID                string     `json:"id"`
	OrgID             *string    `json:"org_id"`
	OrgName           *string    `json:"org_name"`
	ToEmail           string     `json:"to_email"`
	Category          string     `json:"category"`
	TemplateKey       string     `json:"template_key"`
	Subject           string     `json:"subject"`
	Provider          *string    `json:"provider"`
	ProviderMessageID *string    `json:"provider_message_id"`
	Status            string     `json:"status"`
	Error             *string    `json:"error"`
	CreatedAt         time.Time  `json:"created_at"`
	SentAt            *time.Time `json:"sent_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	// Resendable is true for a failed email whose job can be re-queued.
	Resendable bool `json:"resendable"`
}

// Filter narrows the log. Zero values mean "any".
type Filter struct {
	Search   string // recipient address (exact) or log id
	Status   string
	Category string
}

// ValidStatus / ValidCategory back the handler's input checks.
var (
	ValidStatus = map[string]bool{StatusQueued: true, StatusSent: true, StatusDelivered: true, StatusBounced: true,
		StatusComplained: true, StatusFailed: true, StatusSuppressed: true}
	ValidCategory = map[string]bool{CategoryTransactional: true, CategoryMarketing: true, CategoryBroadcast: true}
)

// List pages the delivery log newest first across every tenant.
func (l *Log) List(ctx context.Context, p pagination.Params, f Filter) (pagination.Page[Item], error) {
	search := strings.TrimSpace(f.Search)
	var asUUID *string
	if isUUID(search) {
		asUUID = &search
	}
	page, err := pagination.Query(ctx, l.pool, p, pagination.Keyset[Item]{
		Select: `SELECT e.id::text, e.org_id::text, o.name, e.to_email::text, e.category, e.template_key, e.subject,
		                e.provider, e.provider_message_id, e.status, e.error, e.created_at, e.sent_at, e.updated_at,
		                (e.status = 'failed' AND e.job_id IS NOT NULL)
		           FROM email_log e LEFT JOIN organizations o ON o.id = e.org_id
		          WHERE ($1 = '' OR e.to_email = $1::citext OR ($2::uuid IS NOT NULL AND e.id = $2::uuid))
		            AND ($3 = '' OR e.status = $3)
		            AND ($4 = '' OR e.category = $4)`,
		Args:    []any{search, asUUID, f.Status, f.Category},
		TimeCol: "e.created_at",
		IDCol:   "e.id",
		Scan: func(rows pgx.Rows) (Item, error) {
			var i Item
			err := rows.Scan(&i.ID, &i.OrgID, &i.OrgName, &i.ToEmail, &i.Category, &i.TemplateKey, &i.Subject,
				&i.Provider, &i.ProviderMessageID, &i.Status, &i.Error, &i.CreatedAt, &i.SentAt, &i.UpdatedAt, &i.Resendable)
			return i, err
		},
		Key: func(i Item) (time.Time, string) { return i.CreatedAt, i.ID },
	})
	if err != nil {
		return page, fmt.Errorf("emaillog: list: %w", err)
	}
	return page, nil
}

// Resend re-queues the email.send job behind a failed email, so it goes out
// again through the same guards (suppression, breaker, quota). Only a failed
// email can be resent: a delivered one already arrived, and a suppressed one
// must have its suppression lifted first.
func (l *Log) Resend(ctx context.Context, actorID, id string) error {
	if !isUUID(id) {
		return ErrNotFound
	}
	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		var jobID *string
		var status string
		err := tx.QueryRow(ctx, `SELECT job_id, status FROM email_log WHERE id = $1 FOR UPDATE`, id).Scan(&jobID, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("load email: %w", err)
		}
		if status != StatusFailed || jobID == nil {
			return fmt.Errorf("%w: only a failed email can be resent", ErrNotResendable)
		}
		if err := jobs.ForceRetry(ctx, tx, *jobID); err != nil {
			return fmt.Errorf("%w: %v", ErrNotResendable, err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionResent, TargetType: platformaudit.TargetEmailLog, TargetID: id,
			Before: map[string]string{"status": status}, After: map[string]string{"status": StatusQueued},
		})
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrNotResendable) {
			return err
		}
		return fmt.Errorf("emaillog: resend: %w", err)
	}
	return nil
}

// Suppression is one blocked address.
type Suppression struct {
	ID        string    `json:"id"`
	OrgID     *string   `json:"org_id"`
	OrgName   *string   `json:"org_name"`
	Email     string    `json:"email"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// ListSuppressions pages the suppression list newest first. search is an exact address.
func (l *Log) ListSuppressions(ctx context.Context, p pagination.Params, search string) (pagination.Page[Suppression], error) {
	search = Normalize(search)
	page, err := pagination.Query(ctx, l.pool, p, pagination.Keyset[Suppression]{
		Select: `SELECT s.id::text, s.org_id::text, o.name, s.email::text, s.reason, s.created_at
		           FROM email_suppressions s LEFT JOIN organizations o ON o.id = s.org_id
		          WHERE ($1 = '' OR s.email = $1::citext)`,
		Args:    []any{search},
		TimeCol: "s.created_at",
		IDCol:   "s.id",
		Scan: func(rows pgx.Rows) (Suppression, error) {
			var s Suppression
			err := rows.Scan(&s.ID, &s.OrgID, &s.OrgName, &s.Email, &s.Reason, &s.CreatedAt)
			return s, err
		},
		Key: func(s Suppression) (time.Time, string) { return s.CreatedAt, s.ID },
	})
	if err != nil {
		return page, fmt.Errorf("emaillog: list suppressions: %w", err)
	}
	return page, nil
}

// AddSuppression blocks an address for every tenant (reason manual).
func (l *Log) AddSuppression(ctx context.Context, actorID, email string) (Suppression, error) {
	email = Normalize(email)
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return Suppression{}, ErrInvalidAddress
	}
	var s Suppression
	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO email_suppressions (org_id, email, reason, created_by) VALUES (NULL, $1, 'manual', $2)
			 ON CONFLICT (COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), email) DO NOTHING
			 RETURNING id::text, org_id::text, email::text, reason, created_at`, email, actorID).
			Scan(&s.ID, &s.OrgID, &s.Email, &s.Reason, &s.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAlreadyBlocked
		}
		if err != nil {
			return fmt.Errorf("insert: %w", err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionSuppressionAdded, TargetType: platformaudit.TargetEmailSuppression,
			TargetID: s.ID, After: map[string]string{"email": email, "reason": ReasonManual},
		})
	})
	if err != nil {
		if errors.Is(err, ErrAlreadyBlocked) {
			return Suppression{}, err
		}
		return Suppression{}, fmt.Errorf("emaillog: add suppression: %w", err)
	}
	return s, nil
}

// RemoveSuppression lifts a block, whatever its reason (a provider can flag an
// address wrongly). The removal is audited with the address and old reason.
func (l *Log) RemoveSuppression(ctx context.Context, actorID, id string) error {
	if !isUUID(id) {
		return ErrNotFound
	}
	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		var email, reason string
		err := tx.QueryRow(ctx, `DELETE FROM email_suppressions WHERE id = $1 RETURNING email::text, reason`, id).Scan(&email, &reason)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("delete: %w", err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionSuppressionLifted, TargetType: platformaudit.TargetEmailSuppression,
			TargetID: id, Before: map[string]string{"email": email, "reason": reason},
		})
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return err
		}
		return fmt.Errorf("emaillog: remove suppression: %w", err)
	}
	return nil
}
