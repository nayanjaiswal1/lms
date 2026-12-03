// Package orgreports answers org admins' "how are my learners doing" questions:
// a filterable, keyset-paged learner progress table, the same rows as a
// streamed CSV, and a per-course completion funnel. Every query is scoped to
// the caller's org; group and course filters from another org are not found.
package orgreports

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/pagination"
)

// ErrNotFound is a group or course that does not exist in the caller's org.
var ErrNotFound = errors.New("orgreports: not found")

// ErrBadFilter is a filter value the API rejects (bad range).
var ErrBadFilter = errors.New("orgreports: bad filter")

// exportBatch is how many rows one keyset page of the CSV export reads.
const exportBatch = 500

// filterListMax caps the group and course pickers.
// ponytail: one unpaged list per picker; past 500 groups or courses per org
// switch the picker to a searchable, paged endpoint.
const filterListMax = 500

// Filter narrows the learner table. Zero values mean "no filter". Group
// includes its sub-groups. From and To are inclusive calendar days.
type Filter struct {
	GroupID  string
	CourseID string
	From     *time.Time
	To       *time.Time
}

// Row is one learner. Percent complete covers the enrolled courses in scope
// (all of the org's, or the filtered course). Assessment figures cover
// attempts in the date range; the platform records no per-lesson reading time,
// so assessment time is the only time measure.
type Row struct {
	UserID            string     `json:"user_id"`
	Name              string     `json:"name"`
	Email             string     `json:"email"`
	Groups            []string   `json:"groups"`
	EnrolledCourses   int        `json:"enrolled_courses"`
	PercentComplete   int        `json:"percent_complete"`
	LastActiveAt      *time.Time `json:"last_active_at"`
	BestScorePercent  *float64   `json:"best_score_percent"`
	AssessmentSeconds int64      `json:"assessment_seconds"`
	joinedAt          time.Time
}

// FunnelModule is how many enrolled learners finished one module.
type FunnelModule struct {
	ModuleID  string `json:"module_id"`
	Title     string `json:"title"`
	Completed int    `json:"completed"`
}

// Funnel is one course's completion funnel across the org's active learners.
type Funnel struct {
	CourseID  string         `json:"course_id"`
	Title     string         `json:"title"`
	Enrolled  int            `json:"enrolled"`
	Started   int            `json:"started"`
	Completed int            `json:"completed"`
	Modules   []FunnelModule `json:"modules"`
}

// Option is an id and label for a filter picker.
type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Options feeds the group and course pickers.
type Options struct {
	Groups  []Option `json:"groups"`
	Courses []Option `json:"courses"`
}

// Service reads the reports.
type Service struct{ pool *pgxpool.Pool }

// NewService builds the reports service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// args collects positional query arguments and returns each one's placeholder.
type args []any

func (a *args) add(v any) string {
	*a = append(*a, v)
	return "$" + strconv.Itoa(len(*a))
}

// validate checks the filter's range and that its group and course belong to orgID.
func (s *Service) validate(ctx context.Context, orgID string, f Filter) error {
	if f.From != nil && f.To != nil && f.To.Before(*f.From) {
		return fmt.Errorf("%w: to is before from", ErrBadFilter)
	}
	if f.GroupID != "" {
		if err := s.inOrg(ctx, `SELECT EXISTS(SELECT 1 FROM groups WHERE id = $1 AND org_id = $2)`, f.GroupID, orgID); err != nil {
			return err
		}
	}
	if f.CourseID != "" {
		if err := s.inOrg(ctx, `SELECT EXISTS(SELECT 1 FROM courses WHERE id = $1 AND org_id = $2)`, f.CourseID, orgID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) inOrg(ctx context.Context, q, id, orgID string) error {
	var ok bool
	if err := s.pool.QueryRow(ctx, q, id, orgID).Scan(&ok); err != nil {
		return fmt.Errorf("orgreports: check scope: %w", err)
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

// Learners returns one keyset page of the learner table, newest member first.
func (s *Service) Learners(ctx context.Context, orgID string, f Filter, p pagination.Params) (pagination.Page[Row], error) {
	if err := s.validate(ctx, orgID, f); err != nil {
		return pagination.Page[Row]{}, err
	}
	sql, a := learnerSQL(orgID, f)
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[Row]{
		Select:  sql,
		Args:    a,
		TimeCol: "om.joined_at",
		IDCol:   "om.user_id",
		Scan:    scanRow,
		Key:     func(r Row) (time.Time, string) { return r.joinedAt, r.UserID },
	})
	if err != nil {
		return pagination.Page[Row]{}, fmt.Errorf("orgreports: learners: %w", err)
	}
	return page, nil
}

// dayEnd is the exclusive upper bound that makes To an inclusive day.
func dayEnd(t time.Time) time.Time { return t.AddDate(0, 0, 1) }

// learnerSQL builds the learner SELECT (ending in a WHERE, for pagination.Query).
func learnerSQL(orgID string, f Filter) (string, []any) {
	var a args
	org := a.add(orgID)

	var enrolScope, attemptScope, activity string
	var course string
	if f.CourseID != "" {
		course = a.add(f.CourseID)
		enrolScope = " AND e.course_id = " + course
		attemptScope = ` AND a.assessment_id IN (SELECT cm.assessment_id FROM course_modules cm
			WHERE cm.course_id = ` + course + ` AND cm.assessment_id IS NOT NULL)`
	}
	var from, to string
	if f.From != nil {
		from = a.add(*f.From)
		attemptScope += " AND a.created_at >= " + from
	}
	if f.To != nil {
		to = a.add(dayEnd(*f.To))
		attemptScope += " AND a.created_at < " + to
	}
	if f.From != nil || f.To != nil {
		progressRange, attemptRange := "", ""
		if f.From != nil {
			progressRange += " AND mp.updated_at >= " + from
			attemptRange += " AND a2.created_at >= " + from
		}
		if f.To != nil {
			progressRange += " AND mp.updated_at < " + to
			attemptRange += " AND a2.created_at < " + to
		}
		progressCourse, attemptCourse := "", ""
		if course != "" {
			progressCourse = " AND mp.course_id = " + course
			attemptCourse = ` AND a2.assessment_id IN (SELECT cm.assessment_id FROM course_modules cm
				WHERE cm.course_id = ` + course + ` AND cm.assessment_id IS NOT NULL)`
		}
		activity = ` AND (EXISTS (SELECT 1 FROM module_progress mp
				JOIN courses c ON c.id = mp.course_id AND c.org_id = om.org_id
				WHERE mp.user_id = om.user_id` + progressRange + progressCourse + `)
			OR EXISTS (SELECT 1 FROM assessment_attempts a2
				WHERE a2.user_id = om.user_id AND a2.org_id = om.org_id` + attemptRange + attemptCourse + `))`
	}

	groupScope := ""
	if f.GroupID != "" {
		g := a.add(f.GroupID)
		groupScope = ` AND EXISTS (WITH RECURSIVE ` + groups.SubtreeCTE("sub", g) + `
			SELECT 1 FROM group_members gm JOIN sub ON sub.id = gm.group_id
			WHERE gm.user_id = om.user_id AND gm.role = 'student')`
	}
	enrolFilter := ""
	if f.CourseID != "" {
		enrolFilter = ` AND EXISTS (SELECT 1 FROM enrollments e JOIN courses c ON c.id = e.course_id AND c.org_id = om.org_id
			WHERE e.user_id = om.user_id` + enrolScope + `)`
	}

	sql := `SELECT u.id::text, u.name, u.email::text, om.joined_at,
		COALESCE((SELECT array_agg(g.name ORDER BY g.name)
			FROM group_members gm JOIN groups g ON g.id = gm.group_id AND g.org_id = om.org_id
			WHERE gm.user_id = om.user_id AND gm.role = 'student'), '{}'::text[]),
		p.enrolled, p.total, p.done, u.last_active_at, t.best, t.secs
	FROM org_members om
	JOIN users u ON u.id = om.user_id
	LEFT JOIN LATERAL (
		SELECT count(*) AS enrolled,
			COALESCE(sum(m.total), 0) AS total, COALESCE(sum(m.done), 0) AS done
		FROM enrollments e
		JOIN courses c ON c.id = e.course_id AND c.org_id = om.org_id
		CROSS JOIN LATERAL (
			SELECT count(*) AS total, count(*) FILTER (WHERE mp.status = 'completed') AS done
			FROM course_modules cm
			LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = e.user_id
			WHERE cm.course_id = e.course_id AND cm.deleted_at IS NULL) m
		WHERE e.user_id = om.user_id` + enrolScope + `
	) p ON true
	LEFT JOIN LATERAL (
		SELECT max(a.percentage) AS best, COALESCE(sum(a.duration_seconds), 0) AS secs
		FROM assessment_attempts a
		WHERE a.user_id = om.user_id AND a.org_id = om.org_id AND a.status <> 'created'` + attemptScope + `
	) t ON true
	WHERE om.org_id = ` + org + ` AND om.status = 'active' AND om.role = 'learner'` + groupScope + enrolFilter + activity
	return sql, a
}

func scanRow(rows pgx.Rows) (Row, error) {
	var r Row
	var enrolled, total, done int64
	var best *float64
	var secs int64
	if err := rows.Scan(&r.UserID, &r.Name, &r.Email, &r.joinedAt, &r.Groups,
		&enrolled, &total, &done, &r.LastActiveAt, &best, &secs); err != nil {
		return Row{}, err
	}
	r.EnrolledCourses = int(enrolled)
	if total > 0 {
		r.PercentComplete = int(done * 100 / total)
	}
	r.BestScorePercent = best
	r.AssessmentSeconds = secs
	if r.Groups == nil {
		r.Groups = []string{}
	}
	return r, nil
}

// csvHeader is the column order of the export, matching the table.
var csvHeader = []string{"Name", "Email", "Groups", "Enrolled courses", "Percent complete",
	"Last active", "Best assessment score (%)", "Assessment time (minutes)"}

// ExportCSV streams the learner table as CSV, one keyset page at a time so
// memory stays flat for any org size. Validation happens before the first byte;
// an error after that point can only truncate the stream.
func (s *Service) ExportCSV(ctx context.Context, orgID string, f Filter, w io.Writer) error {
	if err := s.validate(ctx, orgID, f); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeader); err != nil {
		return fmt.Errorf("orgreports: write header: %w", err)
	}
	p := pagination.Params{Limit: exportBatch}
	for {
		page, err := s.Learners(ctx, orgID, f, p)
		if err != nil {
			return err
		}
		for _, r := range page.Items {
			if err := cw.Write(csvRecord(r)); err != nil {
				return fmt.Errorf("orgreports: write row: %w", err)
			}
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return fmt.Errorf("orgreports: flush: %w", err)
		}
		if page.NextCursor == "" {
			return nil
		}
		at, id, err := pagination.DecodeCursor(page.NextCursor, "orgreports")
		if err != nil {
			return fmt.Errorf("orgreports: next page: %w", err)
		}
		p.After, p.AfterID = &at, id
	}
}

func csvRecord(r Row) []string {
	last, best := "", ""
	if r.LastActiveAt != nil {
		last = r.LastActiveAt.UTC().Format(time.RFC3339)
	}
	if r.BestScorePercent != nil {
		best = strconv.FormatFloat(*r.BestScorePercent, 'f', 2, 64)
	}
	joined := ""
	for i, g := range r.Groups {
		if i > 0 {
			joined += "; "
		}
		joined += g
	}
	return []string{
		httputil.CSVCell(r.Name), httputil.CSVCell(r.Email), httputil.CSVCell(joined),
		strconv.Itoa(r.EnrolledCourses), strconv.Itoa(r.PercentComplete),
		last, best, strconv.FormatInt(r.AssessmentSeconds/60, 10),
	}
}

// Funnel is courseID's completion funnel over the org's active learners.
func (s *Service) Funnel(ctx context.Context, orgID, courseID string) (Funnel, error) {
	f := Funnel{CourseID: courseID, Modules: []FunnelModule{}}
	err := s.pool.QueryRow(ctx, `
		SELECT c.title,
			count(e.id),
			count(e.id) FILTER (WHERE EXISTS (SELECT 1 FROM module_progress mp
				WHERE mp.user_id = e.user_id AND mp.course_id = c.id AND mp.status <> 'not_started')),
			count(e.id) FILTER (WHERE e.completed_at IS NOT NULL)
		FROM courses c
		LEFT JOIN enrollments e ON e.course_id = c.id AND EXISTS (
			SELECT 1 FROM org_members om
			WHERE om.org_id = c.org_id AND om.user_id = e.user_id AND om.status = 'active' AND om.role = 'learner')
		WHERE c.id = $1 AND c.org_id = $2
		GROUP BY c.id`, courseID, orgID).Scan(&f.Title, &f.Enrolled, &f.Started, &f.Completed)
	if errors.Is(err, pgx.ErrNoRows) {
		return Funnel{}, ErrNotFound
	}
	if err != nil {
		return Funnel{}, fmt.Errorf("orgreports: funnel: %w", err)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT cm.id::text, cm.title,
			count(mp.id) FILTER (WHERE mp.status = 'completed' AND e.id IS NOT NULL)
		FROM course_modules cm
		JOIN course_sections cs ON cs.id = cm.section_id
		LEFT JOIN module_progress mp ON mp.module_id = cm.id
		LEFT JOIN enrollments e ON e.course_id = cm.course_id AND e.user_id = mp.user_id AND EXISTS (
			SELECT 1 FROM org_members om
			WHERE om.org_id = $2 AND om.user_id = e.user_id AND om.status = 'active' AND om.role = 'learner')
		WHERE cm.course_id = $1 AND cm.deleted_at IS NULL
		GROUP BY cm.id, cs.position
		ORDER BY cs.position, cm."position"`, courseID, orgID)
	if err != nil {
		return Funnel{}, fmt.Errorf("orgreports: funnel modules: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m FunnelModule
		if err := rows.Scan(&m.ModuleID, &m.Title, &m.Completed); err != nil {
			return Funnel{}, fmt.Errorf("orgreports: scan funnel module: %w", err)
		}
		f.Modules = append(f.Modules, m)
	}
	if err := rows.Err(); err != nil {
		return Funnel{}, fmt.Errorf("orgreports: funnel modules rows: %w", err)
	}
	return f, nil
}

// Options lists the org's groups and courses for the filter pickers.
func (s *Service) Options(ctx context.Context, orgID string) (Options, error) {
	o := Options{Groups: []Option{}, Courses: []Option{}}
	for _, q := range []struct {
		sql string
		dst *[]Option
	}{
		{`SELECT id::text, name FROM groups WHERE org_id = $1 AND status = 'active' ORDER BY name LIMIT $2`, &o.Groups},
		{`SELECT id::text, title FROM courses WHERE org_id = $1 ORDER BY title LIMIT $2`, &o.Courses},
	} {
		rows, err := s.pool.Query(ctx, q.sql, orgID, filterListMax)
		if err != nil {
			return Options{}, fmt.Errorf("orgreports: options: %w", err)
		}
		for rows.Next() {
			var x Option
			if err := rows.Scan(&x.ID, &x.Label); err != nil {
				rows.Close()
				return Options{}, fmt.Errorf("orgreports: scan option: %w", err)
			}
			*q.dst = append(*q.dst, x)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return Options{}, fmt.Errorf("orgreports: options rows: %w", err)
		}
	}
	return o, nil
}
