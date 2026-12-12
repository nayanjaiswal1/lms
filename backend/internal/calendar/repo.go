package calendar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("calendar: not found")

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("calendar: begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("calendar.tx: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("calendar: commit tx: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

const eventColumns = `id, org_id, created_by, event_type, title, notes, meeting_url,
	starts_at, ends_at, all_day, visibility, group_id, course_id, entity_type, entity_id,
	recurrence_rule, recurrence_parent_id, excluded_occurrences, status, completed_at, priority, kind, company, round, created_at, updated_at`

func scanEvent(row rowScanner) (Event, error) {
	var e Event
	err := row.Scan(&e.ID, &e.OrgID, &e.CreatedBy, &e.EventType, &e.Title, &e.Notes, &e.MeetingURL,
		&e.StartsAt, &e.EndsAt, &e.AllDay, &e.Visibility, &e.GroupID, &e.CourseID, &e.EntityType, &e.EntityID,
		&e.RecurrenceRule, &e.RecurrenceParentID, &e.ExcludedOccurrences, &e.Status, &e.CompletedAt, &e.Priority, &e.Kind, &e.Company, &e.Round, &e.CreatedAt, &e.UpdatedAt)
	return e, err
}

func (r *Repo) CreateTx(ctx context.Context, tx pgx.Tx, e Event) (Event, error) {
	row := tx.QueryRow(ctx,
		`INSERT INTO calendar_events (org_id, created_by, event_type, title, notes, meeting_url,
		   starts_at, ends_at, all_day, visibility, group_id, course_id, entity_type, entity_id,
		   recurrence_rule, recurrence_parent_id, priority, kind, status, company, round)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		 RETURNING `+eventColumns,
		e.OrgID, e.CreatedBy, e.EventType, e.Title, e.Notes, e.MeetingURL,
		e.StartsAt, e.EndsAt, e.AllDay, e.Visibility, e.GroupID, e.CourseID, e.EntityType, e.EntityID,
		e.RecurrenceRule, e.RecurrenceParentID, e.Priority, e.Kind, e.Status, e.Company, e.Round)
	created, err := scanEvent(row)
	if err != nil {
		return Event{}, fmt.Errorf("calendar: create event: %w", err)
	}
	return created, nil
}

func (r *Repo) AddAttendeeTx(ctx context.Context, tx pgx.Tx, eventID, userID, role string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO calendar_event_attendees (event_id, user_id, role)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (event_id, user_id) DO UPDATE SET role = EXCLUDED.role`,
		eventID, userID, role)
	if err != nil {
		return fmt.Errorf("calendar: add attendee: %w", err)
	}
	return nil
}

func (r *Repo) GetByID(ctx context.Context, orgID, eventID string) (Event, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+eventColumns+` FROM calendar_events WHERE id = $1 AND org_id = $2`, eventID, orgID)
	e, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, fmt.Errorf("calendar: get event: %w", err)
	}
	return e, nil
}

func (r *Repo) GetEventUnscoped(ctx context.Context, eventID string) (Event, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+eventColumns+` FROM calendar_events WHERE id = $1`, eventID)
	e, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, fmt.Errorf("calendar: get event unscoped: %w", err)
	}
	return e, nil
}

const externalAttendeeSQL = `(EXISTS (SELECT 1 FROM calendar_event_attendees xa WHERE xa.event_id = ce.id AND xa.user_id = $%[1]d)
	AND NOT EXISTS (SELECT 1 FROM org_members xm WHERE xm.org_id = ce.org_id AND xm.user_id = $%[1]d AND xm.status = 'active'))`

func (r *Repo) GetForExternalAttendee(ctx context.Context, eventID, userID string) (Event, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+eventColumns+` FROM calendar_events ce WHERE ce.id = $1 AND `+fmt.Sprintf(externalAttendeeSQL, 2), eventID, userID)
	e, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, fmt.Errorf("calendar: get event for external attendee: %w", err)
	}
	return e, nil
}

func (r *Repo) GetAttendees(ctx context.Context, eventID string) ([]Attendee, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT cea.event_id, cea.user_id, cea.role, cea.rsvp_status, u.name, u.email
		 FROM calendar_event_attendees cea
		 JOIN users u ON u.id = cea.user_id
		 WHERE cea.event_id = $1
		 ORDER BY cea.role, u.name`, eventID)
	if err != nil {
		return nil, fmt.Errorf("calendar: list attendees: %w", err)
	}
	defer rows.Close()
	out := []Attendee{}
	for rows.Next() {
		var a Attendee
		if err := rows.Scan(&a.EventID, &a.UserID, &a.Role, &a.RSVPStatus, &a.Name, &a.Email); err != nil {
			return nil, fmt.Errorf("calendar: scan attendee: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repo) GetAttendeeRole(ctx context.Context, eventID, userID string) (role string, ok bool, err error) {
	err = r.pool.QueryRow(ctx,
		`SELECT role FROM calendar_event_attendees WHERE event_id = $1 AND user_id = $2`,
		eventID, userID,
	).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("calendar: get attendee role: %w", err)
	}
	return role, true, nil
}

func (r *Repo) Update(ctx context.Context, orgID string, e Event) (Event, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE calendar_events
		 SET title = $1, notes = $2, meeting_url = $3, starts_at = $4, ends_at = $5,
		     all_day = $6, visibility = $7, group_id = $8, course_id = $9,
		     entity_type = $10, entity_id = $11, recurrence_rule = $12, priority = $13,
		     kind = $14, status = $15, company = $16, round = $17, updated_at = now()
		 WHERE id = $18 AND org_id = $19
		 RETURNING `+eventColumns,
		e.Title, e.Notes, e.MeetingURL, e.StartsAt, e.EndsAt, e.AllDay, e.Visibility,
		e.GroupID, e.CourseID, e.EntityType, e.EntityID, e.RecurrenceRule, e.Priority,
		e.Kind, e.Status, e.Company, e.Round, e.ID, orgID)
	updated, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, fmt.Errorf("calendar: update event: %w", err)
	}
	return updated, nil
}

func (r *Repo) CreateDetachedTx(ctx context.Context, tx pgx.Tx, e Event) (Event, error) {
	row := tx.QueryRow(ctx,
		`INSERT INTO calendar_events (org_id, created_by, event_type, title, notes, meeting_url,
		   starts_at, ends_at, all_day, visibility, group_id, course_id, entity_type, entity_id,
		   recurrence_parent_id, priority, kind, status, company, round)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)
		 RETURNING `+eventColumns,
		e.OrgID, e.CreatedBy, e.EventType, e.Title, e.Notes, e.MeetingURL,
		e.StartsAt, e.EndsAt, e.AllDay, e.Visibility, e.GroupID, e.CourseID, e.EntityType, e.EntityID,
		e.RecurrenceParentID, e.Priority, e.Kind, e.Status, e.Company, e.Round)
	created, err := scanEvent(row)
	if err != nil {
		return Event{}, fmt.Errorf("calendar: create detached occurrence: %w", err)
	}
	return created, nil
}

func (r *Repo) AddExcludedOccurrenceTx(ctx context.Context, tx pgx.Tx, orgID, eventID string, occurrenceStart time.Time) error {
	tag, err := tx.Exec(ctx,
		`UPDATE calendar_events
		 SET excluded_occurrences = array_append(excluded_occurrences, $1), updated_at = now()
		 WHERE id = $2 AND org_id = $3`,
		occurrenceStart, eventID, orgID)
	if err != nil {
		return fmt.Errorf("calendar: exclude occurrence: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) Cancel(ctx context.Context, orgID, eventID string) (Event, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE calendar_events SET status = $1, updated_at = now()
		 WHERE id = $2 AND org_id = $3
		 RETURNING `+eventColumns,
		EventStatusCancelled, eventID, orgID)
	e, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, fmt.Errorf("calendar: cancel event: %w", err)
	}
	return e, nil
}

func (r *Repo) Restore(ctx context.Context, orgID, eventID string) (Event, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE calendar_events SET status = $1, updated_at = now()
		 WHERE id = $2 AND org_id = $3 AND status = $4
		 RETURNING `+eventColumns,
		EventStatusScheduled, eventID, orgID, EventStatusCancelled)
	e, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, fmt.Errorf("calendar: restore event: %w", err)
	}
	return e, nil
}

func (r *Repo) UpdateRSVP(ctx context.Context, eventID, userID, status string) (Attendee, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE calendar_event_attendees SET rsvp_status = $1
		 WHERE event_id = $2 AND user_id = $3
		 RETURNING event_id, user_id, role, rsvp_status`,
		status, eventID, userID)
	var a Attendee
	err := row.Scan(&a.EventID, &a.UserID, &a.Role, &a.RSVPStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Attendee{}, ErrNotFound
		}
		return Attendee{}, fmt.Errorf("calendar: update rsvp: %w", err)
	}
	return a, nil
}

func (r *Repo) CanAccessEvent(ctx context.Context, orgID, eventID, userID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM calendar_events ce
		   WHERE ce.id = $1 AND ce.org_id = $2
		     AND (
		       EXISTS(SELECT 1 FROM calendar_event_attendees WHERE event_id = ce.id AND user_id = $3)
		       OR ce.visibility = 'public'
		       OR (ce.group_id IS NOT NULL AND ce.group_id IN (SELECT group_id FROM group_members WHERE user_id = $3))
		       OR (ce.course_id IS NOT NULL AND ce.course_id IN (SELECT course_id FROM enrollments WHERE user_id = $3))
		     )
		 )`, eventID, orgID, userID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("calendar: check event access: %w", err)
	}
	return ok, nil
}

func (r *Repo) UpdateNotes(ctx context.Context, orgID, eventID string, notes *string) (Event, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE calendar_events SET notes = $1, updated_at = now()
		 WHERE id = $2 AND org_id = $3
		 RETURNING `+eventColumns,
		notes, eventID, orgID)
	e, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, fmt.Errorf("calendar: update notes: %w", err)
	}
	return e, nil
}

func (r *Repo) SetCompleted(ctx context.Context, orgID, eventID string, completed bool) (Event, error) {
	var completedAt *time.Time
	if completed {
		now := time.Now()
		completedAt = &now
	}
	row := r.pool.QueryRow(ctx,
		`UPDATE calendar_events SET completed_at = $1, updated_at = now()
		 WHERE id = $2 AND org_id = $3
		 RETURNING `+eventColumns,
		completedAt, eventID, orgID)
	e, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, fmt.Errorf("calendar: set completed: %w", err)
	}
	return e, nil
}

type AttendeeIDRole struct {
	UserID string
	Role   string
}

func (r *Repo) ListAttendeeUserIDsTx(ctx context.Context, tx pgx.Tx, eventID string) ([]AttendeeIDRole, error) {
	rows, err := tx.Query(ctx, `SELECT user_id, role FROM calendar_event_attendees WHERE event_id = $1`, eventID)
	if err != nil {
		return nil, fmt.Errorf("calendar: list attendee ids: %w", err)
	}
	defer rows.Close()
	var out []AttendeeIDRole
	for rows.Next() {
		var u AttendeeIDRole
		if err := rows.Scan(&u.UserID, &u.Role); err != nil {
			return nil, fmt.Errorf("calendar: scan attendee id: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *Repo) ListRange(ctx context.Context, orgID, userID string, from, to time.Time) ([]Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+eventColumns+`
		 FROM calendar_events ce
		 WHERE ce.status <> 'cancelled'
		   AND (
		     (ce.recurrence_rule IS NULL AND ce.starts_at <= $3 AND COALESCE(ce.ends_at, ce.starts_at) >= $2)
		     OR (ce.recurrence_rule IS NOT NULL AND ce.starts_at <= $3)
		   )
		   AND (
		     (ce.org_id = $1 AND (
		       EXISTS (SELECT 1 FROM calendar_event_attendees cea WHERE cea.event_id = ce.id AND cea.user_id = $4)
		       OR (ce.group_id IS NOT NULL AND ce.group_id IN (SELECT group_id FROM group_members WHERE user_id = $4))
		       OR (ce.course_id IS NOT NULL AND ce.course_id IN (SELECT course_id FROM enrollments WHERE user_id = $4))
		       OR ce.visibility = 'public'
		     ))
		     OR `+fmt.Sprintf(externalAttendeeSQL, 4)+`
		   )`,
		orgID, from, to, userID)
	if err != nil {
		return nil, fmt.Errorf("calendar: list range: %w", err)
	}
	var bases []Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("calendar: scan event: %w", err)
		}
		bases = append(bases, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("calendar: list range rows: %w", err)
	}
	rows.Close()

	out := []Event{}
	for _, e := range bases {
		if e.RecurrenceRule == nil || *e.RecurrenceRule == "" {
			out = append(out, e)
			continue
		}
		occurrences, err := ExpandOccurrences(e, from, to)
		if err != nil {
			return nil, fmt.Errorf("calendar: expand occurrences for event %s: %w", e.ID, err)
		}
		out = append(out, occurrences...)
	}

	virtual, err := r.listVirtualAssessmentEvents(ctx, orgID, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("calendar.ListRange: %w", err)
	}
	out = append(out, virtual...)

	groupEvents, err := r.listVirtualGroupEvents(ctx, orgID, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("calendar.ListRange: %w", err)
	}
	out = append(out, groupEvents...)

	courseEvents, err := r.listVirtualCourseEvents(ctx, orgID, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("calendar.ListRange: %w", err)
	}
	out = append(out, courseEvents...)

	lessonEvents, err := r.listVirtualLessonEvents(ctx, orgID, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("calendar.ListRange: %w", err)
	}
	out = append(out, lessonEvents...)

	return out, nil
}

func (r *Repo) listVirtualAssessmentEvents(ctx context.Context, orgID, userID string, from, to time.Time) ([]Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT a.id, a.title, a.starts_at, a.ends_at
		 FROM assessments a
		 WHERE a.org_id = $1
		   AND a.starts_at IS NOT NULL
		   AND a.starts_at <= $3 AND COALESCE(a.ends_at, a.starts_at) >= $2
		   AND (
		     EXISTS (
		       SELECT 1 FROM content_assignments ca
		       WHERE ca.content_type = 'assessment' AND ca.content_id = a.id
		         AND (
		           (ca.assignee_type = 'user' AND ca.assignee_id = $4)
		           OR (ca.assignee_type = 'group' AND ca.assignee_id IN (
		                 SELECT group_id FROM group_members WHERE user_id = $4))
		         )
		     )
		     OR EXISTS (
		       SELECT 1 FROM course_modules cm
		       JOIN enrollments e ON e.course_id = cm.course_id
		       WHERE cm.assessment_id = a.id AND e.user_id = $4
		     )
		   )`,
		orgID, from, to, userID)
	if err != nil {
		return nil, fmt.Errorf("calendar: list virtual assessment events: %w", err)
	}
	defer rows.Close()

	out := []Event{}
	for rows.Next() {
		var e Event
		var endsAt *time.Time
		if err := rows.Scan(&e.ID, &e.Title, &e.StartsAt, &endsAt); err != nil {
			return nil, fmt.Errorf("calendar: scan virtual assessment event: %w", err)
		}
		e.OrgID = orgID
		e.EventType = EventTypeAssessment
		e.EndsAt = endsAt
		e.Visibility = VisibilityPrivate
		e.Status = EventStatusScheduled
		e.IsVirtual = true
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) listVirtualGroupEvents(ctx context.Context, orgID, userID string, from, to time.Time) ([]Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT g.id, g.name, g.starts_at, g.ends_at
		 FROM groups g
		 WHERE g.org_id = $1
		   AND g.starts_at IS NOT NULL
		   AND g.starts_at <= $3 AND COALESCE(g.ends_at, g.starts_at) >= $2
		   AND EXISTS (SELECT 1 FROM group_members gm WHERE gm.group_id = g.id AND gm.user_id = $4)`,
		orgID, from, to, userID)
	if err != nil {
		return nil, fmt.Errorf("calendar: list virtual group events: %w", err)
	}
	defer rows.Close()

	out := []Event{}
	for rows.Next() {
		var e Event
		var endsAt *time.Time
		if err := rows.Scan(&e.ID, &e.Title, &e.StartsAt, &endsAt); err != nil {
			return nil, fmt.Errorf("calendar: scan virtual group event: %w", err)
		}
		e.OrgID = orgID
		e.EventType = EventTypeGroup
		e.EndsAt = endsAt
		e.Visibility = VisibilityPrivate
		e.Status = EventStatusScheduled
		e.IsVirtual = true
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) listVirtualCourseEvents(ctx context.Context, orgID, userID string, from, to time.Time) ([]Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT c.id, c.title, c.starts_at, c.ends_at
		 FROM courses c
		 JOIN enrollments e ON e.course_id = c.id
		 WHERE c.org_id = $1
		   AND e.user_id = $4
		   AND c.starts_at IS NOT NULL
		   AND c.starts_at <= $3 AND COALESCE(c.ends_at, c.starts_at) >= $2`,
		orgID, from, to, userID)
	if err != nil {
		return nil, fmt.Errorf("calendar: list virtual course events: %w", err)
	}
	defer rows.Close()

	out := []Event{}
	for rows.Next() {
		var e Event
		var endsAt *time.Time
		if err := rows.Scan(&e.ID, &e.Title, &e.StartsAt, &endsAt); err != nil {
			return nil, fmt.Errorf("calendar: scan virtual course event: %w", err)
		}
		e.OrgID = orgID
		e.EventType = EventTypeCourse
		e.EndsAt = endsAt
		e.Visibility = VisibilityPrivate
		e.Status = EventStatusScheduled
		e.IsVirtual = true
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) listVirtualLessonEvents(ctx context.Context, orgID, userID string, from, to time.Time) ([]Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT cm.id, cm.title, cm.starts_at, cm.ends_at
		 FROM course_modules cm
		 JOIN courses c ON c.id = cm.course_id
		 JOIN enrollments e ON e.course_id = cm.course_id
		 WHERE c.org_id = $1
		   AND e.user_id = $4
		   AND cm.deleted_at IS NULL
		   AND cm.starts_at IS NOT NULL
		   AND cm.starts_at <= $3 AND COALESCE(cm.ends_at, cm.starts_at) >= $2`,
		orgID, from, to, userID)
	if err != nil {
		return nil, fmt.Errorf("calendar: list virtual lesson events: %w", err)
	}
	defer rows.Close()

	out := []Event{}
	for rows.Next() {
		var e Event
		var endsAt *time.Time
		if err := rows.Scan(&e.ID, &e.Title, &e.StartsAt, &endsAt); err != nil {
			return nil, fmt.Errorf("calendar: scan virtual lesson event: %w", err)
		}
		e.OrgID = orgID
		e.EventType = EventTypeLesson
		e.EndsAt = endsAt
		e.Visibility = VisibilityPrivate
		e.Status = EventStatusScheduled
		e.IsVirtual = true
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) ListDueForReminder(ctx context.Context, from, to time.Time) ([]Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+eventColumns+`
		 FROM calendar_events
		 WHERE status = 'scheduled'
		   AND (
		     (recurrence_rule IS NULL AND starts_at >= $1 AND starts_at <= $2)
		     OR (recurrence_rule IS NOT NULL AND starts_at <= $2)
		   )`,
		from, to)
	if err != nil {
		return nil, fmt.Errorf("calendar: list due for reminder: %w", err)
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("calendar: scan due event: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) GetFeedTokenHash(ctx context.Context, userID, orgID string) (string, bool, error) {
	var hash string
	err := r.pool.QueryRow(ctx,
		`SELECT token_hash FROM auth_tokens WHERE purpose = 'calendar_feed' AND user_id = $1 AND org_id = $2`,
		userID, orgID,
	).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("calendar: get feed token: %w", err)
	}
	return hash, true, nil
}

const feedTokenTTL = 365 * 24 * time.Hour

func (r *Repo) UpsertFeedTokenHash(ctx context.Context, userID, orgID, tokenHash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("calendar: begin feed token tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if _, err := tx.Exec(ctx,
		`DELETE FROM auth_tokens WHERE purpose = 'calendar_feed' AND user_id = $1 AND org_id = $2`,
		userID, orgID); err != nil {
		return fmt.Errorf("calendar: revoke old feed token: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, user_id, org_id, payload, expires_at)
		 VALUES ('calendar_feed', $1, $2, $3, '{}'::jsonb, now() + make_interval(secs => $4))`,
		tokenHash, userID, orgID, feedTokenTTL.Seconds()); err != nil {
		return fmt.Errorf("calendar: insert feed token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("calendar: commit feed token: %w", err)
	}
	return nil
}

func (r *Repo) ResolveFeedTokenHash(ctx context.Context, tokenHash string) (userID, orgID string, err error) {
	err = r.pool.QueryRow(ctx,
		`SELECT t.user_id, t.org_id
		 FROM auth_tokens t
		 JOIN users u ON u.id = t.user_id AND u.status = 'active'
		 JOIN org_members om ON om.org_id = t.org_id AND om.user_id = t.user_id AND om.status = 'active'
		 JOIN organizations o ON o.id = t.org_id AND o.status = 'active'
		 WHERE t.purpose = 'calendar_feed' AND t.token_hash = $1 AND t.expires_at > now()`,
		tokenHash,
	).Scan(&userID, &orgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", fmt.Errorf("calendar: resolve feed token: %w", err)
	}
	return userID, orgID, nil
}

func (r *Repo) CreateInvite(ctx context.Context, inv EventInvite) (EventInvite, error) {
	var attendeeID string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO calendar_event_attendees (event_id, email, role, rsvp_status)
		 VALUES ($1, $2, $3, 'pending')
		 RETURNING id`,
		inv.EventID, inv.Email, inv.Role).Scan(&attendeeID)
	if err != nil {
		return EventInvite{}, fmt.Errorf("calendar: create attendee: %w", err)
	}

	if inv.TokenHash != "" {
		payload, _ := json.Marshal(map[string]interface{}{
			"event_id": inv.EventID,
			"email":    inv.Email,
			"role":     inv.Role,
		})
		_, err := r.pool.Exec(ctx,
			`INSERT INTO auth_tokens (purpose, token_hash, payload, expires_at)
			 VALUES ('calendar_invite', $1, $2, $3)`,
			inv.TokenHash, payload, inv.ExpiresAt)
		if err != nil {
			return EventInvite{}, fmt.Errorf("calendar: create invite token: %w", err)
		}
	}

	inv.ID = attendeeID
	inv.AcceptedAt = nil
	inv.CreatedAt = time.Now()
	return inv, nil
}

func (r *Repo) ListPendingInvitesByEvent(ctx context.Context, eventID string) ([]EventInvite, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT cea.id, cea.event_id, cea.email, cea.role, cea.created_at,
		        COALESCE(at.token_hash, ''), COALESCE(at.expires_at, now())
		 FROM calendar_event_attendees cea
		 LEFT JOIN auth_tokens at ON at.purpose = 'calendar_invite'
		   AND (at.payload->>'event_id')::uuid = cea.event_id
		   AND (at.payload->>'email') = cea.email
		 WHERE cea.event_id = $1 AND cea.rsvp_status = 'pending' AND cea.email IS NOT NULL
		 ORDER BY cea.created_at DESC`,
		eventID)
	if err != nil {
		return nil, fmt.Errorf("calendar: list pending invites: %w", err)
	}
	defer rows.Close()

	invites := make([]EventInvite, 0)
	for rows.Next() {
		var inv EventInvite
		var tokenHash string
		var expiresAt time.Time
		if err := rows.Scan(&inv.ID, &inv.EventID, &inv.Email, &inv.Role, &inv.CreatedAt, &tokenHash, &expiresAt); err != nil {
			return nil, fmt.Errorf("calendar: scan pending invite: %w", err)
		}
		inv.TokenHash = tokenHash
		inv.ExpiresAt = expiresAt
		invites = append(invites, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("calendar: list pending invites: %w", err)
	}
	return invites, nil
}

func (r *Repo) SetInviteTokenHash(ctx context.Context, inviteID, tokenHash string) (EventInvite, error) {
	var inv EventInvite
	err := r.pool.QueryRow(ctx,
		`SELECT id, event_id, email, role, created_at FROM calendar_event_attendees WHERE id = $1`,
		inviteID).Scan(&inv.ID, &inv.EventID, &inv.Email, &inv.Role, &inv.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return EventInvite{}, ErrNotFound
		}
		return EventInvite{}, fmt.Errorf("calendar: get attendee: %w", err)
	}

	payload, err := json.Marshal(map[string]interface{}{
		"event_id": inv.EventID,
		"email":    inv.Email,
		"role":     inv.Role,
	})
	if err != nil {
		return EventInvite{}, fmt.Errorf("calendar: marshal invite payload: %w", err)
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, payload, expires_at)
		 VALUES ('calendar_invite', $1, $2, now() + interval '7 days')
		 ON CONFLICT (token_hash) DO NOTHING`,
		tokenHash, payload)
	if err != nil {
		return EventInvite{}, fmt.Errorf("calendar: set token hash: %w", err)
	}

	inv.TokenHash = tokenHash
	inv.ExpiresAt = time.Now().AddDate(0, 0, 7)
	return inv, nil
}

func (r *Repo) GetInviteByTokenHash(ctx context.Context, tokenHash string) (EventInvite, error) {
	var inv EventInvite
	var payload json.RawMessage
	var expiresAt time.Time

	err := r.pool.QueryRow(ctx,
		`SELECT payload, expires_at, consumed_at FROM auth_tokens
		 WHERE purpose = 'calendar_invite' AND token_hash = $1`,
		tokenHash).Scan(&payload, &expiresAt, &inv.AcceptedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return EventInvite{}, ErrNotFound
		}
		return EventInvite{}, fmt.Errorf("calendar: get invite token: %w", err)
	}

	var data struct {
		EventID string `json:"event_id"`
		Email   string `json:"email"`
		Role    string `json:"role"`
	}
	if err := json.Unmarshal(payload, &data); err != nil {
		return EventInvite{}, fmt.Errorf("calendar: decode invite payload: %w", err)
	}
	inv.EventID = data.EventID
	inv.Email = data.Email
	inv.Role = data.Role
	inv.TokenHash = tokenHash
	inv.ExpiresAt = expiresAt

	return inv, nil
}

func (r *Repo) ConsumeInviteTokenTx(ctx context.Context, tx pgx.Tx, tokenHash string) error {
	tag, err := tx.Exec(ctx,
		`UPDATE auth_tokens SET consumed_at = now()
		 WHERE purpose = 'calendar_invite' AND token_hash = $1 AND consumed_at IS NULL AND expires_at > now()`, tokenHash)
	if err != nil {
		return fmt.Errorf("calendar: consume invite token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: invite already accepted or expired", ErrInvalid)
	}
	return nil
}

func (r *Repo) DeleteInvite(ctx context.Context, inviteID, tokenHash string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM auth_tokens WHERE purpose = 'calendar_invite' AND token_hash = $1`, tokenHash); err != nil {
			return fmt.Errorf("calendar: delete invite token: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM calendar_event_attendees WHERE id = $1 AND rsvp_status = 'pending' AND user_id IS NULL`, inviteID); err != nil {
			return fmt.Errorf("calendar: delete invite attendee: %w", err)
		}
		return nil
	})
}

func (r *Repo) AcceptInviteTx(ctx context.Context, tx pgx.Tx, inviteID string) error {
	var email string
	var eventID string
	err := tx.QueryRow(ctx,
		`SELECT email, event_id FROM calendar_event_attendees WHERE id = $1`,
		inviteID).Scan(&email, &eventID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("calendar: get attendee: %w", err)
	}

	tag, err := tx.Exec(ctx,
		`UPDATE calendar_event_attendees SET rsvp_status = 'accepted' WHERE id = $1`,
		inviteID)
	if err != nil {
		return fmt.Errorf("calendar: accept attendee: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	if _, err := tx.Exec(ctx,
		`UPDATE auth_tokens SET consumed_at = now()
		 WHERE purpose = 'calendar_invite' AND (payload->>'event_id')::uuid = $1
		   AND (payload->>'email') = $2`,
		eventID, email); err != nil {
		return fmt.Errorf("calendar: consume invite token: %w", err)
	}

	return nil
}
