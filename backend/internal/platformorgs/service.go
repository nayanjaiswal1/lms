// Package platformorgs is the platform owner's cross-tenant view of
// organizations: list, detail and the lifecycle actions no single org can do
// for itself (suspend/restore, transfer ownership, soft-delete with a grace
// period).
//
// Every mutation is super_admin-only and writes its platform_audit_logs row in
// the same transaction as the change (platformaudit.Record). Suspending or
// deleting an org never removes data: members, courses and progress stay and
// the org is only blocked at the request gate (middleware.RequireActiveOrg,
// RequireOrgMember) until it is restored.
package platformorgs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit"
)

const (
	actionSuspended   = "org.suspended"
	actionRestored    = "org.restored"
	actionTransferred = "org.ownership_transferred"
	actionDeleted     = "org.deletion_scheduled"

	// DeletionGrace is how long a deleted org stays restorable.
	DeletionGrace = 30 * 24 * time.Hour

	// The detail page's member list is a support view, not an export.
	memberLimit = 100
	// ActiveWindow is the look-back for "active learners" in the usage summary.
	activeWindow = 30 * 24 * time.Hour
)

// Org statuses this package reads and writes (mirrors orgs.Status*).
const (
	statusActive    = "active"
	statusSuspended = "suspended"
	statusArchived  = "archived"
)

var (
	ErrNotFound        = errors.New("organization not found")
	ErrAlreadyArchived = errors.New("organization is pending deletion; restore it first")
	ErrNotMember       = errors.New("new owner must be an active member of the organization")
	ErrAlreadyOwner    = errors.New("that member already owns the organization")
	ErrOrgHeld         = errors.New("organization is suspended or pending deletion; restore it first")
)

// Service holds the dependencies of every action.
type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool, now: time.Now} }

// ListFilter narrows the org list. Zero values mean "any".
type ListFilter struct {
	Search string // name, slug or exact id
	Status string
	Tier   string
}

// Summary is one row of the org list.
type Summary struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Name        string     `json:"name"`
	Status      string     `json:"status"`
	TierID      string     `json:"tier_id"`
	TierName    string     `json:"tier_name"`
	MemberCount int        `json:"member_count"`
	CreatedAt   time.Time  `json:"created_at"`
	DeleteAfter *time.Time `json:"delete_after"`
}

// List pages orgs newest first.
func (s *Service) List(ctx context.Context, p pagination.Params, f ListFilter) (pagination.Page[Summary], error) {
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[Summary]{
		Select: `SELECT o.id::text, o.slug, o.name, o.status, o.tier_id, COALESCE(t.name, o.tier_id),
		                o.active_member_count, o.created_at, o.delete_after
		           FROM organizations o LEFT JOIN pricing_tiers t ON t.id = o.tier_id
		          WHERE ($1 = '' OR o.name ILIKE '%' || $1 || '%' OR o.slug ILIKE '%' || $1 || '%' OR o.id::text = $1)
		            AND ($2 = '' OR o.status = $2)
		            AND ($3 = '' OR o.tier_id = $3)`,
		Args:    []any{f.Search, f.Status, f.Tier},
		TimeCol: "o.created_at",
		IDCol:   "o.id",
		Scan: func(rows pgx.Rows) (Summary, error) {
			var o Summary
			err := rows.Scan(&o.ID, &o.Slug, &o.Name, &o.Status, &o.TierID, &o.TierName,
				&o.MemberCount, &o.CreatedAt, &o.DeleteAfter)
			return o, err
		},
		Key: func(o Summary) (time.Time, string) { return o.CreatedAt, o.ID },
	})
	if err != nil {
		return page, fmt.Errorf("platformorgs: list: %w", err)
	}
	return page, nil
}

// Detail is everything the org page shows.
type Detail struct {
	ID              string     `json:"id"`
	Slug            string     `json:"slug"`
	Name            string     `json:"name"`
	Status          string     `json:"status"`
	StatusReason    *string    `json:"status_reason"`
	StatusChangedAt *time.Time `json:"status_changed_at"`
	DeleteAfter     *time.Time `json:"delete_after"`
	TierID          string     `json:"tier_id"`
	TierName        string     `json:"tier_name"`
	OrgType         *string    `json:"org_type"`
	SeatLimit       *int       `json:"seat_limit"`
	CreatedAt       time.Time  `json:"created_at"`
	Usage           Usage      `json:"usage"`
	Owners          []Member   `json:"owners"`
	Members         []Member   `json:"members"`
}

// Usage is the summary block: counts only, no per-learner data.
type Usage struct {
	ActiveMembers  int        `json:"active_members"`
	ActiveLearners int        `json:"active_learners_30d"`
	Courses        int        `json:"courses"`
	Groups         int        `json:"groups"`
	LastActiveAt   *time.Time `json:"last_active_at"`
}

// Member is a read-only membership row.
type Member struct {
	UserID       string     `json:"user_id"`
	Name         string     `json:"name"`
	Email        string     `json:"email"`
	Role         string     `json:"role"`
	Status       string     `json:"status"`
	JoinedAt     time.Time  `json:"joined_at"`
	LastActiveAt *time.Time `json:"last_active_at"`
}

// Get loads one org's detail.
func (s *Service) Get(ctx context.Context, orgID string) (*Detail, error) {
	d := Detail{Owners: []Member{}, Members: []Member{}}
	err := s.pool.QueryRow(ctx,
		`SELECT o.id::text, o.slug, o.name, o.status, o.status_reason, o.status_changed_at, o.delete_after,
		        o.tier_id, COALESCE(t.name, o.tier_id), o.org_type, o.seat_limit, o.created_at,
		        o.active_member_count,
		        (SELECT count(*) FROM courses c WHERE c.org_id = o.id),
		        (SELECT count(*) FROM groups b WHERE b.org_id = o.id)
		   FROM organizations o LEFT JOIN pricing_tiers t ON t.id = o.tier_id
		  WHERE o.id = $1`, orgID,
	).Scan(&d.ID, &d.Slug, &d.Name, &d.Status, &d.StatusReason, &d.StatusChangedAt, &d.DeleteAfter,
		&d.TierID, &d.TierName, &d.OrgType, &d.SeatLimit, &d.CreatedAt,
		&d.Usage.ActiveMembers, &d.Usage.Courses, &d.Usage.Groups)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("platformorgs: load org: %w", err)
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE m.role = 'learner' AND u.last_active_at > $2), max(u.last_active_at)
		   FROM org_members m JOIN users u ON u.id = m.user_id
		  WHERE m.org_id = $1 AND m.status = 'active'`, orgID, s.now().Add(-activeWindow),
	).Scan(&d.Usage.ActiveLearners, &d.Usage.LastActiveAt); err != nil {
		return nil, fmt.Errorf("platformorgs: usage: %w", err)
	}

	const memberSQL = `SELECT m.user_id::text, u.name, u.email, m.role, m.status, m.joined_at, u.last_active_at
		   FROM org_members m JOIN users u ON u.id = m.user_id
		  WHERE m.org_id = $1 AND m.status <> 'removed'`
	if d.Owners, err = collect[Member](ctx, s.pool, memberSQL+` AND m.role = 'owner' AND m.status = 'active' ORDER BY m.joined_at`, orgID); err != nil {
		return nil, fmt.Errorf("platformorgs: owners: %w", err)
	}
	if d.Members, err = collect[Member](ctx, s.pool,
		memberSQL+` ORDER BY array_position(ARRAY['owner','admin','instructor','mentor','learner'], m.role), m.joined_at LIMIT $2`,
		orgID, memberLimit); err != nil {
		return nil, fmt.Errorf("platformorgs: members: %w", err)
	}
	return &d, nil
}

func collect[T any](ctx context.Context, q pagination.Querier, sql string, args ...any) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []T{}
	}
	return out, nil
}

type orgRow struct {
	status, statusBefore string
	reason               *string
}

// lockOrg locks the org row for the rest of the transaction.
func lockOrg(ctx context.Context, tx pgx.Tx, orgID string) (orgRow, error) {
	var o orgRow
	var before *string
	err := tx.QueryRow(ctx, `SELECT status, status_before, status_reason FROM organizations WHERE id = $1 FOR UPDATE`, orgID).
		Scan(&o.status, &before, &o.reason)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	if err != nil {
		return o, fmt.Errorf("lock org: %w", err)
	}
	if before != nil {
		o.statusBefore = *before
	}
	return o, nil
}

// inTx runs fn in a transaction with the org locked; the audit row fn writes
// commits or rolls back with the change.
func (s *Service) inTx(ctx context.Context, orgID string, fn func(tx pgx.Tx, o orgRow) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("platformorgs: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	o, err := lockOrg(ctx, tx, orgID)
	if err == nil {
		err = fn(tx, o)
	}
	if err != nil {
		if isDomain(err) {
			return err
		}
		return fmt.Errorf("platformorgs: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("platformorgs: commit: %w", err)
	}
	return nil
}

// hold moves the org to status (suspended or archived), remembering what to
// restore to. A suspended org that is then deleted keeps its original
// restore target.
func hold(ctx context.Context, tx pgx.Tx, orgID string, o orgRow, status, reason string, deleteAfter *time.Time) error {
	before := o.status
	if o.status == statusSuspended {
		before = o.statusBefore
	}
	if before == "" || before == statusSuspended || before == statusArchived {
		before = statusActive
	}
	if _, err := tx.Exec(ctx,
		`UPDATE organizations SET status = $2, status_before = $3, status_reason = NULLIF($4, ''),
		        status_changed_at = now(), delete_after = $5, updated_at = now() WHERE id = $1`,
		orgID, status, before, reason, deleteAfter); err != nil {
		return fmt.Errorf("update org status: %w", err)
	}
	return nil
}

// Suspend blocks every member of the org. Re-suspending is a no-op.
func (s *Service) Suspend(ctx context.Context, actorID, orgID, reason string) error {
	return s.inTx(ctx, orgID, func(tx pgx.Tx, o orgRow) error {
		switch o.status {
		case statusSuspended:
			return nil
		case statusArchived:
			return ErrAlreadyArchived
		}
		if err := hold(ctx, tx, orgID, o, statusSuspended, reason, nil); err != nil {
			return err
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionSuspended, TargetType: platformaudit.TargetOrg, TargetID: orgID,
			Before: map[string]string{"status": o.status}, After: map[string]string{"status": statusSuspended, "reason": reason},
		})
	})
}

// Restore lifts a suspension or cancels a pending deletion, returning the org
// to the status it had before. Restoring an active org is a no-op.
func (s *Service) Restore(ctx context.Context, actorID, orgID string) error {
	return s.inTx(ctx, orgID, func(tx pgx.Tx, o orgRow) error {
		if o.status != statusSuspended && o.status != statusArchived {
			return nil
		}
		to := o.statusBefore
		if to == "" {
			to = statusActive
		}
		if _, err := tx.Exec(ctx,
			`UPDATE organizations SET status = $2, status_before = NULL, status_reason = NULL,
			        status_changed_at = now(), delete_after = NULL, updated_at = now() WHERE id = $1`,
			orgID, to); err != nil {
			return fmt.Errorf("restore org: %w", err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionRestored, TargetType: platformaudit.TargetOrg, TargetID: orgID,
			Before: map[string]string{"status": o.status}, After: map[string]string{"status": to},
		})
	})
}

// ScheduleDeletion soft-deletes the org: it is archived (blocked, data kept)
// and stays restorable until the returned time. Re-deleting is a no-op that
// keeps the original deadline.
//
// ponytail: nothing purges the rows when the grace ends; the org stays
// archived and restorable. Ceiling: add a sweep over idx_organizations_delete_after
// once a data-erasure policy for tenant content exists.
func (s *Service) ScheduleDeletion(ctx context.Context, actorID, orgID, reason string) (time.Time, error) {
	var deleteAfter time.Time
	err := s.inTx(ctx, orgID, func(tx pgx.Tx, o orgRow) error {
		if o.status == statusArchived {
			return tx.QueryRow(ctx, `SELECT COALESCE(delete_after, now()) FROM organizations WHERE id = $1`, orgID).Scan(&deleteAfter)
		}
		deleteAfter = s.now().Add(DeletionGrace)
		if err := hold(ctx, tx, orgID, o, statusArchived, reason, &deleteAfter); err != nil {
			return err
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionDeleted, TargetType: platformaudit.TargetOrg, TargetID: orgID,
			Before: map[string]string{"status": o.status},
			After:  map[string]any{"status": statusArchived, "reason": reason, "delete_after": deleteAfter},
		})
	})
	return deleteAfter, err
}

// TransferOwnership makes newOwnerID the owner and demotes every other owner
// to admin, so the org keeps exactly one owner and never zero (the last-owner
// trigger would refuse that). The new owner must be an active member.
func (s *Service) TransferOwnership(ctx context.Context, actorID, orgID, newOwnerID string) error {
	return s.inTx(ctx, orgID, func(tx pgx.Tx, o orgRow) error {
		if o.status == statusSuspended || o.status == statusArchived {
			return ErrOrgHeld
		}
		var role string
		err := tx.QueryRow(ctx,
			`SELECT role FROM org_members WHERE org_id = $1 AND user_id = $2 AND status = 'active' FOR UPDATE`,
			orgID, newOwnerID).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotMember
		}
		if err != nil {
			return fmt.Errorf("read new owner: %w", err)
		}
		var previous []string
		rows, err := tx.Query(ctx,
			`SELECT user_id::text FROM org_members WHERE org_id = $1 AND role = 'owner' AND status = 'active' AND user_id <> $2`,
			orgID, newOwnerID)
		if err != nil {
			return fmt.Errorf("read owners: %w", err)
		}
		if previous, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return fmt.Errorf("read owners: %w", err)
		}
		if role == "owner" && len(previous) == 0 {
			return ErrAlreadyOwner
		}
		// Promote first so the org is never ownerless mid-transaction.
		if _, err := tx.Exec(ctx,
			`UPDATE org_members SET role = 'owner', updated_at = now() WHERE org_id = $1 AND user_id = $2`,
			orgID, newOwnerID); err != nil {
			return fmt.Errorf("promote owner: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE org_members SET role = 'admin', updated_at = now()
			  WHERE org_id = $1 AND role = 'owner' AND status = 'active' AND user_id <> $2`,
			orgID, newOwnerID); err != nil {
			return fmt.Errorf("demote owners: %w", err)
		}
		if previous == nil {
			previous = []string{}
		}
		// The org's own audit trail shows the change to its admins too.
		beforeJSON, _ := json.Marshal(map[string]any{"owners": previous})
		afterJSON, _ := json.Marshal(map[string]any{"owners": []string{newOwnerID}})
		if _, err := tx.Exec(ctx,
			`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state)
			 VALUES ($1, $2, 'org.ownership_transferred', 'user', $3, $4, $5)`,
			orgID, actorID, newOwnerID, beforeJSON, afterJSON); err != nil {
			return fmt.Errorf("org audit log: %w", err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionTransferred, TargetType: platformaudit.TargetOrg, TargetID: orgID,
			Before: map[string]any{"owners": previous}, After: map[string]any{"owners": []string{newOwnerID}},
		})
	})
}

func isDomain(err error) bool {
	for _, e := range []error{ErrNotFound, ErrAlreadyArchived, ErrNotMember, ErrAlreadyOwner, ErrOrgHeld} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}
