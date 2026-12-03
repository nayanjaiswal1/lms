// Package assignments lets an org assign a course or learning path to groups
// or people with an optional due date, and tracks who has finished. Assigning
// enrols (courses) or subscribes (paths) the recipients in the same
// transaction; members who join the group later inherit it through
// groups.EnrollInGroupCourses. Reminder and overdue notifications run from the
// jobs system (see Reminders).
package assignments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/contentrelease/servable"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/pagination"
)

var (
	// ErrNotFound is an assignment, content or assignee that is not in the caller's org.
	ErrNotFound = errors.New("assignments: not found")
	// ErrInvalid is a request the API rejects; the message is safe to show.
	ErrInvalid = errors.New("assignments: invalid")
	// ErrNotServable is a course that learners cannot open yet (no verified release).
	ErrNotServable = errors.New("assignments: course is not published")
)

// Content and assignee kinds.
const (
	ContentCourse = "course"
	ContentPath   = "path"
	AssigneeUser  = "user"
	AssigneeGroup = groups.AssigneeGroup
)

// Limits.
const (
	// MaxAssignees is how many people or groups one request may assign to.
	MaxAssignees = 100
	// DefaultRemindDays is the reminder lead time when none is given.
	DefaultRemindDays = 3
	// MaxRemindDays is the longest reminder lead time.
	MaxRemindDays = 30
	// myLimit caps the learner's own list.
	// ponytail: no paging; a learner with more than 100 open assignments sees the 100 most urgent.
	myLimit = 100
)

// Service reads and writes assignments.
type Service struct{ pool *pgxpool.Pool }

// NewService builds the service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// CreateInput is one assign request.
type CreateInput struct {
	ContentType      string
	ContentID        string
	AssigneeType     string
	AssigneeIDs      []string
	DueAt            *time.Time
	RemindDaysBefore *int
}

// Assignment is one row of the admin list, with its recipients' progress.
type Assignment struct {
	ID               string     `json:"id"`
	ContentType      string     `json:"content_type"`
	ContentID        string     `json:"content_id"`
	ContentTitle     string     `json:"content_title"`
	AssigneeType     string     `json:"assignee_type"`
	AssigneeID       string     `json:"assignee_id"`
	AssigneeName     string     `json:"assignee_name"`
	DueAt            *time.Time `json:"due_at"`
	RemindDaysBefore int        `json:"remind_days_before"`
	AssignedAt       time.Time  `json:"assigned_at"`
	Recipients       int        `json:"recipients"`
	Completed        int        `json:"completed"`
	InProgress       int        `json:"in_progress"`
	NotStarted       int        `json:"not_started"`
	Overdue          int        `json:"overdue"`
}

// Option is an id and label for a picker.
type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Options feeds the assign form's pickers.
type Options struct {
	Groups  []Option `json:"groups"`
	Members []Option `json:"members"`
	Courses []Option `json:"courses"`
	Paths   []Option `json:"paths"`
}

// pickerMax caps each picker.
// ponytail: one unpaged list per picker; past 500 entries switch it to a searchable, paged endpoint.
const pickerMax = 500

func validateInput(in CreateInput, now time.Time) error {
	if in.ContentType != ContentCourse && in.ContentType != ContentPath {
		return fmt.Errorf("%w: content_type must be course or path", ErrInvalid)
	}
	if in.AssigneeType != AssigneeUser && in.AssigneeType != AssigneeGroup {
		return fmt.Errorf("%w: assignee_type must be user or group", ErrInvalid)
	}
	if len(in.AssigneeIDs) == 0 || len(in.AssigneeIDs) > MaxAssignees {
		return fmt.Errorf("%w: choose between 1 and %d assignees", ErrInvalid, MaxAssignees)
	}
	return validateSchedule(in.DueAt, in.RemindDaysBefore, now)
}

func validateSchedule(due *time.Time, remind *int, now time.Time) error {
	if due != nil && !due.After(now) {
		return fmt.Errorf("%w: the due date must be in the future", ErrInvalid)
	}
	if remind != nil && (*remind < 0 || *remind > MaxRemindDays) {
		return fmt.Errorf("%w: reminder must be 0 to %d days before", ErrInvalid, MaxRemindDays)
	}
	return nil
}

// Create assigns the content to every assignee and enrols or subscribes the
// recipients, all in one transaction. Assigning again updates the due date and
// reminder. It returns the ids of the assignments, in assignee order.
func (s *Service) Create(ctx context.Context, orgID, actorID string, in CreateInput) ([]string, error) {
	if err := validateInput(in, time.Now()); err != nil {
		return nil, err
	}
	remind := DefaultRemindDays
	if in.RemindDaysBefore != nil {
		remind = *in.RemindDaysBefore
	}
	ids := make([]string, 0, len(in.AssigneeIDs))
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if err := s.checkContent(ctx, tx, orgID, in.ContentType, in.ContentID); err != nil {
			return err
		}
		for _, a := range in.AssigneeIDs {
			if err := checkAssignee(ctx, tx, orgID, in.AssigneeType, a); err != nil {
				return err
			}
			var id string
			if err := tx.QueryRow(ctx,
				`INSERT INTO content_assignments
				   (org_id, content_type, content_id, assignee_type, assignee_id, due_at, remind_days_before, assigned_by)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
				 ON CONFLICT (content_type, content_id, assignee_type, assignee_id)
				 DO UPDATE SET org_id = EXCLUDED.org_id, due_at = EXCLUDED.due_at,
				               remind_days_before = EXCLUDED.remind_days_before
				 RETURNING id::text`,
				orgID, in.ContentType, in.ContentID, in.AssigneeType, a, in.DueAt, remind, actorID).Scan(&id); err != nil {
				return fmt.Errorf("assignments: insert: %w", err)
			}
			ids = append(ids, id)
			if err := enrol(ctx, tx, in, a, actorID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// checkContent verifies the course or path belongs to the org (a path may also
// be a system path) and, for a course, that learners can open it.
func (s *Service) checkContent(ctx context.Context, tx pgx.Tx, orgID, kind, id string) error {
	var ok bool
	var q string
	if kind == ContentCourse {
		q = `SELECT EXISTS (SELECT 1 FROM courses WHERE id = $1 AND org_id = $2)`
	} else {
		q = `SELECT EXISTS (SELECT 1 FROM paths WHERE id = $1 AND deleted_at IS NULL
		       AND (org_id = $2 OR (is_system AND org_id IS NULL)))`
	}
	if err := tx.QueryRow(ctx, q, id, orgID).Scan(&ok); err != nil {
		return fmt.Errorf("assignments: check content: %w", err)
	}
	if !ok {
		return ErrNotFound
	}
	if kind != ContentCourse {
		return nil
	}
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM courses c0 `+servable.JoinSQL("c0.id")+` WHERE c0.id = $1 AND `+servable.WhereSQL+`)`,
		id).Scan(&ok); err != nil {
		return fmt.Errorf("assignments: check servable: %w", err)
	}
	if !ok {
		return ErrNotServable
	}
	return nil
}

func checkAssignee(ctx context.Context, tx pgx.Tx, orgID, kind, id string) error {
	var q string
	if kind == AssigneeUser {
		q = `SELECT EXISTS (SELECT 1 FROM org_members WHERE user_id = $1 AND org_id = $2 AND status = 'active')`
	} else {
		q = `SELECT EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $2 AND status = 'active')`
	}
	var ok bool
	if err := tx.QueryRow(ctx, q, id, orgID).Scan(&ok); err != nil {
		return fmt.Errorf("assignments: check assignee: %w", err)
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

// enrol enrols or subscribes the recipients of one assignee now.
func enrol(ctx context.Context, tx pgx.Tx, in CreateInput, assignee, actorID string) error {
	switch {
	case in.ContentType == ContentCourse && in.AssigneeType == AssigneeGroup:
		return groups.EnrollSubtreeInCourse(ctx, tx, assignee, in.ContentID, actorID)
	case in.ContentType == ContentPath && in.AssigneeType == AssigneeGroup:
		return groups.SubscribeSubtreeToPath(ctx, tx, assignee, in.ContentID)
	case in.ContentType == ContentCourse:
		if _, err := tx.Exec(ctx,
			`INSERT INTO enrollments (user_id, course_id, enrolled_by, release_id)
			 SELECT $1::uuid, $2::uuid, $3::uuid, `+servable.ReleaseIDSQL+`
			 FROM courses c0 `+servable.JoinSQL("c0.id")+`
			 WHERE c0.id = $2 AND `+servable.WhereSQL+`
			 ON CONFLICT (user_id, course_id) DO NOTHING`,
			assignee, in.ContentID, actorID); err != nil {
			return fmt.Errorf("assignments: enrol user: %w", err)
		}
	default:
		if _, err := tx.Exec(ctx,
			`INSERT INTO user_paths (user_id, path_id, role, started_on)
			 VALUES ($1, $2, 'subscriber', CURRENT_DATE) ON CONFLICT (user_id, path_id) DO NOTHING`,
			assignee, in.ContentID); err != nil {
			return fmt.Errorf("assignments: subscribe user: %w", err)
		}
	}
	return nil
}

// Update changes an assignment's due date and reminder. A nil due clears it. A
// due date that is not the stored one must be in the future.
func (s *Service) Update(ctx context.Context, orgID, id string, due *time.Time, remind int) error {
	if err := validateSchedule(nil, &remind, time.Now()); err != nil {
		return err
	}
	return s.tx(ctx, func(tx pgx.Tx) error {
		var cur *time.Time
		err := tx.QueryRow(ctx,
			`SELECT due_at FROM content_assignments
			 WHERE id = $1 AND org_id = $2 AND content_type IN ('course', 'path') FOR UPDATE`,
			id, orgID).Scan(&cur)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("assignments: load: %w", err)
		}
		if due != nil && (cur == nil || !cur.Equal(*due)) {
			if err := validateSchedule(due, nil, time.Now()); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx,
			`UPDATE content_assignments SET due_at = $3, remind_days_before = $4 WHERE id = $1 AND org_id = $2`,
			id, orgID, due, remind); err != nil {
			return fmt.Errorf("assignments: update: %w", err)
		}
		return nil
	})
}

// Delete removes an assignment. Recipients stay enrolled with their progress;
// only the requirement and its due date go away.
func (s *Service) Delete(ctx context.Context, orgID, id string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM content_assignments WHERE id = $1 AND org_id = $2 AND content_type IN ('course', 'path')`, id, orgID)
	if err != nil {
		return fmt.Errorf("assignments: delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("assignments: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("assignments: commit: %w", err)
	}
	return nil
}

// List returns one keyset page of the org's course and path assignments, newest
// first, each with its recipients' progress.
func (s *Service) List(ctx context.Context, orgID string, p pagination.Params) (pagination.Page[Assignment], error) {
	return s.listWhere(ctx, orgID, "", p)
}

// listWhere is List, narrowed to one assignment when id is not empty.
func (s *Service) listWhere(ctx context.Context, orgID, id string, p pagination.Params) (pagination.Page[Assignment], error) {
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[Assignment]{
		Select: `SELECT ca.id::text, ca.content_type, ca.content_id::text,
				COALESCE(c.title, pa.name, ''), ca.assignee_type, ca.assignee_id::text,
				COALESCE(g.name, u.name, ''), ca.due_at, ca.remind_days_before, ca.assigned_at
			FROM content_assignments ca
			LEFT JOIN courses c ON ca.content_type = 'course' AND c.id = ca.content_id
			LEFT JOIN paths pa ON ca.content_type = 'path' AND pa.id = ca.content_id
			LEFT JOIN groups g ON ca.assignee_type = 'group' AND g.id = ca.assignee_id
			LEFT JOIN users u ON ca.assignee_type = 'user' AND u.id = ca.assignee_id
			WHERE ca.org_id = $1 AND ca.content_type IN ('course', 'path') AND ($2 = '' OR ca.id::text = $2)`,
		Args:    []any{orgID, id},
		TimeCol: "ca.assigned_at",
		IDCol:   "ca.id",
		Scan: func(r pgx.Rows) (Assignment, error) {
			var a Assignment
			err := r.Scan(&a.ID, &a.ContentType, &a.ContentID, &a.ContentTitle, &a.AssigneeType, &a.AssigneeID,
				&a.AssigneeName, &a.DueAt, &a.RemindDaysBefore, &a.AssignedAt)
			return a, err
		},
		Key: func(a Assignment) (time.Time, string) { return a.AssignedAt, a.ID },
	})
	if err != nil {
		return pagination.Page[Assignment]{}, fmt.Errorf("assignments: list: %w", err)
	}
	if err := s.fillCounts(ctx, orgID, page.Items); err != nil {
		return pagination.Page[Assignment]{}, err
	}
	return page, nil
}

// fillCounts adds the recipients' progress totals to the listed assignments.
func (s *Service) fillCounts(ctx context.Context, orgID string, items []Assignment) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	at := make(map[string]int, len(items))
	for i, a := range items {
		ids[i], at[a.ID] = a.ID, i
	}
	rows, err := s.pool.Query(ctx,
		`WITH RECURSIVE `+recipientsCTE(`ca.org_id = $1 AND ca.id = ANY($2::uuid[])`)+`
		 SELECT assignment_id::text, count(*),
		        count(*) FILTER (WHERE state = 'completed'),
		        count(*) FILTER (WHERE state = 'in_progress'),
		        count(*) FILTER (WHERE state = 'not_started'),
		        count(*) FILTER (WHERE state <> 'completed' AND due_at IS NOT NULL AND due_at < now())
		 FROM prog GROUP BY assignment_id`, orgID, ids)
	if err != nil {
		return fmt.Errorf("assignments: counts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var n, done, going, idle, late int
		if err := rows.Scan(&id, &n, &done, &going, &idle, &late); err != nil {
			return fmt.Errorf("assignments: scan counts: %w", err)
		}
		a := &items[at[id]]
		a.Recipients, a.Completed, a.InProgress, a.NotStarted, a.Overdue = n, done, going, idle, late
	}
	return rows.Err()
}

// Options lists the org's groups, active members, courses and paths for the assign form.
func (s *Service) Options(ctx context.Context, orgID string) (Options, error) {
	o := Options{Groups: []Option{}, Members: []Option{}, Courses: []Option{}, Paths: []Option{}}
	for _, q := range []struct {
		sql string
		dst *[]Option
	}{
		{`SELECT id::text, name FROM groups WHERE org_id = $1 AND status = 'active' ORDER BY name LIMIT $2`, &o.Groups},
		{`SELECT u.id::text, u.name || ' (' || u.email::text || ')' FROM org_members om JOIN users u ON u.id = om.user_id
		  WHERE om.org_id = $1 AND om.status = 'active' ORDER BY u.name LIMIT $2`, &o.Members},
		{`SELECT id::text, title FROM courses WHERE org_id = $1 ORDER BY title LIMIT $2`, &o.Courses},
		{`SELECT id::text, name FROM paths WHERE deleted_at IS NULL AND (org_id = $1 OR (is_system AND org_id IS NULL))
		  ORDER BY name LIMIT $2`, &o.Paths},
	} {
		rows, err := s.pool.Query(ctx, q.sql, orgID, pickerMax)
		if err != nil {
			return Options{}, fmt.Errorf("assignments: options: %w", err)
		}
		for rows.Next() {
			var x Option
			if err := rows.Scan(&x.ID, &x.Label); err != nil {
				rows.Close()
				return Options{}, fmt.Errorf("assignments: scan option: %w", err)
			}
			*q.dst = append(*q.dst, x)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return Options{}, fmt.Errorf("assignments: options rows: %w", err)
		}
	}
	return o, nil
}
