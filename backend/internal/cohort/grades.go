package cohort

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	StatusPresent = "present"
	StatusLate    = "late"
	StatusPartial = "partial"
	StatusAbsent  = "absent"
	StatusExcused = "excused"

	joinEarly        = 15 * time.Minute
	partialCredit    = 0.5
	paceBehindPoints = 15
	inactiveDays     = 14
	lowAttendance    = 75
)

type Grading struct {
	Assignments        int `json:"assignments" db:"assignments"`
	Quizzes            int `json:"quizzes" db:"quizzes"`
	Attendance         int `json:"attendance" db:"attendance"`
	Projects           int `json:"projects" db:"projects"`
	PassMark           int `json:"pass_mark" db:"pass_mark"`
	LateAfterMinutes   int `json:"late_after_minutes" db:"late_after_minutes"`
	MinAttendedPercent int `json:"min_attended_percent" db:"min_attended_percent"`
}

var defaultGrading = Grading{Assignments: 40, Quizzes: 20, Attendance: 10, Projects: 30, PassMark: 60, LateAfterMinutes: 10, MinAttendedPercent: 75}

func (g Grading) validate() error {
	f := FieldError{}
	for name, v := range map[string]int{"assignments": g.Assignments, "quizzes": g.Quizzes, "attendance": g.Attendance, "projects": g.Projects, "pass_mark": g.PassMark} {
		if v < 0 || v > 100 {
			f[name] = "Use 0 to 100."
		}
	}
	if len(f) == 0 && g.Assignments+g.Quizzes+g.Attendance+g.Projects != 100 {
		f["projects"] = "The four weights must add up to 100."
	}
	if g.LateAfterMinutes < 0 || g.LateAfterMinutes > 120 {
		f["late_after_minutes"] = "Use 0 to 120."
	}
	if g.MinAttendedPercent < 1 || g.MinAttendedPercent > 100 {
		f["min_attended_percent"] = "Use 1 to 100."
	}
	if len(f) > 0 {
		return f
	}
	return nil
}

func (s *Service) Grading(ctx context.Context, groupID string) (Grading, error) {
	found, err := list[Grading](ctx, s.pool, "grading",
		`SELECT assignments, quizzes, attendance, projects, pass_mark, late_after_minutes, min_attended_percent FROM group_grading WHERE group_id = $1`, groupID)
	if err != nil {
		return Grading{}, err
	}
	if len(found) == 0 {
		return defaultGrading, nil
	}
	return found[0], nil
}

func (s *Service) SaveGrading(ctx context.Context, orgID, groupID, actorID string, g Grading) error {
	if err := g.validate(); err != nil {
		return err
	}
	before, err := s.Grading(ctx, groupID)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO group_grading (group_id, org_id, assignments, quizzes, attendance, projects, pass_mark, late_after_minutes, min_attended_percent)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			 ON CONFLICT (group_id) DO UPDATE SET assignments = EXCLUDED.assignments, quizzes = EXCLUDED.quizzes, attendance = EXCLUDED.attendance,
			   projects = EXCLUDED.projects, pass_mark = EXCLUDED.pass_mark, late_after_minutes = EXCLUDED.late_after_minutes,
			   min_attended_percent = EXCLUDED.min_attended_percent, updated_at = now()`,
			groupID, orgID, g.Assignments, g.Quizzes, g.Attendance, g.Projects, g.PassMark, g.LateAfterMinutes, g.MinAttendedPercent); err != nil {
			return fmt.Errorf("cohort: save grading: %w", err)
		}
		return audit(ctx, tx, orgID, actorID, "group.grading_updated", "group", groupID, before, g)
	})
}

type window struct {
	Start, End   time.Time
	Joined, Left *time.Time
	Override     *string
}

func attendanceStatus(w window, g Grading, now time.Time) string {
	if w.Override != nil {
		return *w.Override
	}
	if w.Joined == nil {
		if now.Before(w.End) {
			return ""
		}
		return StatusAbsent
	}
	from, to := *w.Joined, w.End
	if from.Before(w.Start) {
		from = w.Start
	}
	if w.Left != nil && w.Left.Before(to) {
		to = *w.Left
	}
	if (w.Left != nil || !now.Before(w.End)) && to.Sub(from).Seconds() < w.End.Sub(w.Start).Seconds()*float64(g.MinAttendedPercent)/100 {
		return StatusPartial
	}
	if w.Joined.After(w.Start.Add(time.Duration(g.LateAfterMinutes) * time.Minute)) {
		return StatusLate
	}
	return StatusPresent
}

type AttendanceRow struct {
	UserID   string     `json:"user_id" db:"user_id"`
	Name     string     `json:"name" db:"name"`
	JoinedAt *time.Time `json:"joined_at" db:"joined_at"`
	LeftAt   *time.Time `json:"left_at" db:"left_at"`
	Override *string    `json:"override" db:"status"`
	Status   string     `json:"status" db:"-"`
}

type sessionWindow struct {
	StartsAt time.Time `db:"starts_at"`
	EndsAt   time.Time `db:"ends_at"`
	Status   string    `db:"status"`
}

func (s *Service) session(ctx context.Context, groupID, sessionID string) (sessionWindow, error) {
	found, err := list[sessionWindow](ctx, s.pool, "session", `SELECT starts_at, ends_at, status FROM mentor_sessions WHERE id = $1 AND group_id = $2`, sessionID, groupID)
	if err != nil {
		return sessionWindow{}, err
	}
	if len(found) == 0 {
		return sessionWindow{}, ErrNotFound
	}
	return found[0], nil
}

func (s *Service) Attendance(ctx context.Context, groupID, sessionID, onlyUser string) ([]AttendanceRow, error) {
	ses, err := s.session(ctx, groupID, sessionID)
	if err != nil {
		return nil, err
	}
	g, err := s.Grading(ctx, groupID)
	if err != nil {
		return nil, err
	}
	rows, err := list[AttendanceRow](ctx, s.pool, "attendance",
		`SELECT gm.user_id::text, u.name, a.joined_at, a.left_at, a.status FROM group_members gm JOIN users u ON u.id = gm.user_id
		 LEFT JOIN session_attendance a ON a.session_id = $2 AND a.user_id = gm.user_id
		 WHERE gm.group_id = $1 AND gm.role = 'student' AND ($3 = '' OR gm.user_id::text = $3) ORDER BY u.name, gm.user_id`, groupID, sessionID, onlyUser)
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		rows[i].Status = attendanceStatus(window{ses.StartsAt, ses.EndsAt, r.JoinedAt, r.LeftAt, r.Override}, g, s.now())
	}
	return rows, nil
}

type Mark struct {
	UserID string  `json:"user_id"`
	Status *string `json:"status"`
}

func (s *Service) MarkAttendance(ctx context.Context, orgID, groupID, sessionID, actorID string, marks []Mark) error {
	ses, err := s.session(ctx, groupID, sessionID)
	if err != nil {
		return err
	}
	if ses.Status == "cancelled" || s.now().Before(ses.StartsAt.Add(-joinEarly)) {
		return ErrSessionClosed
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, m := range marks {
			if m.Status != nil {
				switch *m.Status {
				case StatusPresent, StatusLate, StatusPartial, StatusAbsent, StatusExcused:
				default:
					return FieldError{"status": "Unknown attendance status."}
				}
			}
			tag, err := tx.Exec(ctx,
				`INSERT INTO session_attendance (session_id, user_id, status, recorded_by)
				 SELECT $1, gm.user_id, $4, $5 FROM group_members gm WHERE gm.group_id = $2 AND gm.user_id = $3 AND gm.role = 'student'
				 ON CONFLICT (session_id, user_id) DO UPDATE SET status = EXCLUDED.status, recorded_by = EXCLUDED.recorded_by, updated_at = now()`,
				sessionID, groupID, m.UserID, m.Status, actorID)
			if err != nil {
				return fmt.Errorf("cohort: mark attendance: %w", err)
			}
			if tag.RowsAffected() == 0 {
				return ErrNotStudent
			}
		}
		return audit(ctx, tx, orgID, actorID, "attendance.marked", "mentor_session", sessionID, nil, marks)
	})
}

func (s *Service) CheckIn(ctx context.Context, groupID, sessionID, userID string, leaving bool) error {
	ses, err := s.session(ctx, groupID, sessionID)
	if err != nil {
		return err
	}
	now := s.now()
	if ses.Status != "scheduled" || now.Before(ses.StartsAt.Add(-joinEarly)) || now.After(ses.EndsAt) {
		return ErrSessionClosed
	}
	if leaving {
		_, err := one[string](ctx, s.pool, "leave session",
			`UPDATE session_attendance SET left_at = GREATEST($3, joined_at), updated_at = now() WHERE session_id = $1 AND user_id = $2 AND joined_at IS NOT NULL RETURNING user_id::text`,
			sessionID, userID, now)
		return err
	}
	_, err = one[string](ctx, s.pool, "join session",
		`INSERT INTO session_attendance (session_id, user_id, joined_at)
		 SELECT $1, gm.user_id, $4 FROM group_members gm WHERE gm.group_id = $2 AND gm.user_id = $3 AND gm.role = 'student'
		 ON CONFLICT (session_id, user_id) DO UPDATE SET joined_at = COALESCE(session_attendance.joined_at, EXCLUDED.joined_at), left_at = NULL, updated_at = now()
		 RETURNING user_id::text`, sessionID, groupID, userID, now)
	if errors.Is(err, ErrNotFound) {
		return ErrNotStudent
	}
	return err
}

type StudentGrade struct {
	UserID       string     `json:"user_id" db:"user_id"`
	Name         string     `json:"name" db:"name"`
	Assignments  *float64   `json:"assignments" db:"-"`
	Quizzes      *float64   `json:"quizzes" db:"-"`
	Attendance   *float64   `json:"attendance" db:"-"`
	Projects     *float64   `json:"projects" db:"-"`
	Final        *float64   `json:"final" db:"-"`
	Passed       *bool      `json:"passed" db:"-"`
	Progress     *float64   `json:"progress" db:"progress"`
	Expected     *float64   `json:"expected" db:"expected"`
	LastActiveAt *time.Time `json:"last_active_on" db:"last_active_on"`
	Risks        []string   `json:"risks" db:"-"`
}

type component struct{ earned, possible float64 }

func (c component) pct() *float64 {
	if c.possible <= 0 {
		return nil
	}
	v := round2(c.earned / c.possible * 100)
	return &v
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func finalGrade(g Grading, assignments, quizzes, attendance, projects *float64) *float64 {
	var sum, weight float64
	for _, c := range []struct {
		pct    *float64
		weight int
	}{{assignments, g.Assignments}, {quizzes, g.Quizzes}, {attendance, g.Attendance}, {projects, g.Projects}} {
		if c.pct != nil {
			sum += *c.pct * float64(c.weight)
			weight += float64(c.weight)
		}
	}
	if weight == 0 {
		return nil
	}
	v := round2(sum / weight)
	return &v
}

func risks(s StudentGrade, g Grading, joined, now time.Time) []string {
	out := []string{}
	if s.Final != nil && *s.Final < float64(g.PassMark) {
		out = append(out, "low_grade")
	}
	if s.Attendance != nil && *s.Attendance < lowAttendance {
		out = append(out, "low_attendance")
	}
	if s.Progress != nil && s.Expected != nil && *s.Expected-*s.Progress > paceBehindPoints {
		out = append(out, "behind")
	}
	seen := joined
	if s.LastActiveAt != nil && s.LastActiveAt.After(seen) {
		seen = *s.LastActiveAt
	}
	if now.Sub(seen) > inactiveDays*24*time.Hour {
		out = append(out, "inactive")
	}
	return out
}

var pointsSQL = `
	SELECT gm.user_id::text, h.kind, COALESCE(s.score, 0)::float8, h.max_points::float8
	FROM homework h JOIN group_members gm ON gm.group_id = h.group_id AND gm.role = 'student' AND gm.added_at < h.due_at
	LEFT JOIN homework_submissions s ON s.homework_id = h.id AND s.user_id = gm.user_id
	WHERE h.group_id = $1 AND h.kind <> 'material' AND ` + assignedSQL("gm.user_id") + ` AND (s.score IS NOT NULL OR (s.id IS NULL AND h.due_at < $2))
	UNION ALL
	SELECT gm.user_id::text, 'quiz', COALESCE(best.pct, 0)::float8, 100
	FROM content_assignments ca JOIN assessments a ON a.id = ca.content_id AND a.status <> 'draft' AND a.type NOT IN ('practice', 'knowledge_check')
	JOIN group_members gm ON gm.group_id = ca.assignee_id AND gm.role = 'student'
	LEFT JOIN LATERAL (SELECT max(t.percentage) AS pct, count(*) AS tries FROM assessment_attempts t
	                   WHERE t.assessment_id = a.id AND t.user_id = gm.user_id AND t.submitted_at IS NOT NULL) best ON true
	WHERE ca.content_type = 'assessment' AND ca.assignee_type = 'group' AND ca.assignee_id = $1
	  AND (best.pct IS NOT NULL OR (best.tries = 0 AND COALESCE(ca.due_at, a.ends_at) BETWEEN gm.added_at AND $2))
	UNION ALL
	SELECT tm.user_id::text, 'project', (tc.score * pc.weight / 100)::float8, pc.weight::float8
	FROM project_assignments pa JOIN project_checkpoints pc ON pc.assignment_id = pa.id AND pc.weight > 0
	JOIN project_team_checkpoints tc ON tc.checkpoint_id = pc.id AND tc.score IS NOT NULL
	JOIN project_team_members tm ON tm.team_id = tc.team_id
	WHERE pa.group_id = $1`

const rosterSQL = `
	SELECT gm.user_id::text, u.name, gm.added_at,
	       (SELECT max(d.day)::timestamptz FROM user_active_days d WHERE d.user_id = gm.user_id AND d.org_id = g.org_id) AS last_active_on,
	       (SELECT round(100.0 * count(*) FILTER (WHERE mp.status = 'completed') / NULLIF(count(*), 0), 2)::float8
	        FROM content_assignments ca JOIN course_modules cm ON cm.course_id = ca.content_id AND cm.deleted_at IS NULL AND (cm.type <> 'lab' OR cm.lab_is_required)
	        LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = gm.user_id
	        WHERE ca.content_type = 'course' AND ca.assignee_type = 'group' AND ca.assignee_id = g.id) AS progress,
	       CASE WHEN g.starts_at < g.ends_at THEN round(LEAST(100, GREATEST(0,
	            100 * extract(epoch FROM $2::timestamptz - g.starts_at) / extract(epoch FROM g.ends_at - g.starts_at)))::numeric, 2)::float8 END AS expected
	FROM group_members gm JOIN groups g ON g.id = gm.group_id JOIN users u ON u.id = gm.user_id
	WHERE gm.group_id = $1 AND gm.role = 'student' AND ($3 = '' OR gm.user_id::text = $3)
	ORDER BY u.name, gm.user_id LIMIT 1000`

func (s *Service) Grades(ctx context.Context, groupID, onlyUser string) ([]StudentGrade, error) {
	g, err := s.Grading(ctx, groupID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	type member struct {
		StudentGrade
		AddedAt time.Time `db:"added_at"`
	}
	students, err := list[member](ctx, s.pool, "roster", rosterSQL, groupID, now, onlyUser)
	if err != nil {
		return nil, err
	}
	points := map[string]map[string]component{KindAssignment: {}, KindProject: {}, "quiz": {}, "attendance": {}}
	add := func(kind, user string, earned, possible float64) {
		c := points[kind][user]
		points[kind][user] = component{c.earned + earned, c.possible + possible}
	}
	rows, err := s.pool.Query(ctx, pointsSQL, groupID, now)
	if err != nil {
		return nil, fmt.Errorf("cohort: points: %w", err)
	}
	var user, kind string
	var earned, possible float64
	if _, err := pgx.ForEachRow(rows, []any{&user, &kind, &earned, &possible}, func() error { add(kind, user, earned, possible); return nil }); err != nil {
		return nil, fmt.Errorf("cohort: point rows: %w", err)
	}
	rows, err = s.pool.Query(ctx,
		`SELECT gm.user_id::text, ms.starts_at, ms.ends_at, a.joined_at, a.left_at, a.status FROM mentor_sessions ms
		 JOIN group_members gm ON gm.group_id = ms.group_id AND gm.role = 'student' AND gm.added_at < ms.ends_at
		 LEFT JOIN session_attendance a ON a.session_id = ms.id AND a.user_id = gm.user_id
		 WHERE ms.group_id = $1 AND ms.status IN ('scheduled', 'completed') AND ms.ends_at < $2
		   AND EXISTS (SELECT 1 FROM session_attendance x WHERE x.session_id = ms.id)`, groupID, now)
	if err != nil {
		return nil, fmt.Errorf("cohort: held sessions: %w", err)
	}
	var w window
	if _, err := pgx.ForEachRow(rows, []any{&user, &w.Start, &w.End, &w.Joined, &w.Left, &w.Override}, func() error {
		switch attendanceStatus(w, g, now) {
		case StatusExcused:
		case StatusPresent, StatusLate:
			add("attendance", user, 1, 1)
		case StatusPartial:
			add("attendance", user, partialCredit, 1)
		default:
			add("attendance", user, 0, 1)
		}
		w = window{}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("cohort: held session rows: %w", err)
	}
	out := make([]StudentGrade, len(students))
	for i, m := range students {
		st := m.StudentGrade
		st.Assignments, st.Quizzes = points[KindAssignment][st.UserID].pct(), points["quiz"][st.UserID].pct()
		st.Projects, st.Attendance = points[KindProject][st.UserID].pct(), points["attendance"][st.UserID].pct()
		st.Final = finalGrade(g, st.Assignments, st.Quizzes, st.Attendance, st.Projects)
		if st.Final != nil {
			passed := *st.Final >= float64(g.PassMark)
			st.Passed = &passed
		}
		st.Risks = risks(st, g, m.AddedAt, now)
		out[i] = st
	}
	return out, nil
}
