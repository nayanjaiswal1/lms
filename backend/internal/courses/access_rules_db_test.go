package courses

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestAccessRules(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	svc := NewService(repo, nil, nil, nil, nil, nil)
	orgID, creatorID, courseID := seedCourseFixture(t, ctx, pool)
	id := func(sql string, args ...any) string {
		t.Helper()
		var v string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
			t.Fatalf("seed: %v", err)
		}
		return v
	}
	learner := id(`INSERT INTO users (email, name) VALUES ('drip@` + testdomain.Domain + `', 'L') RETURNING id`)
	basics := id(`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Basics', 'basics') RETURNING id`, orgID, creatorID)
	id(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2) RETURNING id`, learner, courseID)

	minutes := 5
	if _, err := repo.ImportLessons(ctx, orgID, courseID, []ImportLesson{
		{Section: "One", Title: "First", Content: "a", EstimatedMinutes: &minutes}, {Section: "one", Title: "Second", Content: "b"}, {Section: "Two", Title: "Third", Content: "c"},
	}, false); err != nil {
		t.Fatal(err)
	}
	count := func() string {
		return id(`SELECT count(*)::text FROM course_modules WHERE course_id = $1`, courseID)
	}
	if n := count(); n != "0" {
		t.Fatalf("a dry run saved %s lessons", n)
	}
	res, err := repo.ImportLessons(ctx, orgID, courseID, []ImportLesson{
		{Section: "One", Title: "First", Content: "a", EstimatedMinutes: &minutes}, {Section: "one", Title: "Second", Content: "b"}, {Section: "Two", Title: "Third", Content: "c"},
	}, true)
	if err != nil || len(res.NewSections) != 2 || count() != "3" {
		t.Fatalf("import = %+v, %v, %s lessons", res, err, count())
	}
	module := func(title string) string {
		return id(`SELECT id FROM course_modules WHERE course_id = $1 AND title = $2`, courseID, title)
	}
	first, second, third := module("First"), module("Second"), module("Third")
	days := 7
	var invalid ValidationError
	if err := repo.SetAccessRules(ctx, orgID, courseID, nil, []ModuleAccess{{ModuleID: first, RequiresModuleID: &third}}); !errors.As(err, &invalid) {
		t.Fatalf("a lesson depended on a later one: %v", err)
	}
	if err := repo.SetAccessRules(ctx, orgID, courseID, nil, []ModuleAccess{{ModuleID: second, RequiresModuleID: &first}, {ModuleID: third, UnlockAfterDays: &days}}); err != nil {
		t.Fatal(err)
	}

	access := func(moduleID string) error {
		_, err := svc.CheckModuleAccess(ctx, orgID, learner, moduleID)
		return err
	}
	var locked ModuleLockedError
	if err := access(second); !errors.As(err, &locked) || locked.BlockingModuleID != first {
		t.Fatalf("lesson prerequisite: %v", err)
	}
	if err := access(third); !errors.As(err, &locked) || locked.UnlocksAt == nil {
		t.Fatalf("drip lesson: %v", err)
	}
	if err := access(first); err != nil {
		t.Fatalf("first lesson: %v", err)
	}
	if _, _, err := svc.CompleteModule(ctx, learner, orgID, first, courseID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE enrollments SET enrolled_at = now() - interval '8 days' WHERE user_id = $1`, learner); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(access(second), access(third)); err != nil {
		t.Fatalf("after the first lesson and 8 days: %v", err)
	}

	tree, err := repo.GetCourseTree(ctx, orgID, learner, courseID)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.LockPublicTree(ctx, &tree); err != nil {
		t.Fatal(err)
	}
	if m := tree.Sections[1].Modules[0]; !m.Locked || m.ContentBody != nil {
		t.Fatalf("a guest can read a drip lesson: %+v", m)
	}

	if err := repo.SetAccessRules(ctx, orgID, courseID, []string{basics}, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetAccessRules(ctx, orgID, basics, []string{courseID}, nil); !errors.As(err, &invalid) {
		t.Fatalf("a prerequisite cycle was saved: %v", err)
	}
	if err := access(first); !errors.As(err, &locked) {
		t.Fatalf("course prerequisite: %v", err)
	}
	id(`INSERT INTO enrollments (user_id, course_id, completed_at) VALUES ($1, $2, now()) RETURNING id`, learner, basics)
	if err := access(first); err != nil {
		t.Fatalf("after finishing the prerequisite: %v", err)
	}

	if err := repo.SetAccessRules(ctx, orgID, courseID, []string{basics}, []ModuleAccess{{ModuleID: second, RequiresModuleID: &first, UnlockAfterDays: &days}}); err != nil {
		t.Fatal(err)
	}
	fork, err := repo.ForkCourse(ctx, orgID, courseID, creatorID, "Copy", "copy")
	if err != nil {
		t.Fatal(err)
	}
	rules, err := repo.GetAccessRules(ctx, orgID, fork.ID)
	if err != nil || len(rules.Prerequisites) != 1 || len(rules.Modules) != 1 || rules.Modules[0].RequiresModuleID == nil || *rules.Modules[0].RequiresModuleID == first {
		t.Fatalf("copied rules = %+v, %v", rules, err)
	}
}
