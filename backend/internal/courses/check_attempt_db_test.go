package courses

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// TestInsertCheckAttemptKeepsHistory: the first submit creates the module's
// knowledge-check assessment and question; every later submit (same question,
// same student) adds another answer instead of failing on the per-attempt key;
// a passed question is reported once; a changed lesson spec re-versions the
// question instead of creating a second one.
func TestInsertCheckAttemptKeepsHistory(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	orgID, _, courseID := seedCourseFixture(t, ctx, pool)

	var sectionID, moduleID, studentID string
	if err := pool.QueryRow(ctx, `INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id`, courseID).Scan(&sectionID); err != nil {
		t.Fatalf("seed section: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO course_modules (course_id, section_id, title, type, position, content_body, knowledge_check)
		 VALUES ($1, $2, 'Lesson', 'notes', 0, 'x', '[{"id":"q1","type":"mcq","correct":"b"}]') RETURNING id`,
		courseID, sectionID).Scan(&moduleID); err != nil {
		t.Fatalf("seed module: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('kc-student@`+testdomain.Domain+`', 'S') RETURNING id`).Scan(&studentID); err != nil {
		t.Fatalf("seed student: %v", err)
	}

	spec := KnowledgeCheckQuestion{ID: "q1", Type: "mcq", Correct: "b"}
	submit := func(selected string, correct bool, spec KnowledgeCheckQuestion) {
		t.Helper()
		a, err := repo.InsertCheckAttempt(ctx, LessonCheckAttempt{
			OrgID: orgID, UserID: studentID, ModuleID: moduleID, QuestionID: spec.ID, QuestionType: spec.Type,
			Answer: json.RawMessage(`{"selected":"` + selected + `"}`), IsCorrect: correct,
		}, spec)
		if err != nil {
			t.Fatalf("submit %q: %v", selected, err)
		}
		if a.ID == "" || a.ID == "00000000-0000-0000-0000-000000000000" {
			t.Fatalf("submit %q recorded no answer: %+v", selected, a)
		}
	}
	submit("a", false, spec)
	submit("b", true, spec)
	submit("b", true, KnowledgeCheckQuestion{ID: "q1", Type: "mcq", Correct: "c"})

	var answers, questions, versions int
	if err := pool.QueryRow(ctx,
		`SELECT (SELECT count(*) FROM attempt_answers aa JOIN assessment_attempts aat ON aat.id = aa.attempt_id
		          JOIN assessments a ON a.id = aat.assessment_id
		          WHERE a.parent_id = $1 AND a.type = 'knowledge_check' AND aat.user_id = $2),
		        (SELECT count(*) FROM assessment_questions aq JOIN assessments a ON a.id = aq.assessment_id WHERE a.parent_id = $1),
		        (SELECT count(*) FROM question_versions qv JOIN assessment_questions aq ON aq.question_id = qv.question_id
		          JOIN assessments a ON a.id = aq.assessment_id WHERE a.parent_id = $1)`,
		moduleID, studentID).Scan(&answers, &questions, &versions); err != nil {
		t.Fatalf("count history: %v", err)
	}
	if answers != 3 || questions != 1 || versions != 2 {
		t.Fatalf("answers=%d questions=%d versions=%d, want 3/1/2", answers, questions, versions)
	}

	passed, err := repo.GetPassedQuestionIDs(ctx, studentID, moduleID)
	if err != nil || len(passed) != 1 || passed[0] != "q1" {
		t.Fatalf("passed = %v, %v; want [q1]", passed, err)
	}
}
