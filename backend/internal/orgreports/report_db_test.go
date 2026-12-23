package orgreports

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type fixture struct {
	svc                 *Service
	org, otherOrg       string
	l1, l2              string
	group, otherGroup   string
	course, otherCourse string
}

func seed(t *testing.T) (*fixture, context.Context) {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	f := &fixture{svc: NewService(pool)}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	id := func(dst *string, q string, args ...any) { must(pool.QueryRow(ctx, q, args...).Scan(dst)) }
	exec := func(q string, args ...any) { _, err := pool.Exec(ctx, q, args...); must(err) }

	id(&f.org, `INSERT INTO organizations (slug, name) VALUES ('rep-a', 'A') RETURNING id`)
	id(&f.otherOrg, `INSERT INTO organizations (slug, name) VALUES ('rep-b', 'B') RETURNING id`)
	user := func(name, role, status, org string) string {
		var u string
		id(&u, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, strings.ToLower(strings.ReplaceAll(name, " ", ""))+"@"+testdomain.Domain, name)
		exec(`INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, $3, $4)`, org, u, role, status)
		return u
	}
	f.l1 = user("Alice", "learner", "active", f.org)
	f.l2 = user("=SUM(1)", "learner", "active", f.org)
	admin := user("Admin", "admin", "active", f.org)
	user("Gone", "learner", "suspended", f.org)
	foreign := user("Foreign", "learner", "active", f.otherOrg)

	id(&f.course, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Go Course', 'go-course') RETURNING id`, f.org, admin)
	id(&f.otherCourse, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Other Course', 'other-course') RETURNING id`, f.otherOrg, foreign)
	var section string
	id(&section, `INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id`, f.course)
	var m1, m2 string
	id(&m1, `INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'one', 'notes', 0) RETURNING id`, f.course, section)
	id(&m2, `INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'two', 'notes', 1) RETURNING id`, f.course, section)
	exec(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, f.l1, f.course)
	exec(`INSERT INTO module_progress (user_id, module_id, course_id, status, completed_at) VALUES ($1, $2, $3, 'completed', now())`, f.l1, m1, f.course)

	exec(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, foreign, f.otherCourse)

	var quiz string
	id(&quiz, `INSERT INTO assessments (org_id, title, slug, type, status, pass_percentage, max_attempts, created_by)
		VALUES ($1, 'Loose quiz', 'loose-quiz', 'mcq', 'published', 50, 3, $2) RETURNING id`, f.org, admin)
	exec(`INSERT INTO assessment_attempts (assessment_id, user_id, org_id, attempt_number, status, started_at, submitted_at, percentage, created_at)
		VALUES ($1, $2, $3, 1, 'evaluated', now() - interval '60 days', now() - interval '60 days', 100, now() - interval '60 days')`, quiz, f.l2, f.org)

	id(&f.group, `INSERT INTO groups (org_id, name, slug, created_by) VALUES ($1, 'Cohort', 'cohort', $2) RETURNING id`, f.org, admin)
	id(&f.otherGroup, `INSERT INTO groups (org_id, name, slug, created_by) VALUES ($1, 'Theirs', 'theirs', $2) RETURNING id`, f.otherOrg, foreign)
	exec(`INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)`, f.group, f.l1)
	return f, ctx
}

func ids(rows []Row) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.UserID
	}
	return out
}

func TestLearners_ScopeFiltersAndPaging(t *testing.T) {
	f, ctx := seed(t)
	const p = 50

	all, err := f.svc.Learners(ctx, f.org, Filter{}, "", p)
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Items) != 2 {
		t.Fatalf("want the 2 active learners of this org only, got %v", ids(all.Items))
	}
	var alice Row
	for _, r := range all.Items {
		if r.UserID == f.l1 {
			alice = r
		}
	}
	if alice.EnrolledCourses != 1 || alice.PercentComplete != 50 || len(alice.Groups) != 1 || alice.Groups[0] != "Cohort" {
		t.Fatalf("progress row wrong: %+v", alice)
	}
	for _, r := range all.Items {
		if r.UserID == f.l2 && r.BestScorePercent != nil {
			t.Fatalf("a learner with no courses must have no best score, got %v", *r.BestScorePercent)
		}
	}

	if got, _ := f.svc.Learners(ctx, f.org, Filter{GroupID: f.group}, "", p); len(got.Items) != 1 || got.Items[0].UserID != f.l1 {
		t.Fatalf("group filter: %v", ids(got.Items))
	}
	if got, _ := f.svc.Learners(ctx, f.org, Filter{CourseID: f.course}, "", p); len(got.Items) != 1 || got.Items[0].UserID != f.l1 {
		t.Fatalf("course filter: %v", ids(got.Items))
	}
	for name, flt := range map[string]Filter{"group": {GroupID: f.otherGroup}, "course": {CourseID: f.otherCourse}} {
		if _, err := f.svc.Learners(ctx, f.org, flt, "", p); !errors.Is(err, ErrNotFound) {
			t.Fatalf("another org's %s must be not found, got %v", name, err)
		}
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	if got, _ := f.svc.Learners(ctx, f.org, Filter{From: &today, To: &today}, "", p); len(got.Items) != 1 || got.Items[0].UserID != f.l1 {
		t.Fatalf("range with activity: %v", ids(got.Items))
	}
	past := today.AddDate(0, 0, -30)
	if got, _ := f.svc.Learners(ctx, f.org, Filter{From: &past, To: &past}, "", p); len(got.Items) != 0 {
		t.Fatalf("range without activity: %v", ids(got.Items))
	}
	if _, err := f.svc.Learners(ctx, f.org, Filter{From: &today, To: &past}, "", p); !errors.Is(err, ErrBadFilter) {
		t.Fatalf("inverted range: %v", err)
	}

	var seen []string
	cursor := ""
	for pages := 0; pages < 5; pages++ {
		page, err := f.svc.Learners(ctx, f.org, Filter{}, cursor, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range page.Items {
			seen = append(seen, r.Name)
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	want := []string{all.Items[0].Name, all.Items[1].Name}
	if !slices.Equal(seen, want) {
		t.Fatalf("paging by name saw %v, want %v", seen, want)
	}
}

func TestExportCSV_RowsAndFormulaGuard(t *testing.T) {
	f, ctx := seed(t)
	var buf bytes.Buffer
	if err := f.svc.ExportCSV(ctx, f.org, Filter{}, &buf); err != nil {
		t.Fatal(err)
	}
	recs, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 3 {
		t.Fatalf("want header + 2 learners, got %d records", len(recs))
	}
	var guarded bool
	for _, r := range recs[1:] {
		if r[0] == "'=SUM(1)" {
			guarded = true
		}
	}
	if !guarded {
		t.Fatalf("a name starting with = must be apostrophe-prefixed: %v", recs)
	}
	if err := f.svc.ExportCSV(ctx, f.org, Filter{CourseID: f.otherCourse}, &bytes.Buffer{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another org's course must be not found, got %v", err)
	}
}

func TestFunnel_CountsAndScope(t *testing.T) {
	f, ctx := seed(t)
	got, err := f.svc.Funnel(ctx, f.org, f.course)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enrolled != 1 || got.Started != 1 || got.Completed != 0 {
		t.Fatalf("funnel counts: %+v", got)
	}
	if len(got.Modules) != 2 || got.Modules[0].Completed != 1 || got.Modules[1].Completed != 0 {
		t.Fatalf("module counts: %+v", got.Modules)
	}
	if _, err := f.svc.Funnel(ctx, f.org, f.otherCourse); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another org's course: %v", err)
	}
}
