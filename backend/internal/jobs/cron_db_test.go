package jobs

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// A cron firing is queued exactly once: the template row never runs itself, and
// dispatching the same due time again adds nothing.
func TestCronFiresOnce(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	s := &Scheduler{pool: pool, registry: NewRegistry()}
	def := CronJobDef{Handler: "test.cron", Schedule: "* * * * *", Priority: PriorityBackground}

	tick := func() {
		t.Helper()
		if err := s.tickCronJob(ctx, def); err != nil {
			t.Fatalf("tick: %v", err)
		}
	}
	runs := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE handler = 'test.cron' AND job_type = 'one_time'`).Scan(&n); err != nil {
			t.Fatalf("count: %v", err)
		}
		return n
	}
	exec := func(q string) {
		t.Helper()
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatalf("exec: %v", err)
		}
	}

	tick() // registers
	tick() // not due yet
	exec(`UPDATE jobs SET run_at = now() - interval '1 minute' WHERE job_type = 'cron'`)
	if n, err := ActivateDue(ctx, pool); err != nil || n != 0 || runs() != 0 {
		t.Fatalf("activated %d err=%v runs=%d, want the template left alone", n, err, runs())
	}

	exec(`UPDATE jobs SET next_run_at = '2000-01-01T00:00:00Z' WHERE job_type = 'cron'`)
	tick()
	exec(`UPDATE jobs SET status = 'success' WHERE job_type = 'one_time'`)
	exec(`UPDATE jobs SET next_run_at = '2000-01-01T00:00:00Z' WHERE job_type = 'cron'`) // as if next_run_at was never saved
	tick()
	if got := runs(); got != 1 {
		t.Fatalf("runs = %d, want 1", got)
	}
}
