package assessment

import (
	"context"
	"fmt"
	"testing"

	"github.com/nayanjaiswal1/kit/pagination"
)

func TestListResultsForUser_OneRowPerQuizWithItsSource(t *testing.T) {
	f := newMentorFixture(t)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := f.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed %q: %v", sql, err)
		}
	}
	one := func(sql string, args ...any) string {
		t.Helper()
		var id string
		if err := f.pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("seed %q: %v", sql, err)
		}
		return id
	}
	student := mentorSeedUser(t, f.pool, f.orgID, "learner", "results-student")
	other := mentorSeedUser(t, f.pool, f.orgID, "learner", "results-other")
	quiz := func(slug string) string {
		return one(`INSERT INTO assessments (org_id, title, slug, created_by) VALUES ($1, $2, $2, $3) RETURNING id`, f.orgID, slug, f.instructor)
	}
	attempt := func(quizID, userID string, n, pct, minutesAgo int) {
		exec(`INSERT INTO assessment_attempts (assessment_id, user_id, org_id, attempt_number, status, percentage, passed, evaluated_at)
		      VALUES ($1, $2, $3, $4, 'evaluated', $5, $6, now() - make_interval(mins => $7))`, quizID, userID, f.orgID, n, pct, pct >= 60, minutesAgo)
	}

	course := one(`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'SQL', 'sql') RETURNING id`, f.orgID, f.instructor)
	section := one(`INSERT INTO course_sections (course_id, title) VALUES ($1, 'Basics') RETURNING id`, course)
	inCourse, inGroup, direct := quiz("in-course"), quiz("in-group"), quiz("direct")
	exec(`INSERT INTO course_modules (course_id, section_id, title, type, assessment_id) VALUES ($1, $2, 'Quiz', 'assessment', $3)`, course, section, inCourse)

	mine := one(`INSERT INTO paths (name, slug, org_id) VALUES ('Backend', 'backend', $1) RETURNING id`, f.orgID)
	notMine := one(`INSERT INTO paths (name, slug, org_id) VALUES ('Hidden', 'hidden', $1) RETURNING id`, f.orgID)
	for i, id := range []string{mine, notMine} {
		exec(`INSERT INTO path_items (path_id, title, topic_key, resource_type, resource_id) VALUES ($1, 'SQL', $2, 'course', $3)`, id, fmt.Sprintf("sql-%d", i), course)
	}
	exec(`INSERT INTO user_paths (user_id, path_id) VALUES ($1, $2), ($3, $4)`, student, mine, other, notMine)

	exec(`INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'student')`, f.groupA, student)
	exec(`INSERT INTO content_assignments (content_type, content_id, assignee_type, assignee_id) VALUES ('assessment', $1, 'group', $2), ('assessment', $3, 'group', $4)`,
		inGroup, f.groupA, direct, f.groupB)

	for n := 1; n <= 6; n++ {
		attempt(inCourse, student, n, n*10, 20-n)
	}
	attempt(inGroup, student, 1, 80, 30)
	attempt(direct, student, 1, 40, 40)
	attempt(direct, other, 1, 100, 1)

	repo := NewRepo(f.pool)
	first, err := repo.ListResultsForUser(ctx, f.orgID, student, pagination.Params{Limit: 2})
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if len(first.Items) != 2 || first.NextCursor == "" {
		t.Fatalf("first page = %d items, cursor %q; want 2 and a cursor", len(first.Items), first.NextCursor)
	}
	c := first.Items[0]
	if c.AssessmentID != inCourse || c.AttemptCount != 6 || c.BestPercentage != 60 || !c.Passed {
		t.Errorf("course quiz = %+v, want 6 attempts, best 60, passed", c)
	}
	if len(c.Attempts) != resultAttemptsShown || c.Attempts[0].Percentage != 20 || c.Attempts[4].Percentage != 60 {
		t.Errorf("attempts = %+v, want the latest five, oldest first", c.Attempts)
	}
	if c.Source.Type != ResultSourceCourse || *c.Source.Slug != "sql" || c.Source.Path == nil || c.Source.Path.Slug != "backend" {
		t.Errorf("course source = %+v, want sql in the student's own path", c.Source)
	}
	if g := first.Items[1]; g.Source.Type != ResultSourceGroup || *g.Source.ID != f.groupA {
		t.Errorf("group source = %+v, want group A", g.Source)
	}

	at, id, err := pagination.DecodeCursor(first.NextCursor, "test")
	if err != nil {
		t.Fatalf("cursor: %v", err)
	}
	second, err := repo.ListResultsForUser(ctx, f.orgID, student, pagination.Params{Limit: 2, After: &at, AfterID: id})
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if len(second.Items) != 1 || second.NextCursor != "" {
		t.Fatalf("second page = %+v, want the last quiz only", second)
	}
	if d := second.Items[0]; d.Source.Type != ResultSourceDirect || d.AttemptCount != 1 || d.BestPercentage != 40 {
		t.Errorf("direct quiz = %+v, want no group the student is not in and only their own attempt", d)
	}
}
