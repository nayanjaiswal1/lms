package paths

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
)

type noopJob struct{}

func (noopJob) Handle(context.Context, jobs.Job) error { return nil }

func newGenService(t *testing.T) (*Service, string) {
	t.Helper()
	pool := testdb.New(t)
	repo := NewRepo(pool)
	reg := jobs.NewRegistry()
	reg.Register(jobs.HandlerLLM, noopJob{})
	return NewService(repo, pool, reg), seedRoadmapUser(t, context.Background(), repo, "gen")
}

// The daily cap holds under the advisory lock: once the user has maxGenerationsPerDay jobs, Generate
// refuses and leaves no roadmap shell behind.
func TestGenerateDailyLimit(t *testing.T) {
	svc, user := newGenService(t)
	ctx := context.Background()
	for i := 0; i < maxGenerationsPerDay; i++ {
		if _, err := svc.Generate(ctx, user, nil, GenerateRequest{GoalDescription: "learn go"}); err != nil {
			t.Fatalf("generate %d: %v", i, err)
		}
	}
	if _, err := svc.Generate(ctx, user, nil, GenerateRequest{GoalDescription: "learn go"}); !errors.Is(err, ErrGenerationLimit) {
		t.Fatalf("want ErrGenerationLimit, got %v", err)
	}
	var shells int
	if err := svc.pool.QueryRow(ctx, `SELECT COUNT(*) FROM paths WHERE created_by = $1`, user).Scan(&shells); err != nil || shells != maxGenerationsPerDay {
		t.Fatalf("roadmaps = %d (err %v), want %d", shells, err, maxGenerationsPerDay)
	}
}

// Parallel requests from one user never get past the cap (extra ones lose the lock or hit the limit).
func TestGenerateParallelRespectsLimit(t *testing.T) {
	svc, user := newGenService(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Generate(context.Background(), user, nil, GenerateRequest{GoalDescription: "learn go"}); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok == 0 || ok > maxGenerationsPerDay {
		t.Fatalf("%d generations succeeded, want 1..%d", ok, maxGenerationsPerDay)
	}
}

// Regenerate scopes the job to the roadmap's own org, not the caller's current one.
func TestRegenerateUsesRoadmapOrg(t *testing.T) {
	svc, user := newGenService(t)
	ctx := context.Background()
	var org string
	if err := svc.pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('g','gen-org') RETURNING id`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	rm, err := svc.Generate(ctx, user, &org, GenerateRequest{GoalDescription: "learn go"})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.MarkFailed(ctx, rm.ID, "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Regenerate(ctx, rm.ID, user); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := svc.pool.QueryRow(ctx, `SELECT COUNT(*) FROM jobs WHERE created_by = $1 AND org_id = $2`, user, org).Scan(&n); err != nil || n != 2 {
		t.Fatalf("jobs scoped to roadmap org = %d (err %v), want 2", n, err)
	}
}

// The sweep fails only roadmaps stuck in generating past the cutoff whose job is no longer live: a stale
// roadmap with a queued/running job is still waiting its turn and must be kept.
func TestFailStaleGenerating(t *testing.T) {
	svc, user := newGenService(t)
	ctx := context.Background()
	stale, _ := svc.Generate(ctx, user, nil, GenerateRequest{GoalDescription: "old"})
	queued, _ := svc.Generate(ctx, user, nil, GenerateRequest{GoalDescription: "waiting"})
	fresh, _ := svc.Generate(ctx, user, nil, GenerateRequest{GoalDescription: "new"})
	if _, err := svc.pool.Exec(ctx, `UPDATE paths SET updated_at = now() - interval '1 hour' WHERE id = ANY($1)`, []string{stale.ID, queued.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.pool.Exec(ctx, `UPDATE jobs SET status = 'failed' WHERE payload->>'entity_id' = $1`, stale.ID); err != nil {
		t.Fatal(err)
	}
	n, err := svc.repo.FailStaleGenerating(ctx, time.Now().Add(-15*time.Minute), "stuck")
	if err != nil || n != 1 {
		t.Fatalf("swept %d (err %v), want 1", n, err)
	}
	for id, want := range map[string]string{stale.ID: StatusFailed, queued.ID: StatusGenerating, fresh.ID: StatusGenerating} {
		var st string
		if err := svc.pool.QueryRow(ctx, `SELECT status FROM paths WHERE id = $1`, id).Scan(&st); err != nil || st != want {
			t.Fatalf("status of %s = %q (err %v), want %q", id, st, err, want)
		}
	}
}
