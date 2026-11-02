package assessment

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/pagination"
)

// Subtree-aware SQL fragments shared by the group progress / analytics /
// dashboard queries. All take the group id as $1 and are composed from the
// groups package CTEs (the one definition of "this group and its subtree").
var (
	// groupStudentIDsSQL: text user ids of the students in $1's subtree.
	groupStudentIDsSQL = "(" + groups.SubtreeStudentsSQL + ")"
	// groupSubtreeIDsSQL: ids of $1 and every descendant.
	groupSubtreeIDsSQL = "(WITH RECURSIVE " + groups.SubtreeCTE("sub", "$1") + " SELECT id FROM sub)"
	// groupAncestorIDsSQL: ids of $1 and every ancestor — the groups whose
	// course assignments apply to $1.
	groupAncestorIDsSQL = "(WITH RECURSIVE " + groups.AncestorsCTE("up", "$1") + " SELECT id FROM up)"
	// groupCourseIDsSQL: ids of the courses assigned to $1 or an ancestor.
	groupCourseIDsSQL = `(SELECT ca.content_id FROM content_assignments ca
		WHERE ca.content_type = 'course' AND ca.assignee_type = 'group' AND ca.assignee_id IN ` + groupAncestorIDsSQL + `)`
)

// groupInOrgSQL guards a query to a group of the caller's org ($1 group, $2 org).
const groupInOrgSQL = `EXISTS (SELECT 1 FROM groups g WHERE g.id = $1 AND g.org_id = $2)`

var (
	ErrInvitationExpired         = errors.New("assessment: invitation expired")
	ErrInvitationAlreadyAccepted = errors.New("assessment: invitation already accepted")
	ErrInvitationAlreadyDeclined = errors.New("assessment: invitation already declined")
	ErrUserNotFound              = errors.New("assessment: user not found")
	ErrEmailMismatch             = errors.New("assessment: invitation email does not match your account")
)

type GroupCourse struct {
	CourseID   string    `json:"course_id"`
	Title      string    `json:"title"`
	Slug       string    `json:"slug"`
	Difficulty string    `json:"difficulty"`
	AssignedAt time.Time `json:"assigned_at"`
}

type GroupInvitation struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	InvitedAt   time.Time  `json:"invited_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	AcceptedAt  *time.Time `json:"accepted_at"`
	DeclinedAt  *time.Time `json:"declined_at"`
	ResentAt    *time.Time `json:"resent_at"`
	ImportJobID *string    `json:"import_job_id"`
}

// Engagement status thresholds — a student's completion ratio
// (courses_completed / courses_enrolled) buckets them for the class health
// widgets and the roster status badge. Zero attempts is always not_engaged
// regardless of ratio (an enrolled-but-untouched student isn't "on track").
const (
	StatusOnTrack      = "on_track"      // completion > 70%
	StatusNeedsSupport = "needs_support" // completion 40-70%
	StatusNotEngaged   = "not_engaged"   // completion < 40%, or zero attempts
)

// MemberStatus classifies a student's progress ratio into the three health
// buckets. attempts counts any signal of activity (tests passed, hints used,
// or courses touched) — a student with zero attempts is not_engaged even if
// their (0/0) ratio would otherwise be undefined.
func MemberStatus(coursesEnrolled, coursesCompleted, testsPassed int, avgHints float64) string {
	hasActivity := coursesEnrolled > 0 || testsPassed > 0 || avgHints > 0
	if !hasActivity {
		return StatusNotEngaged
	}
	ratio := 0.0
	if coursesEnrolled > 0 {
		ratio = float64(coursesCompleted) / float64(coursesEnrolled)
	}
	switch {
	case ratio > 0.7:
		return StatusOnTrack
	case ratio >= 0.4:
		return StatusNeedsSupport
	default:
		return StatusNotEngaged
	}
}

type MemberProgress struct {
	UserID           string     `json:"user_id"`
	Name             string     `json:"name"`
	Email            string     `json:"email"`
	CoursesEnrolled  int        `json:"courses_enrolled"`
	CoursesCompleted int        `json:"courses_completed"`
	TestsPassed      int        `json:"tests_passed"`
	AvgHints         float64    `json:"avg_hints"`
	XPTotal          int        `json:"xp_total"`
	LastActiveAt     *time.Time `json:"last_active_at"`
	Status           string     `json:"status"`
}

type InvitationToken struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type InvitationPreview struct {
	Email     string    `json:"email"`
	GroupName string    `json:"group_name"`
	OrgName   string    `json:"org_name"`
	ExpiresAt time.Time `json:"expires_at"`
	Status    string    `json:"status"`
}

func newInvitationToken() (rawToken, tokenHash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", fmt.Errorf("assessment: generate token: %w", err)
	}
	rawToken = hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(rawToken))
	tokenHash = hex.EncodeToString(sum[:])
	return rawToken, tokenHash, nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// AssignGroupCourse assigns a course to a group and, in the same transaction,
// enrolls every student of the group's subtree in it.
func (r *Repo) AssignGroupCourse(ctx context.Context, orgID, groupID, courseID, assignedBy string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $3)
			    AND EXISTS (SELECT 1 FROM courses WHERE id = $2 AND org_id = $3)`,
			groupID, courseID, orgID).Scan(&ok); err != nil {
			return fmt.Errorf("assessment: assign group course: verify: %w", err)
		}
		if !ok {
			return ErrNotFound
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO content_assignments (content_type, content_id, assignee_type, assignee_id, assigned_by)
			 SELECT 'course', $2::uuid, $4, $1::uuid, $3::uuid
			 WHERE NOT EXISTS (SELECT 1 FROM content_assignments
			   WHERE content_type = 'course' AND content_id = $2 AND assignee_type = $4 AND assignee_id = $1)`,
			groupID, courseID, assignedBy, groups.AssigneeGroup); err != nil {
			return fmt.Errorf("assessment: assign group course: %w", err)
		}
		return groups.EnrollSubtreeInCourse(ctx, tx, groupID, courseID, assignedBy)
	})
}

func (r *Repo) UnassignGroupCourse(ctx context.Context, orgID, groupID, courseID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM content_assignments
		 WHERE content_type = 'course' AND content_id = $2 AND assignee_type = $4 AND assignee_id = $1
		   AND EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $3)`,
		groupID, courseID, orgID, groups.AssigneeGroup)
	if err != nil {
		return fmt.Errorf("assessment: unassign group course: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) ListGroupCourses(ctx context.Context, orgID, groupID string) ([]GroupCourse, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT ca.content_id, c.title, c.slug, c.difficulty, ca.assigned_at
		 FROM content_assignments ca
		 JOIN courses c ON c.id = ca.content_id
		 WHERE ca.assignee_type = $3 AND ca.assignee_id = $1 AND ca.content_type = 'course'
		   AND `+groupInOrgSQL+`
		 ORDER BY ca.assigned_at`, groupID, orgID, groups.AssigneeGroup)
	if err != nil {
		return nil, fmt.Errorf("assessment: list group courses: %w", err)
	}
	defer rows.Close()
	out := []GroupCourse{}
	for rows.Next() {
		var c GroupCourse
		if err := rows.Scan(&c.CourseID, &c.Title, &c.Slug, &c.Difficulty, &c.AssignedAt); err != nil {
			return nil, fmt.Errorf("assessment: scan group course: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

const invitationTTL = 7 * 24 * time.Hour

// jobID is the group_import job that triggered these invitations, if any —
// nil for invitations created synchronously outside a job (e.g. BulkInvite).
// It lets the invite history UI group invitations sent together into one unit.
func (r *Repo) CreateGroupInvitations(ctx context.Context, orgID, groupID, invitedBy string, emails []string, jobID *string) ([]InvitationToken, error) {
	expiresAt := time.Now().Add(invitationTTL)
	out := make([]InvitationToken, 0, len(emails))

	// Pre-generate all tokens before opening the transaction so crypto work
	// doesn't hold a DB connection longer than necessary.
	type pendingInvitation struct {
		email string
		raw   string
		hash  string
	}
	pending := make([]pendingInvitation, 0, len(emails))
	for _, email := range emails {
		raw, hash, err := newInvitationToken()
		if err != nil {
			return nil, fmt.Errorf("assessment.CreateGroupInvitations: %w", err)
		}
		pending = append(pending, pendingInvitation{email: email, raw: raw, hash: hash})
		out = append(out, InvitationToken{Email: email, Token: raw})
	}

	// Collect parallel slices for unnest — one DB round-trip for all rows.
	emails2 := make([]string, len(pending))
	hashes := make([]string, len(pending))
	for i, p := range pending {
		emails2[i] = p.email
		hashes[i] = p.hash
	}

	err := r.tx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO group_invitations (group_id, org_id, email, invited_by, token_hash, expires_at, import_job_id)
			 SELECT $1, $2, u.email, $3, u.hash, $4, $7
			 FROM unnest($5::text[], $6::text[]) AS u(email, hash)
			 ON CONFLICT (group_id, email) DO UPDATE
			   SET token_hash    = EXCLUDED.token_hash,
			       expires_at    = EXCLUDED.expires_at,
			       accepted_at   = NULL,
			       declined_at   = NULL,
			       resent_at     = NULL,
			       import_job_id = EXCLUDED.import_job_id`,
			groupID, orgID, invitedBy, expiresAt, emails2, hashes, jobID)
		if err != nil {
			return fmt.Errorf("assessment: upsert invitations: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("assessment.CreateGroupInvitations: %w", err)
	}
	return out, nil
}

// ListGroupInvitations returns one page of a group's invitations, newest first.
func (r *Repo) ListGroupInvitations(ctx context.Context, orgID, groupID string, p pagination.Params) (pagination.Page[GroupInvitation], error) {
	var afterID *string
	if p.AfterID != "" {
		afterID = &p.AfterID
	}
	rows, err := r.pool.Query(ctx,
		`SELECT bi.id, bi.email, bi.invited_at, bi.expires_at, bi.accepted_at, bi.declined_at, bi.resent_at, bi.import_job_id
		 FROM group_invitations bi
		 WHERE bi.group_id = $1 AND bi.org_id = $2
		   AND ($3::timestamptz IS NULL OR (bi.invited_at, bi.id) < ($3::timestamptz, $4::uuid))
		 ORDER BY bi.invited_at DESC, bi.id DESC
		 LIMIT $5`, groupID, orgID, p.After, afterID, p.Fetch())
	if err != nil {
		return pagination.Page[GroupInvitation]{}, fmt.Errorf("assessment: list invitations: %w", err)
	}
	defer rows.Close()
	out := []GroupInvitation{}
	for rows.Next() {
		var inv GroupInvitation
		if err := rows.Scan(&inv.ID, &inv.Email, &inv.InvitedAt, &inv.ExpiresAt,
			&inv.AcceptedAt, &inv.DeclinedAt, &inv.ResentAt, &inv.ImportJobID); err != nil {
			return pagination.Page[GroupInvitation]{}, fmt.Errorf("assessment: scan invitation: %w", err)
		}
		out = append(out, inv)
	}
	if err := rows.Err(); err != nil {
		return pagination.Page[GroupInvitation]{}, fmt.Errorf("assessment: list invitations: %w", err)
	}
	return pagination.NewPage(out, p, func(i GroupInvitation) (time.Time, string) { return i.InvitedAt, i.ID }), nil
}

func (r *Repo) RevokeInvitation(ctx context.Context, orgID, invID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM group_invitations
		 WHERE id = $1 AND org_id = $2 AND accepted_at IS NULL`,
		invID, orgID)
	if err != nil {
		return fmt.Errorf("assessment: revoke invitation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) ResendInvitation(ctx context.Context, orgID, invID string) (InvitationToken, error) {
	raw, hash, err := newInvitationToken()
	if err != nil {
		return InvitationToken{}, fmt.Errorf("assessment.ResendInvitation: %w", err)
	}
	expiresAt := time.Now().Add(invitationTTL)
	var email string
	err = r.pool.QueryRow(ctx,
		`UPDATE group_invitations
		 SET token_hash = $1, expires_at = $2, resent_at = now(), accepted_at = NULL, declined_at = NULL
		 WHERE id = $3 AND org_id = $4
		 RETURNING email`,
		hash, expiresAt, invID, orgID).Scan(&email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return InvitationToken{}, ErrNotFound
		}
		return InvitationToken{}, fmt.Errorf("assessment: resend invitation: %w", err)
	}
	return InvitationToken{Email: email, Token: raw}, nil
}

func (r *Repo) GetInvitationPreview(ctx context.Context, rawToken string) (InvitationPreview, error) {
	tokenHash := hashToken(rawToken)
	var p InvitationPreview
	var acceptedAt, declinedAt *time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT bi.email, ba.name, o.name, bi.expires_at, bi.accepted_at, bi.declined_at
		 FROM group_invitations bi
		 JOIN groups ba ON ba.id = bi.group_id
		 JOIN organizations o ON o.id = bi.org_id
		 WHERE bi.token_hash = $1`, tokenHash,
	).Scan(&p.Email, &p.GroupName, &p.OrgName, &p.ExpiresAt, &acceptedAt, &declinedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return InvitationPreview{}, ErrNotFound
		}
		return InvitationPreview{}, fmt.Errorf("assessment: preview invitation: %w", err)
	}
	switch {
	case acceptedAt != nil:
		p.Status = "accepted"
	case declinedAt != nil:
		p.Status = "declined"
	case time.Now().After(p.ExpiresAt):
		p.Status = "expired"
	default:
		p.Status = "pending"
	}
	return p, nil
}

func (r *Repo) AcceptInvitation(ctx context.Context, rawToken, userID, userEmail string) (groupID string, orgID string, err error) {
	tokenHash := hashToken(rawToken)
	return groupID, orgID, r.tx(ctx, func(tx pgx.Tx) error {
		var invID, invEmail string
		var expiresAt time.Time
		var acceptedAt, declinedAt *time.Time
		if err := tx.QueryRow(ctx,
			`SELECT id, group_id, org_id, email, expires_at, accepted_at, declined_at
			 FROM group_invitations WHERE token_hash = $1`, tokenHash,
		).Scan(&invID, &groupID, &orgID, &invEmail, &expiresAt, &acceptedAt, &declinedAt); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("assessment: lookup invitation: %w", err)
		}
		if invEmail != userEmail {
			return ErrEmailMismatch
		}
		if acceptedAt != nil {
			return ErrInvitationAlreadyAccepted
		}
		if declinedAt != nil {
			return ErrInvitationAlreadyDeclined
		}
		if time.Now().After(expiresAt) {
			return ErrInvitationExpired
		}
		var newMember bool
		if err := tx.QueryRow(ctx,
			`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner')
			 ON CONFLICT (org_id, user_id) DO NOTHING
			 RETURNING true`, orgID, userID).Scan(&newMember); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("assessment: add org member: %w", err)
		}
		// Only a new membership gets the mapped role; an existing one keeps
		// whatever label and roles it already has.
		if newMember {
			if err := sysrole.Sync(ctx, tx, orgID, userID, middleware.RoleLearner, ""); err != nil {
				return fmt.Errorf("assessment: add org member: %w", err)
			}
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, $3)
			 ON CONFLICT (group_id, user_id) DO NOTHING`, groupID, userID, groups.RoleStudent); err != nil {
			return fmt.Errorf("assessment: add group member: %w", err)
		}
		// Enroll the new student in the courses already assigned to the group
		// or an ancestor; a course assigned earlier would otherwise never reach
		// someone who accepts afterwards.
		if err := groups.EnrollInGroupCourses(ctx, tx, groupID, []string{userID}); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE group_invitations SET accepted_at = now() WHERE id = $1`, invID); err != nil {
			return fmt.Errorf("assessment: mark invitation accepted: %w", err)
		}
		return nil
	})
}

func (r *Repo) DeclineInvitation(ctx context.Context, rawToken string) error {
	tokenHash := hashToken(rawToken)
	var expiresAt time.Time
	var acceptedAt, declinedAt *time.Time
	var invID string
	if err := r.pool.QueryRow(ctx,
		`SELECT id, expires_at, accepted_at, declined_at FROM group_invitations WHERE token_hash = $1`,
		tokenHash).Scan(&invID, &expiresAt, &acceptedAt, &declinedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("assessment: lookup invitation: %w", err)
	}
	if acceptedAt != nil {
		return ErrInvitationAlreadyAccepted
	}
	if declinedAt != nil {
		return ErrInvitationAlreadyDeclined
	}
	if _, err := r.pool.Exec(ctx,
		`UPDATE group_invitations SET declined_at = now() WHERE id = $1`, invID); err != nil {
		return fmt.Errorf("assessment: decline invitation: %w", err)
	}
	return nil
}

// GetGroupProgress returns the roster (students of the group's subtree) with
// each student's course/test progress plus hint usage, XP, and last-active
// timestamp scoped to this group — the data behind the Progress tab roster
// table and the class health widgets (both derived from Status, computed here
// in Go).
func (r *Repo) GetGroupProgress(ctx context.Context, orgID, groupID string) ([]MemberProgress, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT u.id, u.name, u.email,
		        COUNT(DISTINCT e.course_id) AS courses_enrolled,
		        COUNT(DISTINCT CASE WHEN e.completed_at IS NOT NULL THEN e.course_id END) AS courses_completed,
		        COUNT(DISTINCT aa.id) FILTER (WHERE aa.passed = true) AS tests_passed,
		        COALESCE(AVG(ltc.hints_used), 0) AS avg_hints,
		        COALESCE(xp.total, 0) AS xp_total,
		        xp.last_active_at
		 FROM users u
		 LEFT JOIN enrollments e ON e.user_id = u.id AND e.course_id IN `+groupCourseIDsSQL+`
		 LEFT JOIN assessment_attempts aa ON aa.user_id = u.id AND aa.status = 'evaluated'
		 LEFT JOIN lab_sessions ls ON ls.user_id = u.id
		   AND ls.lab_id IN (
		     SELECT ld.id FROM lab_definitions ld
		     JOIN course_modules cm ON cm.id = ld.module_id
		     WHERE cm.course_id IN `+groupCourseIDsSQL+`
		   )
		 LEFT JOIN lab_task_completions ltc ON ltc.session_id = ls.id
		 LEFT JOIN LATERAL (
		   SELECT SUM(xe.xp_amount) AS total, MAX(xe.created_at) AS last_active_at
		   FROM xp_events xe WHERE xe.user_id = u.id AND xe.group_id IN `+groupSubtreeIDsSQL+`
		 ) xp ON true
		 WHERE u.id::text IN `+groupStudentIDsSQL+`
		   AND `+groupInOrgSQL+`
		 GROUP BY u.id, u.name, u.email, xp.total, xp.last_active_at
		 ORDER BY u.name`, groupID, orgID)
	if err != nil {
		return nil, fmt.Errorf("assessment: get group progress: %w", err)
	}
	defer rows.Close()
	out := []MemberProgress{}
	for rows.Next() {
		var m MemberProgress
		if err := rows.Scan(&m.UserID, &m.Name, &m.Email,
			&m.CoursesEnrolled, &m.CoursesCompleted, &m.TestsPassed,
			&m.AvgHints, &m.XPTotal, &m.LastActiveAt); err != nil {
			return nil, fmt.Errorf("assessment: scan member progress: %w", err)
		}
		m.Status = MemberStatus(m.CoursesEnrolled, m.CoursesCompleted, m.TestsPassed, m.AvgHints)
		out = append(out, m)
	}
	return out, rows.Err()
}
