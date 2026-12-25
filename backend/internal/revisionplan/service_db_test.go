package revisionplan

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type noopJob struct{}

func (noopJob) Handle(context.Context, jobs.Job) error { return nil }

func TestPlanNeedsAFinishedCourseAndReplacesTheOldOne(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	reg := jobs.NewRegistry()
	reg.Register(jobs.HandlerLLM, noopJob{})
	repo := NewRepo(pool)
	svc := NewService(repo, pool, reg)

	var orgID, userID, courseID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('plan-org', 'Plan') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('plan@`+testdomain.Domain+`', 'P') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Plan course', 'plan-c') RETURNING id`, orgID, userID).Scan(&courseID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Generate(ctx, userID, courseID, orgID); !errors.Is(err, ErrCourseNotComplete) {
		t.Fatalf("empty course: got %v, want ErrCourseNotComplete", err)
	}
	if _, err := pool.Exec(ctx, `WITH s AS (INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id),
		m AS (INSERT INTO course_modules (course_id, section_id, title, type, position)
		      SELECT $1, s.id, 'M' || n, 'notes', n FROM s, generate_series(0, 1) n RETURNING id, position)
		INSERT INTO module_progress (user_id, module_id, course_id, status)
		SELECT $2, m.id, $1, 'completed' FROM m WHERE position = 0`, courseID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Generate(ctx, userID, courseID, orgID); !errors.Is(err, ErrCourseNotComplete) {
		t.Fatalf("half done: got %v, want ErrCourseNotComplete", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO module_progress (user_id, module_id, course_id, status)
		SELECT $2, id, $1, 'completed' FROM course_modules WHERE course_id = $1 AND position = 1`, courseID, userID); err != nil {
		t.Fatal(err)
	}
	plan, err := svc.Generate(ctx, userID, courseID, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkFailed(ctx, plan.ID, "model down"); err != nil {
		t.Fatal(err)
	}
	again, err := svc.Generate(ctx, userID, courseID, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != plan.ID || again.Status != StatusGenerating || again.GenerationError != nil {
		t.Fatalf("a retry must reuse the plan with the old error cleared, got %+v", again)
	}
	for _, title := range []string{"Old", "New"} {
		if err := repo.ReplaceTopics(ctx, plan.ID, []Topic{{Title: title, Priority: 1}}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.Get(ctx, userID, courseID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusReady || len(got.Topics) != 1 || got.Topics[0].Title != "New" {
		t.Fatalf("got %s with topics %+v, want only the newest topics", got.Status, got.Topics)
	}
}
