package emaillog

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	StatusQueued     = "queued"
	StatusSent       = "sent"
	StatusDelivered  = "delivered"
	StatusBounced    = "bounced"
	StatusComplained = "complained"
	StatusFailed     = "failed"
	StatusSuppressed = "suppressed"
)

const (
	CategoryTransactional = "transactional"
	CategoryMarketing     = "marketing"
	CategoryBroadcast     = "broadcast"
)

const (
	ReasonHardBounce = "hard_bounce"
	ReasonComplaint  = "complaint"
	ReasonManual     = "manual"
	ReasonUnsub      = "unsubscribe"
)

const (
	softBounceLimit      = 3
	softBounceWindowDays = 30

	uncorrelatedWindowDays = 14
)

const statusRank = `CASE status WHEN 'queued' THEN 0 WHEN 'failed' THEN 1 WHEN 'suppressed' THEN 1
	WHEN 'sent' THEN 1 WHEN 'delivered' THEN 2 WHEN 'bounced' THEN 3 WHEN 'complained' THEN 4 END`

var rankOf = map[string]int{StatusQueued: 0, StatusSent: 1, StatusDelivered: 2, StatusBounced: 3, StatusComplained: 4}

type Log struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Log { return &Log{pool: pool} }

type Entry struct {
	JobID       string
	OrgID       *string
	To          string
	Category    string
	TemplateKey string
	Subject     string
}

func Normalize(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func (l *Log) Begin(ctx context.Context, e Entry) (string, error) {
	var id string
	err := l.pool.QueryRow(ctx,
		`INSERT INTO email_log (org_id, job_id, to_email, category, template_key, subject)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (job_id) DO UPDATE
		   SET status = CASE WHEN email_log.status IN ('queued', 'failed') THEN 'queued' ELSE email_log.status END,
		       error = CASE WHEN email_log.status IN ('queued', 'failed') THEN NULL ELSE email_log.error END,
		       updated_at = now()
		 RETURNING id::text`,
		e.OrgID, e.JobID, Normalize(e.To), e.Category, e.TemplateKey, e.Subject).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("emaillog: begin: %w", err)
	}
	return id, nil
}

func (l *Log) SuppressionReason(ctx context.Context, orgID *string, to, category string) (string, error) {
	var reason string
	err := l.pool.QueryRow(ctx,
		`SELECT reason FROM email_suppressions
		  WHERE email = $1 AND (org_id IS NULL OR org_id = $2)
		    AND (reason <> 'unsubscribe' OR $3 <> 'transactional')
		  ORDER BY (org_id IS NULL) DESC LIMIT 1`,
		Normalize(to), orgID, category).Scan(&reason)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("emaillog: suppression lookup: %w", err)
	}
	return reason, nil
}

func (l *Log) MarkSent(ctx context.Context, id, provider, messageID string) error {
	_, err := l.pool.Exec(ctx,
		`UPDATE email_log SET status = 'sent', provider = $2, provider_message_id = NULLIF($3, ''),
		        sent_at = now(), error = NULL, updated_at = now()
		  WHERE id = $1 AND status IN ('queued', 'failed')`, id, provider, messageID)
	if err != nil {
		return fmt.Errorf("emaillog: mark sent: %w", err)
	}
	return nil
}

func (l *Log) MarkFailed(ctx context.Context, id, errMsg string) error {
	_, err := l.pool.Exec(ctx,
		`UPDATE email_log SET status = 'failed', error = $2, updated_at = now()
		  WHERE id = $1 AND status IN ('queued', 'failed')`, id, truncate(errMsg, 500))
	if err != nil {
		return fmt.Errorf("emaillog: mark failed: %w", err)
	}
	return nil
}

func (l *Log) MarkSuppressed(ctx context.Context, id, reason string) error {
	_, err := l.pool.Exec(ctx,
		`UPDATE email_log SET status = 'suppressed', error = $2, updated_at = now()
		  WHERE id = $1 AND status IN ('queued', 'failed')`, id, reason)
	if err != nil {
		return fmt.Errorf("emaillog: mark suppressed: %w", err)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

type Event struct {
	Provider  string
	EventID   string
	Type      string
	Email     string
	MessageID string
	Reason    string
}

const (
	EventDelivered  = "delivered"
	EventHardBounce = "hard_bounce"
	EventSoftBounce = "soft_bounce"
	EventComplaint  = "complaint"
)

type Outcome struct {
	Duplicate  bool
	Advanced   bool
	Suppressed bool
}

func (l *Log) ApplyEvent(ctx context.Context, ev Event) (Outcome, error) {
	var out Outcome
	email := Normalize(ev.Email)
	if email == "" || ev.EventID == "" {
		return out, fmt.Errorf("emaillog: event needs an email and an id")
	}
	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		logID, err := findLog(ctx, tx, ev.Provider, ev.MessageID, email)
		if err != nil {
			return err
		}
		var eventRow string
		err = tx.QueryRow(ctx,
			`INSERT INTO email_events (provider, event_id, event_type, email, message_id, email_log_id)
			 VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6)
			 ON CONFLICT (provider, event_id) DO NOTHING RETURNING id::text`,
			ev.Provider, ev.EventID, ev.Type, email, ev.MessageID, logID).Scan(&eventRow)
		if errors.Is(err, pgx.ErrNoRows) {
			out.Duplicate = true
			return nil
		}
		if err != nil {
			return fmt.Errorf("record event: %w", err)
		}

		target, suppressReason := ev.Type, ""
		switch ev.Type {
		case EventDelivered:
			target = StatusDelivered
		case EventHardBounce:
			target, suppressReason = StatusBounced, ReasonHardBounce
		case EventComplaint:
			target, suppressReason = StatusComplained, ReasonComplaint
		case EventSoftBounce:
			target = ""
			var n int
			if err := tx.QueryRow(ctx,
				`SELECT count(*) FROM email_events
				  WHERE email = $1 AND event_type = 'soft_bounce' AND received_at > now() - make_interval(days => $2)`,
				email, softBounceWindowDays).Scan(&n); err != nil {
				return fmt.Errorf("count soft bounces: %w", err)
			}
			if n >= softBounceLimit {
				suppressReason = ReasonHardBounce
			}
		default:
			return fmt.Errorf("unknown event type %q", ev.Type)
		}

		if target != "" && logID != nil {
			tag, err := tx.Exec(ctx,
				`UPDATE email_log SET status = $2, updated_at = now(),
				        error = CASE WHEN $2 IN ('bounced', 'complained') THEN NULLIF($3, '') ELSE error END
				  WHERE id = $1 AND $4 > (`+statusRank+`)`,
				*logID, target, truncate(ev.Reason, 500), rankOf[target])
			if err != nil {
				return fmt.Errorf("advance log: %w", err)
			}
			out.Advanced = tag.RowsAffected() == 1
		}
		if suppressReason != "" {
			tag, err := tx.Exec(ctx,
				`INSERT INTO email_suppressions (org_id, email, reason, source_event_id)
				 VALUES (NULL, $1, $2, $3)
				 ON CONFLICT (COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), email) DO NOTHING`,
				email, suppressReason, eventRow)
			if err != nil {
				return fmt.Errorf("suppress: %w", err)
			}
			out.Suppressed = tag.RowsAffected() == 1
		}
		return nil
	})
	if err != nil {
		return Outcome{}, fmt.Errorf("emaillog: apply %s event: %w", ev.Type, err)
	}
	return out, nil
}

func findLog(ctx context.Context, tx pgx.Tx, provider, messageID, email string) (*string, error) {
	var id string
	var err error
	if messageID != "" {
		err = tx.QueryRow(ctx,
			`SELECT id::text FROM email_log WHERE provider = $1 AND provider_message_id = $2`,
			provider, messageID).Scan(&id)
		if err == nil {
			return &id, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("find log by message id: %w", err)
		}
	}
	err = tx.QueryRow(ctx,
		`SELECT id::text FROM email_log
		  WHERE to_email = $1 AND provider = $2 AND status IN ('sent', 'delivered')
		    AND created_at > now() - make_interval(days => $3)
		  ORDER BY created_at DESC LIMIT 1`,
		email, provider, uncorrelatedWindowDays).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find log by address: %w", err)
	}
	return &id, nil
}

func isUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
