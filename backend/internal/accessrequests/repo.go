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
)

var (
	ErrNotFound            = errors.New("access request not found")
	ErrApproverCannotGrant = errors.New("approver cannot invite into the default org")
)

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

// Submit records a request. Asking again while one is pending refreshes it
// rather than adding a second row (uq_access_requests_pending_email).
func (r *Repo) Submit(ctx context.Context, email, name, reason string) error {
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO access_requests (email, name, reason) VALUES ($1, $2, $3)
		 ON CONFLICT (email) WHERE status = 'pending'
		 DO UPDATE SET name = EXCLUDED.name, reason = EXCLUDED.reason, created_at = now()`,
		email, name, reason,
	); err != nil {
		return fmt.Errorf("accessrequests: submit: %w", err)
	}
	return nil
}

// ListPending returns open requests, newest first.
func (r *Repo) ListPending(ctx context.Context) ([]Request, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, email, name, reason, status, created_at, reviewed_at
		   FROM access_requests WHERE status = 'pending' ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("accessrequests: list: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Request, error) {
		var q Request
		err := row.Scan(&q.ID, &q.Email, &q.Name, &q.Reason, &q.Status, &q.CreatedAt, &q.ReviewedAt)
		return q, err
	})
	if err != nil {
		return nil, fmt.Errorf("accessrequests: list scan: %w", err)
	}
	return out, nil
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
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("accessrequests: approve: commit: %w", err)
	}
	return nil
}

// Decline closes a pending request without inviting.
func (r *Repo) Decline(ctx context.Context, requestID, reviewerID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE access_requests SET status = 'declined', reviewed_at = now(), reviewed_by = $2
		  WHERE id = $1 AND status = 'pending'`,
		requestID, reviewerID,
	)
	if err != nil {
		return fmt.Errorf("accessrequests: decline: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
