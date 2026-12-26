package sessions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const sessionColumns = `
	s.id, s.org_id, s.mentor_id, s.student_id, s.group_id, s.title, s.agenda,
	s.starts_at, s.ends_at, s.status, s.booked_by, s.meeting_url, s.calendar_event_id,
	s.meeting_provider, s.link_status, s.link_error,
	s.cancelled_by, s.cancelled_at, s.cancel_reason, s.completed_at, s.created_at, s.updated_at,
	mu.name, su.name, g.name`

const sessionJoins = `
	FROM mentor_sessions s
	JOIN users mu ON mu.id = s.mentor_id
	LEFT JOIN users su ON su.id = s.student_id
	LEFT JOIN groups g ON g.id = s.group_id`

const visibilityPredicate = `(
	s.mentor_id = $2
	OR s.student_id = $2
	OR (s.group_id IS NOT NULL AND EXISTS (
	      SELECT 1 FROM group_members gm WHERE gm.group_id = s.group_id AND gm.user_id = $2))
)`

const resyncLink = `
	link_next_at = CASE WHEN meeting_provider IS NOT NULL THEN now() END,
	link_attempts = 0, link_error = '',
	link_status = CASE WHEN link_status = 'failed' THEN 'pending' ELSE link_status END`

func (r *Repo) RetryLink(ctx context.Context, orgID, sessionID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE mentor_sessions SET`+resyncLink+`
		  WHERE id = $1 AND org_id = $2 AND status = 'scheduled' AND link_status = 'failed'`,
		sessionID, orgID,
	)
	if err != nil {
		return fmt.Errorf("sessions: retry meeting link: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: this session has no failed meeting link", ErrInvalid)
	}
	return nil
}

func scanSession(row pgx.Row) (Session, error) {
	var s Session
	err := row.Scan(&s.ID, &s.OrgID, &s.MentorID, &s.StudentID, &s.GroupID, &s.Title, &s.Agenda,
		&s.StartsAt, &s.EndsAt, &s.Status, &s.BookedBy, &s.MeetingURL, &s.CalendarEventID,
		&s.MeetingProvider, &s.LinkStatus, &s.LinkError,
		&s.CancelledBy, &s.CancelledAt, &s.CancelReason, &s.CompletedAt, &s.CreatedAt, &s.UpdatedAt,
		&s.MentorName, &s.StudentName, &s.GroupName)
	return s, err
}

func (r *Repo) CreateSessionTx(ctx context.Context, tx pgx.Tx, s Session) (Session, error) {
	err := tx.QueryRow(ctx,
		`INSERT INTO mentor_sessions
		   (org_id, mentor_id, student_id, group_id, title, agenda, starts_at, ends_at, booked_by, meeting_url)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING id, status, created_at, updated_at`,
		s.OrgID, s.MentorID, s.StudentID, s.GroupID, s.Title, s.Agenda,
		s.StartsAt, s.EndsAt, s.BookedBy, s.MeetingURL,
	).Scan(&s.ID, &s.Status, &s.CreatedAt, &s.UpdatedAt)
	if exclusionViolation(err) {
		return Session{}, ErrSlotTaken
	}
	if err != nil {
		return Session{}, fmt.Errorf("sessions: create session: %w", err)
	}
	return s, nil
}

func (r *Repo) SetCalendarEventIDTx(ctx context.Context, tx pgx.Tx, sessionID, eventID string) error {
	if _, err := tx.Exec(ctx,
		`UPDATE mentor_sessions SET calendar_event_id = $2, updated_at = now() WHERE id = $1`,
		sessionID, eventID,
	); err != nil {
		return fmt.Errorf("sessions: set calendar event id: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE calendar_events e SET meeting_url = s.meeting_url FROM mentor_sessions s
		  WHERE s.id = $1 AND e.id = $2 AND s.meeting_url IS NOT NULL AND e.meeting_url IS DISTINCT FROM s.meeting_url`,
		sessionID, eventID,
	); err != nil {
		return fmt.Errorf("sessions: copy meeting link: %w", err)
	}
	return nil
}

func (r *Repo) GetSession(ctx context.Context, orgID, sessionID, callerID string) (Session, error) {
	s, err := scanSession(r.pool.QueryRow(ctx,
		`SELECT`+sessionColumns+sessionJoins+`
		  WHERE s.org_id = $1 AND s.id = $3 AND `+visibilityPredicate,
		orgID, callerID, sessionID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("sessions: get session: %w", err)
	}
	return s, nil
}

func (r *Repo) getSessionUnscoped(ctx context.Context, tx pgx.Tx, orgID, sessionID string) (Session, error) {
	s, err := scanSession(tx.QueryRow(ctx,
		`SELECT`+sessionColumns+sessionJoins+`
		  WHERE s.org_id = $1 AND s.id = $2
		  FOR UPDATE OF s`,
		orgID, sessionID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("sessions: get session: %w", err)
	}
	return s, nil
}

const (
	ScopeUpcoming = "upcoming"
	ScopePast     = "past"
	ScopeAll      = "all"
)

func (r *Repo) ListSessions(ctx context.Context, orgID, callerID, scope string, limit int) ([]Session, error) {
	where := ``
	order := `ORDER BY s.starts_at DESC`
	switch scope {
	case ScopeUpcoming:
		where = ` AND s.status = 'scheduled' AND s.ends_at >= now()`
		order = `ORDER BY s.starts_at ASC`
	case ScopePast:
		where = ` AND (s.status <> 'scheduled' OR s.ends_at < now())`
	}

	rows, err := r.pool.Query(ctx,
		`SELECT`+sessionColumns+sessionJoins+`
		  WHERE s.org_id = $1 AND `+visibilityPredicate+where+`
		  `+order+` LIMIT $3`,
		orgID, callerID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("sessions: list sessions: %w", err)
	}
	defer rows.Close()

	out := []Session{}
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, fmt.Errorf("sessions: scan session: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repo) CountUpcomingForStudent(ctx context.Context, tx pgx.Tx, orgID, studentID string) (int, error) {
	var n int
	err := tx.QueryRow(ctx,
		`SELECT count(*) FROM mentor_sessions
		  WHERE org_id = $1 AND student_id = $2 AND status = 'scheduled' AND ends_at >= now()`,
		orgID, studentID,
	).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("sessions: count upcoming: %w", err)
	}
	return n, nil
}

func (r *Repo) CancelSessionTx(ctx context.Context, tx pgx.Tx, sessionID, cancelledBy string, reason *string) (bool, error) {
	tag, err := tx.Exec(ctx,
		`UPDATE mentor_sessions
		    SET status = 'cancelled', cancelled_by = $2, cancelled_at = now(),
		        cancel_reason = $3, updated_at = now(),`+resyncLink+`
		  WHERE id = $1 AND status = 'scheduled'`,
		sessionID, cancelledBy, reason,
	)
	if err != nil {
		return false, fmt.Errorf("sessions: cancel session: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repo) SetOutcome(ctx context.Context, orgID, sessionID, status string) (Session, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`UPDATE mentor_sessions
		    SET status = $3, completed_at = now(), updated_at = now()
		  WHERE id = $1 AND org_id = $2 AND status = 'scheduled'
		  RETURNING id`,
		sessionID, orgID, status,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("sessions: set outcome: %w", err)
	}
	s, err := scanSession(r.pool.QueryRow(ctx,
		`SELECT`+sessionColumns+sessionJoins+` WHERE s.id = $1`, id,
	))
	if err != nil {
		return Session{}, fmt.Errorf("sessions: reload session: %w", err)
	}
	return s, nil
}

func (r *Repo) Reschedule(ctx context.Context, orgID, sessionID string, startsAt, endsAt time.Time) (Session, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`UPDATE mentor_sessions
		    SET starts_at = $3, ends_at = $4, updated_at = now(),`+resyncLink+`
		  WHERE id = $1 AND org_id = $2 AND status = 'scheduled'
		  RETURNING id`,
		sessionID, orgID, startsAt, endsAt,
	).Scan(&id)
	if exclusionViolation(err) {
		return Session{}, ErrSlotTaken
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("sessions: reschedule: %w", err)
	}
	s, err := scanSession(r.pool.QueryRow(ctx,
		`SELECT`+sessionColumns+sessionJoins+` WHERE s.id = $1`, id,
	))
	if err != nil {
		return Session{}, fmt.Errorf("sessions: reload session: %w", err)
	}
	return s, nil
}

func (r *Repo) UpsertFeedback(ctx context.Context, f Feedback) (Feedback, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO feedback (org_id, subject_type, subject_id, user_id, kind, rating, comment)
		 SELECT s.org_id, $1, s.id, $3, $4, $5, $6 FROM mentor_sessions s WHERE s.id = $2
		 ON CONFLICT (kind, subject_type, subject_id, user_id) DO UPDATE
		   SET rating = EXCLUDED.rating, comment = EXCLUDED.comment, updated_at = now()
		 RETURNING id, created_at, updated_at`,
		"mentor_session", f.SessionID, f.AuthorID, "rating", f.Rating, f.Comment,
	).Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return Feedback{}, fmt.Errorf("sessions: upsert feedback: %w", err)
	}
	return f, nil
}

func (r *Repo) ListFeedback(ctx context.Context, sessionID string) ([]Feedback, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT f.id, f.subject_id, f.user_id, f.rating, f.comment,
		        u.name, f.created_at, f.updated_at, s.mentor_id, s.student_id
		   FROM feedback f
		   JOIN users u ON u.id = f.user_id
		   JOIN mentor_sessions s ON s.id = f.subject_id
		  WHERE f.subject_type = $1 AND f.subject_id = $2
		  ORDER BY f.created_at`,
		"mentor_session", sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("sessions: list feedback: %w", err)
	}
	defer rows.Close()

	out := []Feedback{}
	for rows.Next() {
		var f Feedback
		var mentorID, studentID *string
		if err := rows.Scan(&f.ID, &f.SessionID, &f.AuthorID, &f.Rating,
			&f.Comment, &f.AuthorName, &f.CreatedAt, &f.UpdatedAt, &mentorID, &studentID); err != nil {
			return nil, fmt.Errorf("sessions: scan feedback: %w", err)
		}

		if mentorID != nil && f.AuthorID == *mentorID {
			f.AuthorRole = RoleMentor
		} else if studentID != nil && f.AuthorID == *studentID {
			f.AuthorRole = RoleStudent
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *Repo) UpsertNotes(ctx context.Context, n Notes) (Notes, error) {
	err := r.pool.QueryRow(ctx,
		`UPDATE mentor_sessions
		 SET notes = $2, notes_visible_to_student = $3, updated_at = now()
		 WHERE id = $1
		 RETURNING updated_at`,
		n.SessionID, n.Body, n.VisibleToStudent,
	).Scan(&n.UpdatedAt)
	if err != nil {
		return Notes{}, fmt.Errorf("sessions: upsert notes: %w", err)
	}
	return n, nil
}

func (r *Repo) GetNotes(ctx context.Context, sessionID string, includePrivate bool) (*Notes, error) {
	var n Notes
	err := r.pool.QueryRow(ctx,
		`SELECT id, mentor_id, notes, notes_visible_to_student, updated_at
		   FROM mentor_sessions
		  WHERE id = $1 AND notes IS NOT NULL AND ($2 OR notes_visible_to_student)`,
		sessionID, includePrivate,
	).Scan(&n.SessionID, &n.MentorID, &n.Body, &n.VisibleToStudent, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sessions: get notes: %w", err)
	}
	return &n, nil
}

func (r *Repo) MenteeProgress(ctx context.Context, orgID, mentorID, studentID string) (MenteeProgress, error) {
	p := MenteeProgress{StudentID: studentID}

	err := r.pool.QueryRow(ctx,
		`SELECT u.name,
		        count(s.id),
		        count(s.id) FILTER (WHERE s.status = 'completed'),
		        count(s.id) FILTER (WHERE s.status = 'cancelled'),
		        count(s.id) FILTER (WHERE s.status = 'no_show'),
		        min(s.starts_at), max(s.starts_at),
		        (SELECT avg(f.rating)
		           FROM feedback f
		           JOIN mentor_sessions fs ON fs.id = f.subject_id
		          WHERE f.subject_type = 'mentor_session'
		            AND fs.org_id = $1 AND fs.mentor_id = $2 AND fs.student_id = $3
		            AND f.user_id = $3)
		   FROM users u
		   JOIN org_members om ON om.user_id = u.id AND om.org_id = $1 AND om.status = 'active'
		   LEFT JOIN mentor_sessions s
		          ON s.student_id = u.id AND s.mentor_id = $2 AND s.org_id = $1
		  WHERE u.id = $3
		  GROUP BY u.name`,
		orgID, mentorID, studentID,
	).Scan(&p.StudentName, &p.TotalSessions, &p.CompletedCount, &p.CancelledCount,
		&p.NoShowCount, &p.FirstSessionAt, &p.LastSessionAt, &p.AvgRatingGiven)
	if errors.Is(err, pgx.ErrNoRows) {
		return MenteeProgress{}, ErrNotFound
	}
	if err != nil {
		return MenteeProgress{}, fmt.Errorf("sessions: mentee progress: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT`+sessionColumns+sessionJoins+`
		  WHERE s.org_id = $1 AND s.mentor_id = $2 AND s.student_id = $3
		  ORDER BY s.starts_at DESC`,
		orgID, mentorID, studentID,
	)
	if err != nil {
		return MenteeProgress{}, fmt.Errorf("sessions: mentee sessions: %w", err)
	}
	defer rows.Close()

	p.Sessions = []Session{}
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return MenteeProgress{}, fmt.Errorf("sessions: scan mentee session: %w", err)
		}
		p.Sessions = append(p.Sessions, s)
		if s.Status == StatusScheduled && s.EndsAt.After(time.Now()) {
			next := s
			p.UpcomingSession = &next
		}
	}
	return p, rows.Err()
}

func (r *Repo) ListGroupMemberIDs(ctx context.Context, orgID, groupID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT gm.user_id
		   FROM group_members gm
		   JOIN groups g ON g.id = gm.group_id
		  WHERE gm.group_id = $1 AND g.org_id = $2`,
		groupID, orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("sessions: list group members: %w", err)
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("sessions: scan group member: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

const hostSQL = `(om.role = 'mentor' OR (om.role IN ('owner', 'admin', 'instructor') AND o.org_type = 'tutor'))`

func (r *Repo) ListHosts(ctx context.Context, orgID string) ([]Host, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT u.id::text, u.name
		   FROM org_members om
		   JOIN organizations o ON o.id = om.org_id
		   JOIN users u ON u.id = om.user_id
		  WHERE om.org_id = $1 AND om.status = 'active' AND `+hostSQL+`
		    AND (EXISTS (SELECT 1 FROM mentor_availability_rules r WHERE r.org_id = om.org_id AND r.mentor_id = om.user_id AND r.active)
		      OR EXISTS (SELECT 1 FROM mentor_availability_exceptions e
		                  WHERE e.org_id = om.org_id AND e.mentor_id = om.user_id AND NOT e.is_blocked AND e.on_date >= current_date))
		  ORDER BY u.name, u.id LIMIT 50`, orgID)
	if err != nil {
		return nil, fmt.Errorf("sessions: list hosts: %w", err)
	}
	hosts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Host])
	if err != nil {
		return nil, fmt.Errorf("sessions: host rows: %w", err)
	}
	return append([]Host{}, hosts...), nil
}

func (r *Repo) IsMentorInOrg(ctx context.Context, orgID, userID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (
		   SELECT 1 FROM org_members om JOIN organizations o ON o.id = om.org_id
		    WHERE om.org_id = $1 AND om.user_id = $2 AND om.status = 'active' AND `+hostSQL+`
		 )`,
		orgID, userID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("sessions: is mentor in org: %w", err)
	}
	return exists, nil
}

func (r *Repo) HasMentoredStudent(ctx context.Context, orgID, mentorID, studentID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (
		   SELECT 1 FROM mentor_sessions
		    WHERE org_id = $1 AND mentor_id = $2 AND student_id = $3
		 )`,
		orgID, mentorID, studentID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("sessions: has mentored student: %w", err)
	}
	return exists, nil
}

func (r *Repo) FindOrgMember(ctx context.Context, orgID, idOrEmail string) (string, error) {
	var userID string
	err := r.pool.QueryRow(ctx,
		`SELECT u.id FROM org_members om JOIN users u ON u.id = om.user_id
		  WHERE om.org_id = $1 AND om.status = 'active' AND (u.id::text = lower($2) OR lower(u.email) = lower($2))`,
		orgID, strings.TrimSpace(idOrEmail),
	).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("%w: no member of this organization has that user ID or email", ErrInvalid)
	}
	if err != nil {
		return "", fmt.Errorf("sessions: find org member: %w", err)
	}
	return userID, nil
}

func (r *Repo) IsOrgMember(ctx context.Context, orgID, userID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (
		   SELECT 1 FROM org_members
		    WHERE org_id = $1 AND user_id = $2 AND status = 'active'
		 )`,
		orgID, userID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("sessions: is org member: %w", err)
	}
	return exists, nil
}
