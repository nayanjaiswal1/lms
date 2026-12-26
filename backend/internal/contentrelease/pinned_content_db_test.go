package contentrelease_test

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/labs"
)

func cfgLabArchive(t *testing.T, setup, run string, maxResets int) release.Bundle {
	t.Helper()
	c := bundle.Course{Meta: canonical.CourseMeta{SchemaVersion: 1, Slug: "demo", Title: "Demo"}}
	c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindLab, Lab: &canonical.Lab{
		Common: canonical.Common{Kind: canonical.KindLab, IDKey: "demo/l1", Course: "demo", Section: "s", SectionTitle: "S",
			SectionPosition: 1, Title: "Lab", Position: 0, EstimatedMinutes: 10, Source: []string{"x"}},
		LabSpec: canonical.LabSpec{LabType: "terminal", Environment: "mindforge/lab-k8s:1.31", MaxDuration: 60, MaxResets: maxResets,
			SetupScript: setup, RunScript: run, Tasks: []canonical.Task{{IDKey: "t1", Title: "T", Points: 10, Description: "d", VerificationScript: "true"}}},
	}})
	tr, err := bundle.FromCanonical(c)
	require.NoError(t, err)
	b, err := release.Build(tr)
	require.NoError(t, err)
	return b
}

func TestSessionLabConfigIsPinnedToItsVersion(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()
	r1 := e.ingestLive(t, e.orgA, cfgLabArchive(t, "echo one", "run-one", 3))
	labID := canonical.ID(contentrelease.Namespace(e.orgA)+"demo/l1", "lab")
	var v1 string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&v1))
	var sid string
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, expires_at, release_id)
		VALUES ($1, $2, $3, $4, now() + interval '1 hour', $5) RETURNING id`, labID, v1, e.user, e.orgA, r1.ID).Scan(&sid))

	e.ingestLive(t, e.orgA, cfgLabArchive(t, "echo two", "run-two", 9))

	repo := labs.NewRepo(e.pool)
	live, err := repo.GetLab(ctx, labID, e.orgA)
	require.NoError(t, err)
	require.Contains(t, *live.SetupScript, "echo two", "lab_definitions is the current copy")

	session, err := repo.GetSession(ctx, sid, e.user)
	require.NoError(t, err)
	got, err := repo.GetLabForSession(ctx, session)
	require.NoError(t, err)
	require.Contains(t, *got.SetupScript, "echo one")
	require.Equal(t, "run-one", *got.RunScript)
	require.Equal(t, 3, got.MaxResets)

	var v2 string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&v2))
	fresh, err := repo.WithVersionConfig(ctx, e.pool, live, v2)
	require.NoError(t, err)
	require.Equal(t, 9, fresh.MaxResets)
}

func quizArchive(t *testing.T, correct map[string]string, keys ...string) release.Bundle {
	t.Helper()
	c := bundle.Course{Meta: canonical.CourseMeta{SchemaVersion: 1, Slug: "demo", Title: "Demo"}}
	var qs []canonical.Question
	for _, k := range keys {
		right := correct[k]
		qs = append(qs, canonical.Question{IDKey: k, Type: "mcq", Points: 5, Prompt: "Q " + k, Options: []canonical.QuizOption{
			{Text: "A", Correct: right == "a"}, {Text: "B", Correct: right == "b"}}})
	}
	c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindQuiz, Quiz: &canonical.Quiz{
		Common: canonical.Common{Kind: canonical.KindQuiz, IDKey: "demo/quiz", Course: "demo", Section: "s", SectionTitle: "S",
			SectionPosition: 1, Title: "Quiz", Position: 0, EstimatedMinutes: 10, Source: []string{"x"}},
		Questions: qs,
	}})
	tr, err := bundle.FromCanonical(c)
	require.NoError(t, err)
	b, err := release.Build(tr)
	require.NoError(t, err)
	return b
}

func TestQuizAttemptKeepsItsVersionAcrossActivation(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()
	e.ingestLive(t, e.orgA, quizArchive(t, map[string]string{"q1": "a", "q2": "a"}, "q1", "q2"))
	asmt := canonical.ID(contentrelease.Namespace(e.orgA)+"demo/quiz", "assessment")

	var attempt string
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO assessment_attempts (assessment_id, user_id, org_id, status, started_at)
		VALUES ($1, $2, $3, 'in_progress', now()) RETURNING id`, asmt, e.user, e.orgA).Scan(&attempt))
	_, err := e.pool.Exec(ctx, `INSERT INTO attempt_answers (attempt_id, assessment_question_id, question_id, max_points, answer)
		SELECT $1, id, question_id, points, '{"selected":["a"]}' FROM assessment_questions WHERE assessment_id=$2`, attempt, asmt)
	require.NoError(t, err)

	e.ingestLive(t, e.orgA, quizArchive(t, map[string]string{"q1": "b", "q3": "a"}, "q1", "q3"))

	repo := assessment.NewRepo(e.pool)
	rows, err := repo.ListAnswersForGrading(ctx, attempt)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	for _, r := range rows {
		ok, pts, err := assessment.GradeMCQ(r.Content, r.Answer, r.MaxPoints)
		require.NoError(t, err)
		require.True(t, ok, "%s graded against release 1's key", r.Title)
		require.Equal(t, 5.0, pts)
	}
	qs, err := repo.ListAttemptQuestions(ctx, attempt)
	require.NoError(t, err)
	require.Len(t, qs, 2, "resume shows the questions the attempt started with")

	live, err := repo.ListAssessmentQuestions(ctx, asmt, assessment.AssessmentQuestionFilter{})
	require.NoError(t, err)
	titles := []string{}
	for _, q := range live {
		titles = append(titles, q.Title)
	}
	sort.Strings(titles)
	require.Equal(t, []string{"Q q1", "Q q2", "Q q3"}, titles, "q2 has attempts so it stays; q3 was added")
	var liveKey string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT cv.content::text FROM assessment_questions aq JOIN question_versions cv ON cv.id=aq.version_id
		JOIN questions q ON q.id=aq.question_id WHERE aq.assessment_id=$1 AND q.title='Q q1'`, asmt).Scan(&liveKey))
	var c assessment.MCQContent
	require.NoError(t, json.Unmarshal([]byte(liveKey), &c))
	require.True(t, c.Options[1].IsCorrect, "new attempts see release 2's key")

	e.ingestLive(t, e.orgA, quizArchive(t, map[string]string{"q1": "b"}, "q1"))
	var n int
	var total float64
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*), (SELECT total_points FROM assessments WHERE id=$1) FROM assessment_questions WHERE assessment_id=$1`, asmt).Scan(&n, &total))
	require.Equal(t, 2, n, "q1 and the attempted q2 remain")
	require.Equal(t, 10.0, total)
}

func TestYankBlocksConcurrentSessionStart(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()
	r1 := e.ingestLive(t, e.orgA, cfgLabArchive(t, "echo one", "", 3))
	labID := canonical.ID(contentrelease.Namespace(e.orgA)+"demo/l1", "lab")
	var v1 string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&v1))

	yank, err := e.pool.Begin(ctx)
	require.NoError(t, err)
	_, err = yank.Exec(ctx, `UPDATE content_releases SET status='yanked' WHERE id=$1`, r1.ID)
	require.NoError(t, err)

	var wg sync.WaitGroup
	done := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := e.pool.Exec(ctx, `INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, expires_at, release_id)
			VALUES ($1, $2, $3, $4, now() + interval '1 hour', $5)`, labID, v1, e.user, e.orgA, r1.ID)
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("session insert did not wait for the in-flight yank (err=%v)", err)
	case <-time.After(500 * time.Millisecond):
	}
	require.NoError(t, yank.Commit(ctx))
	wg.Wait()
	require.ErrorContains(t, <-done, "not verified")
}

func TestPublishGroupsQuestionsUnderTheCourseAndKeepsOtherChoices(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()
	category := func(key string) string {
		var slug string
		require.NoError(t, e.pool.QueryRow(ctx, `SELECT c.slug FROM questions q JOIN question_categories c ON c.id=q.category_id
			WHERE q.org_id=$1 AND q.title=$2`, e.orgA, "Q "+key).Scan(&slug))
		return slug
	}
	e.ingestLive(t, e.orgA, quizArchive(t, map[string]string{"q1": "a", "q2": "a"}, "q1", "q2"))
	require.Equal(t, "demo", category("q1"))

	_, err := e.pool.Exec(ctx, `WITH c AS (INSERT INTO question_categories (org_id, name, slug) VALUES ($1, 'Mine', 'mine') RETURNING id)
		UPDATE questions SET category_id=(SELECT id FROM c) WHERE org_id=$1 AND title='Q q1'`, e.orgA)
	require.NoError(t, err)
	e.ingestLive(t, e.orgA, quizArchive(t, map[string]string{"q1": "b", "q2": "a", "q3": "a"}, "q1", "q2", "q3"))
	require.Equal(t, "mine", category("q1"))
	require.Equal(t, "demo", category("q3"))
}
