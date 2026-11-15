package assessment

import (
	"context"
	"testing"
)

// Questions are snapshotted through assessment_questions.version_id ->
// question_versions; a reader on any other table silently drops every question
// and Start attempt answers "Add at least one question first."
func TestListAssessmentQuestions_ReadsQuestionVersions(t *testing.T) {
	f := newMentorFixture(t)
	ctx := context.Background()
	var asmt, q, ver string
	one := func(dst *string, sql string, args ...any) {
		t.Helper()
		if err := f.pool.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("seed %q: %v", sql, err)
		}
	}
	one(&asmt, `INSERT INTO assessments (org_id, title, slug, type, created_by) VALUES ($1, 'Quiz', 'quiz', 'coding', $2) RETURNING id`, f.orgID, f.instructor)
	one(&q, `INSERT INTO questions (org_id, type, title, created_by) VALUES ($1, 'coding', 'Q', $2) RETURNING id`, f.orgID, f.instructor)
	one(&ver, `INSERT INTO question_versions (question_id, version, content, created_by) VALUES ($1, 1, '{}', $2) RETURNING id`, q, f.instructor)
	if _, err := f.pool.Exec(ctx, `INSERT INTO assessment_questions (assessment_id, question_id, version_id, position) VALUES ($1, $2, $3, 0)`, asmt, q, ver); err != nil {
		t.Fatalf("seed aq: %v", err)
	}
	got, err := NewRepo(f.pool).ListAssessmentQuestions(ctx, asmt, AssessmentQuestionFilter{})
	if err != nil || len(got) != 1 || got[0].VersionID != ver {
		t.Fatalf("got %+v err=%v, want 1 question with version %s", got, err, ver)
	}
}
