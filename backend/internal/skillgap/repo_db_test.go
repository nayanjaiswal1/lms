package skillgap

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// An org's own targets replace the seeded defaults for that goal only;
// evidence is the caller's own graded answers matched on tags case-insensitively;
// resources stay in the caller's org and skip completed courses.
func TestReportScopingAndOverride(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	one := func(dst *string, q string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, q, args...).Scan(dst); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	var orgA, orgB, me, other string
	one(&orgA, `INSERT INTO organizations (slug, name) VALUES ('sg-a', 'A') RETURNING id`)
	one(&orgB, `INSERT INTO organizations (slug, name) VALUES ('sg-b', 'B') RETURNING id`)
	one(&me, `INSERT INTO users (email, name) VALUES ($1, 'Me') RETURNING id`, "sg-me@"+testdomain.Domain)
	one(&other, `INSERT INTO users (email, name) VALUES ($1, 'Other') RETURNING id`, "sg-other@"+testdomain.Domain)

	// Default targets apply to an org with none; an org override replaces them.
	if ts, err := repo.Targets(ctx, orgA, "web_development"); err != nil || len(ts) != 6 {
		t.Fatalf("defaults: %v %v", ts, err)
	}
	exec(`INSERT INTO skill_targets (org_id, goal, skill, target_level) VALUES ($1, 'web_development', 'go', 4)`, orgA)
	if ts, _ := repo.Targets(ctx, orgA, "web_development"); len(ts) != 1 || ts[0].Skill != "go" || ts[0].Level != Expert {
		t.Fatalf("override: %v", ts)
	}
	if ts, _ := repo.Targets(ctx, orgB, "web_development"); len(ts) != 6 {
		t.Fatalf("other org must keep defaults: %v", ts)
	}
	if ts, _ := repo.Targets(ctx, orgA, "no_such_goal"); len(ts) != 0 {
		t.Fatalf("unknown goal: %v", ts)
	}

	// Evidence: 3 of 4 correct on a "Go"-tagged question for me; other user's answer ignored.
	var asmt, q, ver, aq string
	one(&asmt, `INSERT INTO assessments (org_id, title, slug, type, status, created_by) VALUES ($1, 'T', 't', 'coding', 'published', $2) RETURNING id`, orgA, me)
	one(&q, `INSERT INTO questions (org_id, type, title, difficulty, tags, created_by) VALUES ($1, 'coding', 'Q', 'advanced', ARRAY['Go'], $2) RETURNING id`, orgA, me)
	one(&ver, `INSERT INTO question_versions (question_id, version, content, created_by) VALUES ($1, 1, '{}', $2) RETURNING id`, q, me)
	one(&aq, `INSERT INTO assessment_questions (assessment_id, question_id, version_id, position) VALUES ($1, $2, $3, 0) RETURNING id`, asmt, q, ver)
	attemptNo := map[string]int{}
	answer := func(user string, correct bool, n int) {
		for i := 0; i < n; i++ {
			var att string
			attemptNo[user]++
			one(&att, `INSERT INTO assessment_attempts (assessment_id, user_id, org_id, attempt_number, status) VALUES ($1, $2, $3, $4, 'evaluated') RETURNING id`, asmt, user, orgA, attemptNo[user])
			exec(`INSERT INTO attempt_answers (attempt_id, assessment_question_id, question_id, is_correct) VALUES ($1, $2, $3, $4)`, att, aq, q, correct)
		}
	}
	answer(me, true, 3)
	answer(me, false, 1)
	answer(other, true, 10)
	ev, err := repo.Evidence(ctx, me, orgA, []string{"go"})
	if err != nil || ev["go"] != (Evidence{Correct: 3, Total: 4}) {
		t.Fatalf("evidence: %v %v", ev, err)
	}

	// Resources: the advanced "Go" problem in a published assessment is offered
	// to orgA only; a completed course is skipped, an open one listed.
	var open, done string
	one(&open, `INSERT INTO courses (org_id, creator_id, title, slug, tags, status) VALUES ($1, $2, 'Open Go', 'open-go', ARRAY['GO'], 'published') RETURNING id`, orgA, me)
	one(&done, `INSERT INTO courses (org_id, creator_id, title, slug, tags, status) VALUES ($1, $2, 'Done Go', 'done-go', ARRAY['go'], 'published') RETURNING id`, orgA, me)
	exec(`INSERT INTO enrollments (user_id, course_id, completed_at) VALUES ($1, $2, now())`, me, done)
	res, err := repo.Resources(ctx, me, orgA, "go", Advanced)
	if err != nil || len(res) != 2 || res[0].ID != open || res[0].EstMinutes != defaultCourseMinutes || res[1].Kind != "problem" || res[1].ID != asmt {
		t.Fatalf("resources: %+v %v", res, err)
	}
	if res, _ := repo.Resources(ctx, me, orgB, "go", Advanced); len(res) != 0 {
		t.Fatalf("cross-org leak: %+v", res)
	}
}
