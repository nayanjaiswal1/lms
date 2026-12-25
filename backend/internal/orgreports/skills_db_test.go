package orgreports

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSkills_MonthsScopeAndPaging(t *testing.T) {
	f, ctx := seed(t)
	id := func(q string, args ...any) (out string) {
		t.Helper()
		if err := f.svc.pool.QueryRow(ctx, q+" RETURNING id::text", args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	now := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	quizzes := 0
	answer := func(org, user, submitted string, shown bool, tags []string, correct, wrong int) {
		t.Helper()
		quizzes++
		quiz := id(`INSERT INTO assessments (org_id, title, slug, type, status, pass_percentage, max_attempts, created_by, show_results)
			VALUES ($1, 'Q', 'skill-quiz-' || $2::int, 'mcq', 'published', 50, 3, $3, $4)`, org, quizzes, user, shown)
		attempt := id(`INSERT INTO assessment_attempts (assessment_id, user_id, org_id, status, submitted_at) VALUES ($1, $2, $3, 'evaluated', $4)`, quiz, user, org, submitted)
		for i := range correct + wrong {
			q := id(`INSERT INTO questions (org_id, type, title, tags, created_by) VALUES ($1, 'mcq', 'q', $2, $3)`, org, tags, user)
			version := id(`INSERT INTO question_versions (question_id, version, content, created_by) VALUES ($1, 1, '{}', $2)`, q, user)
			aq := id(`INSERT INTO assessment_questions (assessment_id, question_id, version_id, position) VALUES ($1, $2, $3, $4)`, quiz, q, version, i)
			id(`INSERT INTO attempt_answers (attempt_id, assessment_question_id, question_id, version_id, is_correct) VALUES ($1, $2, $3, $4, $5)`, attempt, aq, q, version, i < correct)
		}
	}
	answer(f.org, f.l1, "2025-12-31T23:59:59Z", true, []string{"go"}, 5, 0)
	answer(f.org, f.l1, "2026-01-01T00:00:00Z", true, []string{"Go", "go"}, 2, 3)
	answer(f.org, f.l1, "2026-02-10T00:00:00Z", true, []string{"go"}, 1, 0)
	answer(f.org, f.l1, "2026-03-19T00:00:00Z", true, []string{"go", "sql"}, 4, 1)
	answer(f.org, f.l2, "2026-03-19T00:00:00Z", false, []string{"sql"}, 0, 1)
	var foreign string
	if err := f.svc.pool.QueryRow(ctx, `SELECT user_id::text FROM org_members WHERE org_id = $1`, f.otherOrg).Scan(&foreign); err != nil {
		t.Fatal(err)
	}
	answer(f.otherOrg, foreign, "2026-03-19T00:00:00Z", true, []string{"go"}, 0, 5)

	page, err := f.svc.OrgSkills(ctx, f.org, SkillFilter{Months: 3}, "", 1, now)
	if err != nil || len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("first page %+v, %v", page, err)
	}
	g := page.Items[0]
	if g.Skill != "go" || g.Learners != 1 || g.Answers != 11 || g.Correct != 7 || len(g.Points) != 3 {
		t.Fatalf("go: %+v", g)
	}
	if g.Points[0].Answers != 5 || g.Points[1].Answers != 1 || g.Points[2].Correct != 4 {
		t.Fatalf("answers landed in the wrong months: %+v", g.Points)
	}
	if g.ChangePoints == nil || *g.ChangePoints != 40 {
		t.Fatalf("change must compare January (40%%) with March (80%%), got %v", g.ChangePoints)
	}
	next, err := f.svc.OrgSkills(ctx, f.org, SkillFilter{Months: 3}, page.NextCursor, 1, now)
	if err != nil || len(next.Items) != 1 || next.NextCursor != "" || next.Items[0].Skill != "sql" || next.Items[0].Learners != 2 {
		t.Fatalf("second page %+v, %v", next, err)
	}
	if next.Items[0].ChangePoints != nil {
		t.Fatalf("one month of answers has no change, got %d", *next.Items[0].ChangePoints)
	}

	if got, err := f.svc.OrgSkills(ctx, f.org, SkillFilter{Months: 3, UserID: f.l2}, "", 50, now); err != nil || got.Learner != "=SUM(1)" || len(got.Items) != 1 {
		t.Fatalf("learner filter %+v, %v", got, err)
	}
	if got, err := f.svc.OrgSkills(ctx, f.org, SkillFilter{Months: 3, GroupID: f.group}, "", 50, now); err != nil || len(got.Items) != 2 || got.Items[1].Learners != 1 {
		t.Fatalf("group filter %+v, %v", got, err)
	}
	for name, flt := range map[string]SkillFilter{"group": {Months: 3, GroupID: f.otherGroup}, "learner": {Months: 3, UserID: foreign}} {
		if _, err := f.svc.OrgSkills(ctx, f.org, flt, "", 50, now); !errors.Is(err, ErrNotFound) {
			t.Fatalf("another org's %s must be not found, got %v", name, err)
		}
	}

	if got, err := f.svc.MySkills(ctx, f.org, f.l1, 3, "", 50, now); err != nil || len(got.Items) != 2 || got.Items[1].Answers != 5 {
		t.Fatalf("own skills %+v, %v", got, err)
	}
	if got, err := f.svc.MySkills(ctx, f.org, f.l2, 3, "", 50, now); err != nil || len(got.Items) != 0 {
		t.Fatalf("answers of an assessment with hidden results leaked: %+v, %v", got, err)
	}

	var buf bytes.Buffer
	if err := WriteSkillsCSV(&buf, func(cursor string) (SkillPage, error) {
		return f.svc.OrgSkills(ctx, f.org, SkillFilter{Months: 3}, cursor, 1, now)
	}); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(buf.String()), "\n"); len(lines) != 5 || lines[3] != "go,2026-03,5,4,80.00" || !strings.HasPrefix(lines[4], "sql,2026-03,6,4,") {
		t.Fatalf("csv must hold every page: %q", lines)
	}
}
