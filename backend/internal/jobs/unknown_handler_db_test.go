package jobs

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// A job type this process does not know is put back (rolling deploy), however
// old the job is, and goes dead once the allowance and retries are spent.
func TestUnknownHandlerAllowance(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	p := &WorkerPool{pool: pool, registry: NewRegistry()}

	var id string
	if err := pool.QueryRow(ctx,
		`INSERT INTO jobs (handler, status, max_retries, created_at)
		 VALUES ('test.unknown', 'queued', 1, now() - interval '30 days') RETURNING id`).Scan(&id); err != nil {
		t.Fatalf("seed: %v", err)
	}
	attempt := func(want string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE jobs SET run_at = now() WHERE id = $1`, id); err != nil {
			t.Fatalf("make due: %v", err)
		}
		claimed, err := ClaimOne(ctx, pool, "w1")
		if err != nil || claimed == nil {
			t.Fatalf("claim: %v %v", claimed, err)
		}
		p.executeJob(ctx, 1, claimed)
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM jobs WHERE id = $1`, id).Scan(&status); err != nil {
			t.Fatalf("read: %v", err)
		}
		if status != want {
			t.Fatalf("status = %s, want %s", status, want)
		}
	}

	attempt("queued")
	if _, err := pool.Exec(ctx,
		`INSERT INTO job_runs (job_id, status, worker_id) SELECT $1, 'failed', 'w1' FROM generate_series(1, $2::int)`,
		id, unknownHandlerRuns); err != nil {
		t.Fatalf("seed runs: %v", err)
	}
	attempt("dead")
}
