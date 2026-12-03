package assignments

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type noopJob struct{}

func (noopJob) Handle(context.Context, jobs.Job) error { return nil }

type fixture struct {
	pool                    *pgxpool.Pool
	svc                     *Service
	rem                     *Reminders
	org, otherOrg           string
	admin                   string
	a, b, outsider          string // a is in group; b joins later; outsider is in the other org
	group, child, otherGrp  string
	course, path, otherCrse string
}

func seed(t *testing.T) (*fixture, context.Context) {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	reg := jobs.NewRegistry()
	reg.Register("email.send", noopJob{})
	f := &fixture{pool: pool, svc: NewService(pool), rem: NewReminders(pool, notifications.NewService(pool, reg))}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	id := func(dst *string, q string, args ...any) { must(pool.QueryRow(ctx, q, args...).Scan(dst)) }
	exec := func(q string, args ...any) { _, err := pool.Exec(ctx, q, args...); must(err) }
	id(&f.org, `INSERT INTO organizations (slug, name) VALUES ('asg-a', 'A') RETURNING id`)
	id(&f.otherOrg, `INSERT INTO organizations (slug, name) VALUES ('asg-b', 'B') RETURNING id`)
	user := func(name, status, org string) string {
		var u string
		id(&u, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, strings.ToLower(name)+"@"+testdomain.Domain, name)
		exec(`INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', $3)`, org, u, status)
		return u
	}
	f.admin = user("Admin", "active", f.org)
	f.a = user("Alice", "active", f.org)
	f.b = user("Bob", "active", f.org)
	f.outsider = user("Out", "active", f.otherOrg)
	group := func(org, name string, parent *string) string {
		var g string
		id(&g, `INSERT INTO groups (org_id, parent_id, name, slug, created_by) VALUES ($1, $2, $3, $3, $4) RETURNING id`, org, parent, name, f.admin)
		return g
	}
	f.group = group(f.org, "cohort", nil)
	f.child = group(f.org, "sub", &f.group)
	f.otherGrp = group(f.otherOrg, "theirs", nil)
	exec(`INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)`, f.child, f.a)
	id(&f.course, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Go Course', 'go') RETURNING id`, f.org, f.admin)
	id(&f.otherCrse, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Theirs', 'theirs') RETURNING id`, f.otherOrg, f.outsider)
	id(&f.path, `INSERT INTO paths (org_id, name, slug) VALUES ($1, 'Onboarding', 'onboarding') RETURNING id`, f.org)
	var section, module string
	id(&section, `INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id`, f.course)
	id(&module, `INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'one', 'notes', 0) RETURNING id`, f.course, section)
	return f, ctx
}

func (f *fixture) count(t *testing.T, q string, args ...any) (n int) {
	t.Helper()
	if err := f.pool.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f *fixture) enrolled(t *testing.T, user string) int {
	return f.count(t, `SELECT count(*) FROM enrollments WHERE user_id = $1 AND course_id = $2`, user, f.course)
}

func (f *fixture) assign(t *testing.T, kind, content, group string, due *time.Time, remind int) string {
	t.Helper()
	ids, err := f.svc.Create(context.Background(), f.org, f.admin, CreateInput{
		ContentType: kind, ContentID: content, AssigneeType: AssigneeGroup, AssigneeIDs: []string{group}, DueAt: due, RemindDaysBefore: &remind,
	})
	if err != nil {
		t.Fatal(err)
	}
	return ids[0]
}

func TestValidateSchedule(t *testing.T) {
	now := time.Now()
	past, future, bad := now.Add(-time.Hour), now.Add(time.Hour), MaxRemindDays+1
	for name, c := range map[string]struct {
		due *time.Time
		rem *int
		ok  bool
	}{
		"no schedule": {nil, nil, true}, "future due": {&future, nil, true},
		"past due": {&past, nil, false}, "reminder too long": {nil, &bad, false},
	} {
		if err := validateSchedule(c.due, c.rem, now); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, ok = %v", name, err, c.ok)
		}
	}
}

// Assigning enrols the whole group subtree (courses) or subscribes it (paths) in the same transaction.
func TestCreate_EnrolsSubtree(t *testing.T) {
	f, _ := seed(t)
	f.assign(t, ContentCourse, f.course, f.group, nil, 3)
	f.assign(t, ContentPath, f.path, f.group, nil, 3)
	if f.enrolled(t, f.a) != 1 || f.count(t, `SELECT count(*) FROM user_paths WHERE user_id = $1 AND path_id = $2`, f.a, f.path) != 1 {
		t.Fatal("a student of a sub-group must be enrolled and subscribed")
	}
	if f.enrolled(t, f.b) != 0 {
		t.Fatal("a non-member must not be enrolled")
	}
}

// A member who joins the group later inherits its assignments, for courses and paths.
func TestInheritance_NewMemberGetsAssignments(t *testing.T) {
	f, ctx := seed(t)
	f.assign(t, ContentCourse, f.course, f.group, nil, 3)
	f.assign(t, ContentPath, f.path, f.group, nil, 3)
	if _, err := f.pool.Exec(ctx, `INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)`, f.child, f.b); err != nil {
		t.Fatal(err)
	}
	if err := groups.EnrollInGroupCourses(ctx, f.pool, f.child, []string{f.b}); err != nil {
		t.Fatal(err)
	}
	if f.enrolled(t, f.b) != 1 || f.count(t, `SELECT count(*) FROM user_paths WHERE user_id = $1 AND path_id = $2`, f.b, f.path) != 1 {
		t.Fatal("new member did not inherit the group's assignments")
	}
}

// Another org's group, course or assignment is never found, never listed and never reported.
func TestTenantIsolation(t *testing.T) {
	f, ctx := seed(t)
	in := func(content, group string) CreateInput {
		return CreateInput{ContentType: ContentCourse, ContentID: content, AssigneeType: AssigneeGroup, AssigneeIDs: []string{group}}
	}
	if _, err := f.svc.Create(ctx, f.org, f.admin, in(f.otherCrse, f.group)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign course: %v", err)
	}
	if _, err := f.svc.Create(ctx, f.org, f.admin, in(f.course, f.otherGrp)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign group: %v", err)
	}
	if f.count(t, `SELECT count(*) FROM content_assignments WHERE org_id = $1`, f.org) != 0 || f.enrolled(t, f.outsider) != 0 {
		t.Fatal("a rejected request must leave nothing behind")
	}
	id := f.assign(t, ContentCourse, f.course, f.group, nil, 3)
	if page, err := f.svc.List(ctx, f.otherOrg, pagination.Params{Limit: 50}); err != nil || len(page.Items) != 0 {
		t.Fatalf("other org list = %v, %v", page.Items, err)
	}
	if _, err := f.svc.Recipients(ctx, f.otherOrg, id, pagination.Params{Limit: 50}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other org recipients: %v", err)
	}
	if err := f.svc.Update(ctx, f.otherOrg, id, nil, 3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other org update: %v", err)
	}
	if err := f.svc.Delete(ctx, f.otherOrg, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other org delete: %v", err)
	}
}

// Completed / in progress / not started / overdue are counted per recipient, and the CSV carries the same rows.
func TestReport_StatesAndCSV(t *testing.T) {
	f, ctx := seed(t)
	future := time.Now().Add(48 * time.Hour)
	id := f.assign(t, ContentCourse, f.course, f.group, &future, 3)
	if _, err := f.pool.Exec(ctx, `INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)`, f.group, f.b); err != nil {
		t.Fatal(err)
	}
	if err := groups.EnrollInGroupCourses(ctx, f.pool, f.group, []string{f.b}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO module_progress (user_id, module_id, course_id, status, completed_at)
		SELECT $1, cm.id, cm.course_id, 'completed', now() FROM course_modules cm WHERE cm.course_id = $2`, f.a, f.course); err != nil {
		t.Fatal(err)
	}
	a, err := f.svc.Get(ctx, f.org, id)
	if err != nil || a.Recipients != 2 || a.Completed != 1 || a.NotStarted != 1 || a.Overdue != 0 {
		t.Fatalf("counts = %+v, %v", a, err)
	}
	// The deadline passes: only the learner who has not finished is overdue.
	if _, err := f.pool.Exec(ctx, `UPDATE content_assignments SET due_at = now() - interval '1 hour' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if a, _ = f.svc.Get(ctx, f.org, id); a.Overdue != 1 {
		t.Fatalf("overdue = %d, want 1", a.Overdue)
	}
	var buf bytes.Buffer
	if err := f.svc.ExportCSV(ctx, f.org, id, &buf); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 || !strings.Contains(buf.String(), "bob@"+testdomain.Domain+",not_started,0,1,yes") {
		t.Fatalf("csv = %q", buf.String())
	}
}

// A learner sees their own open assignments only, soonest due first; finished ones drop off.
func TestMyAssignments(t *testing.T) {
	f, ctx := seed(t)
	soon, later := time.Now().Add(24*time.Hour), time.Now().Add(72*time.Hour)
	f.assign(t, ContentPath, f.path, f.group, &later, 3)
	f.assign(t, ContentCourse, f.course, f.group, &soon, 3)
	mine, err := f.svc.MyAssignments(ctx, f.org, f.a)
	if err != nil || len(mine) != 2 || mine[0].ContentType != ContentCourse {
		t.Fatalf("mine = %+v, %v", mine, err)
	}
	if other, _ := f.svc.MyAssignments(ctx, f.org, f.b); len(other) != 0 {
		t.Fatalf("a non-recipient sees %+v", other)
	}
	if foreign, _ := f.svc.MyAssignments(ctx, f.otherOrg, f.a); len(foreign) != 0 {
		t.Fatalf("another org's view shows %+v", foreign)
	}
}

// The job notifies once per learner and kind: nothing before the window, nothing for a finished learner,
// nothing on a re-run, and an overdue notice after the deadline.
func TestReminders_IdempotentWindows(t *testing.T) {
	f, ctx := seed(t)
	due := time.Now().Add(48 * time.Hour)
	id := f.assign(t, ContentCourse, f.course, f.group, &due, 3)
	notices := func(kind string) int {
		return f.count(t, `SELECT count(*) FROM notifications WHERE type = $1 AND entity_id = $2`, kind, id)
	}
	run := func(now time.Time) int {
		n, err := f.rem.Run(ctx, now)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := run(time.Now().Add(-72 * time.Hour)); n != 0 {
		t.Fatalf("before the window sent %d", n)
	}
	if run(time.Now()) != 1 || run(time.Now()) != 0 || notices(NotifTypeDue) != 1 {
		t.Fatal("the reminder must go out exactly once")
	}
	if run(due.Add(time.Hour)) != 1 || run(due.Add(2*time.Hour)) != 0 || notices(NotifTypeOverdue) != 1 {
		t.Fatal("the overdue notice must go out exactly once")
	}
	if n := run(due.Add(30 * 24 * time.Hour)); n != 0 {
		t.Fatalf("a long-past deadline sent %d", n)
	}
}

func TestReminders_SkipsCompleted(t *testing.T) {
	f, ctx := seed(t)
	due := time.Now().Add(24 * time.Hour)
	f.assign(t, ContentCourse, f.course, f.group, &due, 3)
	if _, err := f.pool.Exec(ctx, `INSERT INTO module_progress (user_id, module_id, course_id, status, completed_at)
		SELECT $1, cm.id, cm.course_id, 'completed', now() FROM course_modules cm WHERE cm.course_id = $2`, f.a, f.course); err != nil {
		t.Fatal(err)
	}
	if n, err := f.rem.Run(ctx, time.Now()); err != nil || n != 0 {
		t.Fatalf("sent %d, %v", n, err)
	}
}
