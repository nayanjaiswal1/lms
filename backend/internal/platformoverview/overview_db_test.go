package platformoverview

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// Load counts only open work and recent users, and the ops block (jobs,
// backups) exists only when asked for, so staff who are not the owner never get it.
func TestLoadCountsOpenWorkAndGatesOps(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	before, err := Load(ctx, pool, true)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO access_requests (email, name, status) VALUES ($1, 'Pending One', 'pending'), ($2, 'Done One', 'declined')`,
		"ov-a@"+testdomain.Domain, "ov-b@"+testdomain.Domain)
	exec(`INSERT INTO users (email, name, created_at, last_active_at) VALUES ($1, 'Old', now() - interval '60 days', now() - interval '20 days')`,
		"ov-old@"+testdomain.Domain)
	exec(`INSERT INTO jobs (handler, status, updated_at) VALUES ('ov.test', 'dead', now()), ('ov.test', 'dead', now() - interval '3 days')`)
	exec(`INSERT INTO backup_runs (kind, status) VALUES ('backup', 'failed')`)

	after, err := Load(ctx, pool, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := after.Queues.AccessRequests - before.Queues.AccessRequests; got != 1 {
		t.Errorf("pending access requests delta = %d, want 1 (declined must not count)", got)
	}
	if got := after.Growth.Signups30d - before.Growth.Signups30d; got != 0 {
		t.Errorf("60-day-old signup counted in 30d: delta %d", got)
	}
	if got := after.Growth.ActiveUsers30d - before.Growth.ActiveUsers30d; got != 1 {
		t.Errorf("active 30d delta = %d, want 1", got)
	}
	if got := after.Growth.ActiveUsers7d - before.Growth.ActiveUsers7d; got != 0 {
		t.Errorf("active 7d delta = %d, want 0", got)
	}
	if got := after.Ops.FailedJobs24h - before.Ops.FailedJobs24h; got != 1 {
		t.Errorf("failed jobs 24h delta = %d, want 1", got)
	}
	if after.Ops.LastBackupAt != nil && before.Ops.LastBackupAt == nil {
		t.Error("a failed backup run must not count as the last backup")
	}

	staff, err := Load(ctx, pool, false)
	if err != nil {
		t.Fatal(err)
	}
	if staff.Ops != nil {
		t.Error("ops block must be nil for non-owner staff")
	}
}
