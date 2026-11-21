package courses

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

const (
	kcKeySentinel         = "KEY-SENTINEL"
	kcExplanationSentinel = "EXPLANATION-SENTINEL"
)

var kcBody = "Intro\n\n```knowledge-check\n" + `{"questions":[{"id":"q1","type":"mcq","prompt":"Pick","options":[{"id":"a","text":"A"},{"id":"` + kcKeySentinel + `","text":"B"}],"correct":"` + kcKeySentinel + `","explanation":"` + kcExplanationSentinel + `"}]}` + "\n```\n\nOutro"

// kcFixture seeds a published, public course with one lesson carrying kcBody
// and an enrolled learner.
func kcFixture(t *testing.T) (h *Handler, orgID, learner, courseSlug, moduleID string) {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	orgID, _, courseID := seedCourseFixture(t, ctx, pool)
	var sectionID string
	if err := pool.QueryRow(ctx, `INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id`, courseID).Scan(&sectionID); err != nil {
		t.Fatalf("seed section: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO course_modules (course_id, section_id, title, type, position, content_body, knowledge_check)
		 VALUES ($1, $2, 'Lesson', 'notes', 0, $3, $4) RETURNING id`,
		courseID, sectionID, kcBody, `[{"id":"q1","type":"mcq","correct":"`+kcKeySentinel+`"}]`).Scan(&moduleID); err != nil {
		t.Fatalf("seed module: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('kc-learner@`+testdomain.Domain+`', 'L') RETURNING id`).Scan(&learner); err != nil {
		t.Fatalf("seed learner: %v", err)
	}
	for _, q := range []string{
		`UPDATE courses SET status = 'published', is_public = true WHERE id = $1`,
		`INSERT INTO enrollments (user_id, course_id) VALUES ('` + learner + `', $1)`,
	} {
		if _, err := pool.Exec(ctx, q, courseID); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	repo := NewRepo(pool)
	return &Handler{repo: repo, service: &Service{repo: repo}}, orgID, learner, "target-course", moduleID
}

func kcCall(t *testing.T, h http.HandlerFunc, method, route, orgID, userID, path, body string) (int, string) {
	t.Helper()
	r := chi.NewRouter()
	r.MethodFunc(method, route, h)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if userID != "" {
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: userID, OrgID: orgID}))
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

// Every learner-facing read of a lesson (module fetch, course tree, public
// tree, translations) serves the question but never its answer key or
// explanation; the body around the block is untouched.
func TestLessonReadsCarryNoKnowledgeCheckAnswerKey(t *testing.T) {
	h, orgID, learner, slug, moduleID := kcFixture(t)
	if _, err := h.repo.pool.Exec(context.Background(),
		`INSERT INTO module_translations (module_id, locale, content_body) VALUES ($1, 'hi', $2)`, moduleID, kcBody); err != nil {
		t.Fatalf("seed translation: %v", err)
	}
	var courseID string
	if err := h.repo.pool.QueryRow(context.Background(), `SELECT course_id FROM course_modules WHERE id = $1`, moduleID).Scan(&courseID); err != nil {
		t.Fatal(err)
	}

	reads := map[string]string{}
	for name, c := range map[string]struct {
		h           http.HandlerFunc
		route, path string
		user        string
	}{
		"module":       {h.GetModuleContent, "/api/modules/{moduleID}", "/api/modules/" + moduleID, learner},
		"tree":         {h.GetCourse, "/api/courses/{courseID}", "/api/courses/" + courseID, learner},
		"public tree":  {h.GetPublicCourseTree, "/api/public/courses/{slug}/tree", "/api/public/courses/" + slug + "/tree", ""},
		"translations": {h.ListModuleTranslations, "/api/modules/{moduleID}/translations", "/api/modules/" + moduleID + "/translations", learner},
		"public translations": {h.ListPublicModuleTranslations, "/api/public/courses/{slug}/modules/{moduleID}/translations",
			"/api/public/courses/" + slug + "/modules/" + moduleID + "/translations", ""},
	} {
		code, body := kcCall(t, c.h, http.MethodGet, c.route, orgID, c.user, c.path, "")
		if code != http.StatusOK {
			t.Fatalf("%s: %d %s", name, code, body)
		}
		reads[name] = body
	}
	for name, body := range reads {
		if strings.Contains(body, kcExplanationSentinel) || strings.Contains(body, `\"correct\"`) || strings.Contains(body, `"correct"`) {
			t.Errorf("%s leaks the answer key: %s", name, body)
		}
		// The sentinel is also an option id, so it appears once per block at most
		// as an option, never as the key.
		if n := strings.Count(body, kcKeySentinel); n > 1 {
			t.Errorf("%s repeats the answer id %d times: %s", name, n, body)
		}
		if !strings.Contains(body, `\"prompt\":\"Pick\"`) || !strings.Contains(body, "Outro") {
			t.Errorf("%s dropped the question or the lesson text: %s", name, body)
		}
	}
}

// A correct attempt returns the explanation withheld from the lesson body; a
// wrong one does not.
func TestCorrectCheckAttemptReturnsExplanation(t *testing.T) {
	h, orgID, learner, _, moduleID := kcFixture(t)
	submit := func(selected string) (string, string) {
		t.Helper()
		code, body := kcCall(t, h.RecordCheckAttempt, http.MethodPost, "/api/modules/{moduleID}/check-attempts", orgID, learner,
			"/api/modules/"+moduleID+"/check-attempts", `{"question_id":"q1","answer":{"selected":"`+selected+`"}}`)
		if code != http.StatusCreated {
			t.Fatalf("submit %s: %d %s", selected, code, body)
		}
		var out struct {
			Data struct {
				IsCorrect   bool   `json:"is_correct"`
				Explanation string `json:"explanation"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatal(err)
		}
		return map[bool]string{true: "correct", false: "wrong"}[out.Data.IsCorrect], out.Data.Explanation
	}
	if state, expl := submit("a"); state != "wrong" || expl != "" {
		t.Fatalf("wrong attempt = %s %q, want wrong with no explanation", state, expl)
	}
	if state, expl := submit(kcKeySentinel); state != "correct" || expl != kcExplanationSentinel {
		t.Fatalf("correct attempt = %s %q, want correct with the explanation", state, expl)
	}
}

// A learner who is not enrolled (and the lesson is not a free preview) cannot read its translations;
// the enrolled learner can.
func TestModuleTranslationsRequireLessonAccess(t *testing.T) {
	h, orgID, learner, _, moduleID := kcFixture(t)
	var stranger string
	if err := h.repo.pool.QueryRow(context.Background(), `INSERT INTO users (email, name) VALUES ('kc-stranger@`+testdomain.Domain+`', 'S') RETURNING id`).Scan(&stranger); err != nil {
		t.Fatalf("seed stranger: %v", err)
	}
	path := "/api/modules/" + moduleID + "/translations"
	if code, _ := kcCall(t, h.ListModuleTranslations, http.MethodGet, "/api/modules/{moduleID}/translations", orgID, stranger, path, ""); code == http.StatusOK {
		t.Fatalf("unenrolled learner read translations: status %d", code)
	}
	if code, body := kcCall(t, h.ListModuleTranslations, http.MethodGet, "/api/modules/{moduleID}/translations", orgID, learner, path, ""); code != http.StatusOK {
		t.Fatalf("enrolled learner: status %d body %s", code, body)
	}
}
