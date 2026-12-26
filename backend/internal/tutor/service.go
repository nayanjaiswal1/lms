package tutor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/orgs"
	"github.com/mindforge/backend/internal/sessions"
)

const (
	pageSize  = 50
	listMax   = 200
	classSlug = "my-students"
	className = "My students"
)

var ErrNotFound = errors.New("tutor: not found")

type Service struct {
	pool     *pgxpool.Pool
	sessions *sessions.Service
}

func NewService(pool *pgxpool.Pool, sess *sessions.Service) *Service {
	return &Service{pool: pool, sessions: sess}
}

func (s *Service) EnsureClass(ctx context.Context, orgID string) (string, error) {
	var groupID string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO groups (org_id, name, slug, created_by)
			 SELECT o.id, $2, $3, om.user_id FROM organizations o JOIN org_members om ON om.org_id = o.id AND om.role = 'owner' AND om.status = 'active'
			 WHERE o.id = $1 AND o.org_type = $4 ORDER BY om.joined_at LIMIT 1
			 ON CONFLICT (org_id, slug) DO NOTHING`, orgID, className, classSlug, orgs.OrgTypeTutor); err != nil {
			return fmt.Errorf("tutor: create class: %w", err)
		}
		err := tx.QueryRow(ctx,
			`SELECT g.id::text FROM groups g JOIN organizations o ON o.id = g.org_id AND o.org_type = $3 WHERE g.org_id = $1 AND g.slug = $2`,
			orgID, classSlug, orgs.OrgTypeTutor).Scan(&groupID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("tutor: find class: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO group_members (group_id, user_id, role, added_at)
			 SELECT $1, om.user_id, 'student', om.joined_at FROM org_members om WHERE om.org_id = $2 AND om.role = 'learner' AND om.status = 'active'
			 ON CONFLICT DO NOTHING`, groupID, orgID); err != nil {
			return fmt.Errorf("tutor: add students: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`DELETE FROM group_members gm WHERE gm.group_id = $1 AND gm.role = 'student' AND NOT EXISTS (
			   SELECT 1 FROM org_members om WHERE om.org_id = $2 AND om.user_id = gm.user_id AND om.role = 'learner' AND om.status = 'active')`,
			groupID, orgID); err != nil {
			return fmt.Errorf("tutor: drop former students: %w", err)
		}
		return nil
	})
	return groupID, err
}

type Student struct {
	ID              string     `json:"id" db:"id"`
	Name            string     `json:"name" db:"name"`
	Email           string     `json:"email" db:"email"`
	JoinedAt        time.Time  `json:"joined_at" db:"joined_at"`
	ClassesDone     int        `json:"classes_done" db:"classes_done"`
	ClassesMissed   int        `json:"classes_missed" db:"classes_missed"`
	LastClassAt     *time.Time `json:"last_class_at" db:"last_class_at"`
	NextClassAt     *time.Time `json:"next_class_at" db:"next_class_at"`
	Credits         int        `json:"credits" db:"credits"`
	HomeworkGiven   int        `json:"homework_given" db:"homework_given"`
	HomeworkDone    int        `json:"homework_done" db:"homework_done"`
	HomeworkLate    int        `json:"homework_late" db:"homework_late"`
	HomeworkToCheck int        `json:"homework_to_check" db:"homework_to_check"`
}

const studentSQL = `
	SELECT u.id::text, u.name, u.email::text, om.joined_at,
	       c.done AS classes_done, c.missed AS classes_missed, c.last_at AS last_class_at, c.next_at AS next_class_at,
	       (SELECT COALESCE(sum(l.delta), 0) FROM session_credit_ledger l WHERE l.org_id = om.org_id AND l.user_id = om.user_id)::int AS credits,
	       w.given AS homework_given, w.done AS homework_done, w.late AS homework_late, w.to_check AS homework_to_check
	FROM org_members om JOIN users u ON u.id = om.user_id
	CROSS JOIN LATERAL (
	  SELECT count(*) FILTER (WHERE x.done)::int AS done, count(*) FILTER (WHERE x.status = 'no_show')::int AS missed,
	         max(x.starts_at) FILTER (WHERE x.done) AS last_at,
	         min(x.starts_at) FILTER (WHERE x.status = 'scheduled' AND x.ends_at >= now()) AS next_at
	  FROM (SELECT s.starts_at, s.ends_at, s.status, (s.status = 'completed' OR (s.status = 'scheduled' AND s.ends_at < now())) AS done
	        FROM mentor_sessions s
	        WHERE s.org_id = om.org_id AND (s.student_id = om.user_id OR s.group_id IN (
	          SELECT gm.group_id FROM group_members gm WHERE gm.user_id = om.user_id AND gm.role = 'student'))) x) c
	CROSS JOIN LATERAL (
	  SELECT count(*)::int AS given, count(hs.id)::int AS done,
	         count(*) FILTER (WHERE hs.id IS NULL AND h.due_at < now())::int AS late,
	         count(*) FILTER (WHERE hs.id IS NOT NULL AND hs.graded_at IS NULL)::int AS to_check
	  FROM homework h JOIN group_members gm ON gm.group_id = h.group_id AND gm.user_id = om.user_id AND gm.role = 'student'
	  LEFT JOIN homework_submissions hs ON hs.homework_id = h.id AND hs.user_id = om.user_id
	  WHERE h.org_id = om.org_id AND h.kind <> 'material'
	    AND (h.for_everyone OR EXISTS (SELECT 1 FROM homework_students t WHERE t.homework_id = h.id AND t.user_id = om.user_id))) w
	WHERE om.org_id = $1 AND om.role = 'learner' AND om.status = 'active'`

func (s *Service) Students(ctx context.Context, orgID, search string, page int) ([]Student, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM org_members om JOIN users u ON u.id = om.user_id
		 WHERE om.org_id = $1 AND om.role = 'learner' AND om.status = 'active' AND strpos(lower(u.name || ' ' || u.email), lower($2)) > 0`,
		orgID, search).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("tutor: count students: %w", err)
	}
	rows, err := s.pool.Query(ctx, studentSQL+` AND strpos(lower(u.name || ' ' || u.email), lower($2)) > 0
	   ORDER BY lower(u.name), u.id LIMIT $3 OFFSET $4`, orgID, search, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("tutor: students: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[Student])
	if err != nil {
		return nil, 0, fmt.Errorf("tutor: student rows: %w", err)
	}
	return append([]Student{}, items...), total, nil
}

type StudentHomework struct {
	ID          string     `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Kind        string     `json:"kind" db:"kind"`
	DueAt       time.Time  `json:"due_at" db:"due_at"`
	MaxPoints   int        `json:"max_points" db:"max_points"`
	OpenedAt    *time.Time `json:"opened_at" db:"opened_at"`
	SubmittedAt *time.Time `json:"submitted_at" db:"submitted_at"`
	Score       *float64   `json:"score" db:"score"`
}

type StudentDetail struct {
	Student  Student                `json:"student"`
	Classes  []sessions.Session     `json:"classes"`
	Homework []StudentHomework      `json:"homework"`
	Ledger   []sessions.LedgerEntry `json:"ledger"`
}

func (s *Service) Student(ctx context.Context, orgID, studentID string) (StudentDetail, error) {
	rows, err := s.pool.Query(ctx, studentSQL+` AND om.user_id = $2`, orgID, studentID)
	if err != nil {
		return StudentDetail{}, fmt.Errorf("tutor: student: %w", err)
	}
	student, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Student])
	if errors.Is(err, pgx.ErrNoRows) {
		return StudentDetail{}, ErrNotFound
	}
	if err != nil {
		return StudentDetail{}, fmt.Errorf("tutor: student row: %w", err)
	}
	out := StudentDetail{Student: student}
	if out.Classes, err = s.sessions.ListSessions(ctx, orgID, studentID, sessions.ScopeAll, listMax); err != nil {
		return StudentDetail{}, fmt.Errorf("tutor: classes: %w", err)
	}
	credits, err := s.sessions.Credits(ctx, orgID, studentID)
	if err != nil {
		return StudentDetail{}, fmt.Errorf("tutor: credits: %w", err)
	}
	out.Ledger = credits.Entries
	rows, err = s.pool.Query(ctx,
		`SELECT h.id::text, h.title, h.kind, h.due_at, h.max_points, o.opened_at, hs.submitted_at, hs.score::float8
		 FROM homework h JOIN group_members gm ON gm.group_id = h.group_id AND gm.user_id = $2 AND gm.role = 'student'
		 LEFT JOIN homework_opens o ON o.homework_id = h.id AND o.user_id = $2
		 LEFT JOIN homework_submissions hs ON hs.homework_id = h.id AND hs.user_id = $2
		 WHERE h.org_id = $1 AND (h.for_everyone OR EXISTS (SELECT 1 FROM homework_students t WHERE t.homework_id = h.id AND t.user_id = $2))
		 ORDER BY h.due_at DESC, h.id DESC LIMIT $3`, orgID, studentID, listMax)
	if err != nil {
		return StudentDetail{}, fmt.Errorf("tutor: homework: %w", err)
	}
	homework, err := pgx.CollectRows(rows, pgx.RowToStructByName[StudentHomework])
	if err != nil {
		return StudentDetail{}, fmt.Errorf("tutor: homework rows: %w", err)
	}
	out.Homework = append([]StudentHomework{}, homework...)
	return out, nil
}
