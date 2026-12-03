// Package accessrequests lets a visitor ask for an account while sign-ups are
// closed (SIGNUP_MODE=closed). A platform admin approves a request, which
// queues an ordinary org invite through the invite.bulk job, or declines it.
package accessrequests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/jobs/handlers"
	"github.com/mindforge/backend/internal/orgs"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit"
)

var (
	ErrNotFound            = errors.New("access request not found")
	ErrApproverCannotGrant = errors.New("approver cannot invite into the default org")
)

const (
	adminNoticeSubject = "New MindForge access request"
	// PlatformQueuePath mirrors ROUTES.PLATFORM_ACCESS_REQUESTS in frontend/lib/routes.ts.
	PlatformQueuePath = "/platform/access-requests"
)

// NotifyEnabled reports whether the admin gets the new-request email (default on).
func (r *Repo) NotifyEnabled(ctx context.Context, userID string) (bool, error) {
	enabled := true
	err := r.pool.QueryRow(ctx,
		`SELECT notify_access_requests FROM platform_admin_prefs WHERE user_id = $1`, userID,
	).Scan(&enabled)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, fmt.Errorf("accessrequests: notify pref: %w", err)
	}
	return enabled, nil
}

// SetNotify saves the admin's new-request email preference.
func (r *Repo) SetNotify(ctx context.Context, userID string, enabled bool) error {
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO platform_admin_prefs (user_id, notify_access_requests) VALUES ($1, $2)
		 ON CONFLICT (user_id) DO UPDATE SET notify_access_requests = EXCLUDED.notify_access_requests, updated_at = now()`,
		userID, enabled,
	); err != nil {
		return fmt.Errorf("accessrequests: set notify pref: %w", err)
	}
	return nil
}

// Request is one row of access_requests.
type Request struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Reason     string     `json:"reason"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ReviewedAt *time.Time `json:"reviewed_at"`
}

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// Submit records a request and, in the same statement, queues one email.send
// notification per active super_admin so the queue gets looked at. Asking
// again while one is pending refreshes it rather than adding a second row
// (uq_access_requests_pending_email); the per-request, per-admin idempotency
// key means a refresh does not email the admins again.
func (r *Repo) Submit(ctx context.Context, frontendURL, email, name, reason string) error {
	body := fmt.Sprintf("%s <%s> asked for access to MindForge.\n\nReason: %s\n\nReview it: %s%s",
		name, email, reasonOrNone(reason), frontendURL, PlatformQueuePath)
	if _, err := r.pool.Exec(ctx,
		`WITH req AS (
		     INSERT INTO access_requests (email, name, reason) VALUES ($1, $2, $3)
		     ON CONFLICT (email) WHERE status = 'pending'
		     DO UPDATE SET name = EXCLUDED.name, reason = EXCLUDED.reason, created_at = now()
		     RETURNING id
		 )
		 INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
		 SELECT $4, 'queued', $5,
		        jsonb_build_object('type', 'notification', 'to', u.email, 'to_name', u.name,
		                           'template_data', jsonb_build_object('subject', $6::text, 'body', $7::text)),
		        'access_request_admin:' || req.id || ':' || u.id
		   FROM req, users u
		   LEFT JOIN platform_admin_prefs p ON p.user_id = u.id
		  WHERE u.platform_role IN ('super_admin', 'platform_admin') AND u.status = 'active'
		    AND COALESCE(p.notify_access_requests, true)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		email, name, reason, handlers.HandlerEmailSend, jobs.PriorityNormal, adminNoticeSubject, body,
	); err != nil {
		return fmt.Errorf("accessrequests: submit: %w", err)
	}
	return nil
}

func reasonOrNone(reason string) string {
	if reason == "" {
		return "(none given)"
	}
	return reason
}

// ListPending returns one page of open requests, newest first.
func (r *Repo) ListPending(ctx context.Context, p pagination.Params) (pagination.Page[Request], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[Request]{
		Select: `SELECT id, email, name, reason, status, created_at, reviewed_at
		   FROM access_requests
		  WHERE status = 'pending'`,
		TimeCol: "created_at",
		IDCol:   "id",
		Scan: func(row pgx.Rows) (Request, error) {
			var q Request
			err := row.Scan(&q.ID, &q.Email, &q.Name, &q.Reason, &q.Status, &q.CreatedAt, &q.ReviewedAt)
			return q, err
		},
		Key: func(q Request) (time.Time, string) { return q.CreatedAt, q.ID },
	})
	if err != nil {
		return pagination.Page[Request]{}, fmt.Errorf("accessrequests: list pending: %w", err)
	}
	return page, nil
}

// Approve marks a pending request approved and, in the same transaction,
// queues the invite.bulk job that creates the org invite and emails it. The
// job is keyed on the request, so approving twice cannot invite twice.
func (r *Repo) Approve(ctx context.Context, orgID, requestID, approverID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("accessrequests: approve: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// The invite job checks the inviter's org role (CanGrantRole); fail here
	// with a clear error instead of in a background retry loop.
	var role string
	err = tx.QueryRow(ctx,
		`SELECT role FROM org_members WHERE org_id = $1 AND user_id = $2 AND status = 'active'`,
		orgID, approverID,
	).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !orgs.CanGrantRole(role, orgs.RoleLearner)) {
		return ErrApproverCannotGrant
	}
	if err != nil {
		return fmt.Errorf("accessrequests: approve: approver role: %w", err)
	}

	var email string
	err = tx.QueryRow(ctx,
		`UPDATE access_requests SET status = 'approved', reviewed_at = now(), reviewed_by = $2
		  WHERE id = $1 AND status = 'pending' RETURNING email`,
		requestID, approverID,
	).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("accessrequests: approve: update: %w", err)
	}

	payload, err := json.Marshal(handlers.BulkInvitePayload{
		OrgID: orgID, InviterID: approverID, Emails: []string{email}, Role: orgs.RoleLearner,
	})
	if err != nil {
		return fmt.Errorf("accessrequests: approve: marshal: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key, org_id, created_by)
		 VALUES ($1, 'queued', $2, $3, $4, $5, $6)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		handlers.HandlerBulkInvite, jobs.PriorityNormal, payload, "access_request_invite:"+requestID, orgID, approverID,
	); err != nil {
		return fmt.Errorf("accessrequests: approve: enqueue invite: %w", err)
	}
	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: approverID, Action: "access_request.approved",
		TargetType: platformaudit.TargetAccessReq, TargetID: requestID, After: map[string]string{"email": email},
	}); err != nil {
		return fmt.Errorf("accessrequests: approve: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("accessrequests: approve: commit: %w", err)
	}
	return nil
}

// Decline closes a pending request without inviting.
func (r *Repo) Decline(ctx context.Context, requestID, reviewerID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("accessrequests: decline: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var email string
	err = tx.QueryRow(ctx,
		`UPDATE access_requests SET status = 'declined', reviewed_at = now(), reviewed_by = $2
		  WHERE id = $1 AND status = 'pending' RETURNING email`,
		requestID, reviewerID,
	).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("accessrequests: decline: %w", err)
	}
	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: reviewerID, Action: "access_request.declined",
		TargetType: platformaudit.TargetAccessReq, TargetID: requestID, After: map[string]string{"email": email},
	}); err != nil {
		return fmt.Errorf("accessrequests: decline: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("accessrequests: decline: commit: %w", err)
	}
	return nil
}
