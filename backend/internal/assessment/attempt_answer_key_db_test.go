package assessment

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
)

const (
	keySentinel         = "ANSWER-KEY-SENTINEL"
	explanationSentinel = "EXPLANATION-SENTINEL"
)

// answerKeyFixture seeds an MCQ assessment (show_results on) and one attempt
// of a learner in the given status, with the answer rows CreateAttempt seeds.
func answerKeyFixture(t *testing.T, status string) (h *Handler, f mentorFixture, learner, attempt string) {
	t.Helper()
	f = newMentorFixture(t)
	ctx := context.Background()
	one := func(dst *string, q string, args ...any) {
		t.Helper()
		if err := f.pool.QueryRow(ctx, q, args...).Scan(dst); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	content := `{"prompt":"Pick","multiple":false,"options":[{"id":"a","text":"A"},{"id":"` + keySentinel + `","text":"B","is_correct":true}],"explanation":"` + explanationSentinel + `"}`
	var asmt, q, ver, aq string
	one(&asmt, `INSERT INTO assessments (org_id, title, slug, type, show_results, created_by) VALUES ($1, 'Quiz', 'quiz', 'mcq', true, $2) RETURNING id`, f.orgID, f.instructor)
	one(&q, `INSERT INTO questions (org_id, type, title, created_by) VALUES ($1, 'mcq', 'Q', $2) RETURNING id`, f.orgID, f.instructor)
	one(&ver, `INSERT INTO question_versions (question_id, version, content, created_by) VALUES ($1, 1, $2, $3) RETURNING id`, q, content, f.instructor)
	one(&aq, `INSERT INTO assessment_questions (assessment_id, question_id, version_id, position) VALUES ($1, $2, $3, 0) RETURNING id`, asmt, q, ver)
	learner = mentorSeedUser(t, f.pool, f.orgID, "learner", "kc")
	one(&attempt, `INSERT INTO assessment_attempts (assessment_id, user_id, org_id, status) VALUES ($1, $2, $3, $4) RETURNING id`, asmt, learner, f.orgID, status)
	if _, err := f.pool.Exec(ctx, `INSERT INTO attempt_answers (attempt_id, assessment_question_id, question_id, max_points) VALUES ($1, $2, $3, 1)`, attempt, aq, q); err != nil {
		t.Fatalf("seed answer row: %v", err)
	}
	repo := NewRepo(f.pool)
	return &Handler{repo: repo, service: NewService(repo, nil, nil, nil), pool: f.pool}, f, learner, attempt
}

func (f mentorFixture) get(t *testing.T, h http.HandlerFunc, route, userID, path string) string {
	t.Helper()
	r := chi.NewRouter()
	r.Get(route, h)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: userID, OrgID: f.orgID}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", path, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

// Fetching the quiz to take it exposes no correct flag and no explanation.
func TestQuizFetchBeforeSubmitHasNoAnswerKey(t *testing.T) {
	h, f, learner, attempt := answerKeyFixture(t, AttemptInProgress)
	body := f.get(t, h.ResumeAttempt, "/api/attempts/{attemptID}", learner, "/api/attempts/"+attempt)
	for _, leak := range []string{"is_correct", "explanation", "correct"} {
		if strings.Contains(body, leak) {
			t.Fatalf("quiz fetch leaks %q: %s", leak, body)
		}
	}
	if !strings.Contains(body, keySentinel) {
		t.Fatalf("the option id itself is served (it is the answer value): %s", body)
	}
}

// The result endpoint of an attempt still being taken must not hand out the
// review (correct answers + explanations); once submitted it does.
func TestAttemptResultReviewOnlyAfterSubmit(t *testing.T) {
	for status, wantReview := range map[string]bool{
		AttemptCreated: false, AttemptInProgress: false, AttemptSubmitted: true, AttemptEvaluated: true,
	} {
		h, f, learner, attempt := answerKeyFixture(t, status)
		body := f.get(t, h.GetAttemptResult, "/api/attempts/{attemptID}/result", learner, "/api/attempts/"+attempt+"/result")
		if got := strings.Contains(body, explanationSentinel); got != wantReview {
			t.Fatalf("status %s: review served = %v, want %v: %s", status, got, wantReview, body)
		}
	}
}
