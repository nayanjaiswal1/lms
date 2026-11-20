package contentrelease

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/pagination"
)

// MaxApprovalCommentBytes bounds an approval or rejection comment.
const MaxApprovalCommentBytes = 1000

// Org setting org_settings.content_approval.
const (
	ApprovalRequired = "required"
	ApprovalOff      = "off"
)

var (
	// ErrNotApproved: the org requires approval and this release has no approval
	// for its exact digest. HTTP 409.
	ErrNotApproved = errors.New("contentrelease: release is not approved")
	// ErrSelfApproval: a submitter may not approve their own release unless they
	// are the org's only content.approve holder. HTTP 409.
	ErrSelfApproval = errors.New("contentrelease: cannot approve your own submission")
)

// Notifier writes in-app notifications inside the caller's transaction.
type Notifier interface {
	NotifyMany(ctx context.Context, tx pgx.Tx, base notifications.New, userIDs []string) error
}

// WithNotifier makes Submit and the decisions notify the people involved.
func (s *Service) WithNotifier(n Notifier) *Service {
	s.notifier = n
	return s
}

// approvalOKSQL is the one definition of "may be served under the org's approval
// policy", over a content_releases row r joined to its course c: first-party
// releases (no id namespace) are exempt, so is an org that switched approval
// off, otherwise an approved row for this release's exact digest must exist.
const approvalOKSQL = `(COALESCE(r.manifest->>'id_namespace', '') = ''
	OR COALESCE((SELECT s.content_approval FROM org_settings s WHERE s.org_id = c.org_id), 'required') = 'off'
	OR EXISTS (SELECT 1 FROM content_release_approvals a WHERE a.release_id = r.id AND a.state = 'approved' AND a.digest = r.digest))`

// approvedOrNotRequired returns ErrNotApproved unless the org's policy lets
// the release be served (see approvalOKSQL).
func approvedOrNotRequired(ctx context.Context, q querier, orgID, releaseID string) error {
	var ok bool
	err := q.QueryRow(ctx, `SELECT `+approvalOKSQL+` FROM content_releases r JOIN courses c ON c.id = r.course_id
		WHERE r.id = $2 AND c.org_id = $1`, orgID, releaseID).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("contentrelease: approval check: %w", err)
	}
	if !ok {
		return ErrNotApproved
	}
	return nil
}

func validComment(comment string, required bool) (string, error) {
	comment = strings.TrimSpace(comment)
	if required && comment == "" {
		return "", fmt.Errorf("contentrelease: a comment is required: %w", ErrInvalid)
	}
	if len(comment) > MaxApprovalCommentBytes {
		return "", fmt.Errorf("contentrelease: comment is longer than %d bytes: %w", MaxApprovalCommentBytes, ErrInvalid)
	}
	return comment, nil
}

func addEvent(ctx context.Context, tx pgx.Tx, orgID, releaseID, digest, actorID, action, comment string) (string, error) {
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO content_release_approval_events (release_id, org_id, digest, actor_id, action, comment)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`, releaseID, orgID, digest, actorID, action, comment).Scan(&id); err != nil {
		return "", fmt.Errorf("contentrelease: approval event: %w", err)
	}
	return id, nil
}

func (s *Service) notify(ctx context.Context, tx pgx.Tx, orgID, releaseID, actorID, eventID, typ, title string, to []string) error {
	if s.notifier == nil || len(to) == 0 {
		return nil
	}
	entity := "content_release"
	return s.notifier.NotifyMany(ctx, tx, notifications.New{
		OrgID: orgID, Type: typ, Title: title, EntityType: &entity, EntityID: &releaseID,
		ActorUserID: &actorID, DedupeKey: typ + ":" + eventID,
	}, to)
}

func without(ids []string, id string) []string {
	out := []string{}
	for _, v := range ids {
		if v != id {
			out = append(out, v)
		}
	}
	return out
}

// Submit asks the org's approvers to approve a verified release. Re-submitting
// a pending or rejected release refreshes the request; an approved one is left
// as is. Approvers (content.approve holders other than the submitter) are notified.
func (s *Service) Submit(ctx context.Context, orgID, releaseID, userID string) error {
	if _, err := uuid.Parse(releaseID); err != nil {
		return ErrNotFound
	}
	rel, err := s.get(ctx, orgID, releaseID)
	if err != nil {
		return err
	}
	if rel.Status != "verified" {
		return fmt.Errorf("contentrelease.Submit: release is %s: %w", rel.Status, ErrNotVerified)
	}
	approvers, err := authz.NewRepo(s.pool).OrgPermissionHolders(ctx, orgID, PermissionApprove)
	if err != nil {
		return fmt.Errorf("contentrelease.Submit: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("contentrelease.Submit: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `INSERT INTO content_release_approvals (release_id, org_id, digest, state, submitted_by)
		SELECT r.id, c.org_id, r.digest, 'pending', $3 FROM content_releases r JOIN courses c ON c.id = r.course_id
		WHERE r.id = $2 AND c.org_id = $1 AND r.status = 'verified'
		ON CONFLICT (release_id) DO UPDATE SET state = 'pending', submitted_by = EXCLUDED.submitted_by, submitted_at = now(),
			decided_by = NULL, decided_at = NULL, comment = ''
			WHERE content_release_approvals.state <> 'approved'`, orgID, releaseID, userID)
	if err != nil {
		return fmt.Errorf("contentrelease.Submit: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil // already approved (or yanked in between): nothing to request
	}
	evt, err := addEvent(ctx, tx, orgID, releaseID, rel.Digest, userID, "submit", "")
	if err != nil {
		return err
	}
	if err := s.notify(ctx, tx, orgID, releaseID, userID, evt, "content.approval_requested",
		fmt.Sprintf("Course release #%d needs approval", rel.Seq), without(approvers, userID)); err != nil {
		return fmt.Errorf("contentrelease.Submit: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("contentrelease.Submit: commit: %w", err)
	}
	return nil
}

// Approve approves the pending request of a verified release and, for an org
// tracking latest, serves it. The submitter may not approve their own request
// unless they are the org's only content.approve holder. Approving an
// already-approved release only retries serving it.
func (s *Service) Approve(ctx context.Context, orgID, releaseID, userID, comment string) error {
	comment, err := validComment(comment, false)
	if err != nil {
		return err
	}
	courseID, err := s.decide(ctx, orgID, releaseID, userID, "approve", comment)
	if err != nil {
		return err
	}
	if err := s.trackLatest(ctx, orgID, courseID); err != nil {
		return fmt.Errorf("contentrelease.Approve: %w", err)
	}
	return nil
}

// Reject declines the pending request; a comment says why.
func (s *Service) Reject(ctx context.Context, orgID, releaseID, userID, comment string) error {
	comment, err := validComment(comment, true)
	if err != nil {
		return err
	}
	_, err = s.decide(ctx, orgID, releaseID, userID, "reject", comment)
	return err
}

// decide records an approve or reject under a row lock and returns the course id.
func (s *Service) decide(ctx context.Context, orgID, releaseID, userID, action, comment string) (string, error) {
	if _, err := uuid.Parse(releaseID); err != nil {
		return "", ErrNotFound
	}
	approvers, err := authz.NewRepo(s.pool).OrgPermissionHolders(ctx, orgID, PermissionApprove)
	if err != nil {
		return "", fmt.Errorf("contentrelease.%s: %w", action, err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("contentrelease.%s: begin: %w", action, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var state, digest, status, courseID string
	var submitter *string
	var seq int
	err = tx.QueryRow(ctx, `SELECT a.state, a.digest, r.status, r.course_id::text, r.seq, a.submitted_by::text
		FROM content_release_approvals a JOIN content_releases r ON r.id = a.release_id JOIN courses c ON c.id = r.course_id
		WHERE a.release_id = $2 AND c.org_id = $1 FOR UPDATE OF a`, orgID, releaseID).Scan(&state, &digest, &status, &courseID, &seq, &submitter)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("contentrelease.%s: %w", action, err)
	}
	if action == "approve" && state == "approved" {
		return courseID, nil
	}
	if state != "pending" {
		return "", fmt.Errorf("contentrelease.%s: request is %s: %w", action, state, ErrInvalidTransition)
	}
	if status != "verified" {
		return "", fmt.Errorf("contentrelease.%s: release is %s: %w", action, status, ErrNotVerified)
	}
	if action == "approve" && submitter != nil && *submitter == userID && !(len(approvers) == 1 && approvers[0] == userID) {
		return "", ErrSelfApproval
	}
	next := map[string]string{"approve": "approved", "reject": "rejected"}[action]
	if _, err := tx.Exec(ctx, `UPDATE content_release_approvals SET state = $2, decided_by = $3, decided_at = now(), comment = $4 WHERE release_id = $1`,
		releaseID, next, userID, comment); err != nil {
		return "", fmt.Errorf("contentrelease.%s: %w", action, err)
	}
	evt, err := addEvent(ctx, tx, orgID, releaseID, digest, userID, action, comment)
	if err != nil {
		return "", err
	}
	if submitter != nil && *submitter != userID {
		if err := s.notify(ctx, tx, orgID, releaseID, userID, evt, "content.approval_"+next,
			fmt.Sprintf("Course release #%d was %s", seq, next), []string{*submitter}); err != nil {
			return "", fmt.Errorf("contentrelease.%s: %w", action, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("contentrelease.%s: commit: %w", action, err)
	}
	return courseID, nil
}

// PendingApproval is one request awaiting a decision.
type PendingApproval struct {
	Release       Release   `json:"release"`
	CourseSlug    string    `json:"course_slug"`
	SubmittedBy   *string   `json:"submitted_by"`
	SubmitterName *string   `json:"submitter_name"`
	SubmittedAt   time.Time `json:"submitted_at"`
}

// ListPending pages the org's pending approval requests, newest first.
func (s *Service) ListPending(ctx context.Context, orgID string, p pagination.Params) (pagination.Page[PendingApproval], error) {
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[PendingApproval]{
		Select: `SELECT r.id, r.course_id, r.seq, r.digest, r.status, r.created_at, c.slug, a.submitted_by::text, u.name, a.submitted_at
			FROM content_release_approvals a JOIN content_releases r ON r.id = a.release_id JOIN courses c ON c.id = r.course_id
			LEFT JOIN users u ON u.id = a.submitted_by
			WHERE c.org_id = $1 AND a.state = 'pending' AND r.status = 'verified'`,
		Args:    []any{orgID},
		TimeCol: "a.submitted_at",
		IDCol:   "a.release_id",
		Scan: func(row pgx.Rows) (PendingApproval, error) {
			var p PendingApproval
			err := row.Scan(&p.Release.ID, &p.Release.CourseID, &p.Release.Seq, &p.Release.Digest, &p.Release.Status, &p.Release.CreatedAt, &p.CourseSlug, &p.SubmittedBy, &p.SubmitterName, &p.SubmittedAt)
			return p, err
		},
		Key: func(p PendingApproval) (time.Time, string) { return p.SubmittedAt, p.Release.ID },
	})
	if err != nil {
		return pagination.Page[PendingApproval]{}, fmt.Errorf("contentrelease.ListPending: %w", err)
	}
	return page, nil
}
