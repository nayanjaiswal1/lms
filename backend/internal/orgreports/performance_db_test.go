package orgreports

import (
	"fmt"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdomain"
)

func TestPerformance_SolveRatePerLearnerAndScope(t *testing.T) {
	f, ctx := seed(t)
	id := func(q string, args ...any) (out string) {
		t.Helper()
		if err := f.svc.pool.QueryRow(ctx, q+" RETURNING id::text", args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	now := time.Now()
	people := func(org, prefix string, n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = id(`INSERT INTO users (email, name) VALUES ($1 || '@' || $2, $1)`, fmt.Sprintf("%s%d", prefix, i), testdomain.Domain)
			id(`INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', 'active')`, org, out[i])
		}
		return out
	}
	ours, theirs := people(f.org, "ours", 5), people(f.otherOrg, "theirs", 5)
	question := func(org, title string, learners []string, tries, solvers int, at time.Time) {
		quiz := id(`INSERT INTO assessments (org_id, title, slug, type, status, pass_percentage, max_attempts, created_by) VALUES ($1, $2, $2, 'mcq', 'published', 50, 9, $3)`, org, title, learners[0])
		q := id(`INSERT INTO questions (org_id, type, title, created_by) VALUES ($1, 'mcq', $2, $3)`, org, title, learners[0])
		version := id(`INSERT INTO question_versions (question_id, version, content, created_by) VALUES ($1, 1, '{}', $2)`, q, learners[0])
		aq := id(`INSERT INTO assessment_questions (assessment_id, question_id, version_id) VALUES ($1, $2, $3)`, quiz, q, version)
		for i, user := range learners {
			for try := range tries {
				attempt := id(`INSERT INTO assessment_attempts (assessment_id, user_id, org_id, attempt_number, status, submitted_at) VALUES ($1, $2, $3, $4, 'evaluated', $5)`, quiz, user, org, try+1, at)
				id(`INSERT INTO attempt_answers (attempt_id, assessment_question_id, question_id, version_id, is_correct) VALUES ($1, $2, $3, $4, $5)`, attempt, aq, q, version, i < solvers && try == tries-1)
			}
		}
	}
	recent := now.AddDate(0, 0, -1)
	question(f.org, "medium", ours, 3, 3, recent)
	question(f.org, "hard", ours, 1, 1, recent)
	question(f.org, "too-few", ours[:4], 2, 0, recent)
	question(f.org, "old", ours, 1, 0, now.AddDate(0, 0, -40))
	question(f.otherOrg, "foreign", theirs, 1, 0, recent)

	p, err := f.svc.Performance(ctx, f.org, now.AddDate(0, 0, -30), now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Questions) != 2 || p.Questions[0].Title != "hard" || p.Questions[1].Title != "medium" {
		t.Fatalf("questions: %+v", p.Questions)
	}
	if q := p.Questions[1]; q.Tried != 5 || q.Solved != 3 {
		t.Fatalf("retries must count each learner once: %+v", q)
	}
	if len(p.Courses) != 1 || p.Courses[0].CourseID != f.course || p.Courses[0].Enrolled != 1 {
		t.Fatalf("courses: %+v", p.Courses)
	}
}
