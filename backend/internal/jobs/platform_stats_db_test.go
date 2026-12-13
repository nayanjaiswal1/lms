package jobs

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestPlatformStatsIncludesQuota(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	var withQuota, withoutQuota string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Quota A', 'quota-a') RETURNING id`).Scan(&withQuota); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Quota B', 'quota-b') RETURNING id`).Scan(&withoutQuota); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := UpdateQuota(ctx, pool, withQuota, Quota{MaxConcurrent: 9, MaxQueued: 50, PriorityFloor: 3}); err != nil {
		t.Fatalf("set quota: %v", err)
	}

	stats, err := PlatformStats(ctx, pool)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	got := map[string]Quota{}
	for _, s := range stats {
		got[s.OrgID] = s.Quota
	}
	if q := got[withQuota]; q.MaxConcurrent != 9 || q.MaxQueued != 50 || q.PriorityFloor != 3 {
		t.Fatalf("set quota = %+v", q)
	}
	if q := got[withoutQuota]; q.MaxConcurrent != 5 || q.MaxQueued != 200 || q.PriorityFloor != 5 {
		t.Fatalf("default quota = %+v", q)
	}
}

func TestPlatformJobCountsMatchPlatformList(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Dead A', 'dead-a') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO jobs (org_id, handler, status, payload)
		 VALUES (NULL, 'analytics.task', 'dead', '{}'), (NULL, 'analytics.task', 'dead', '{}'), ($1, 'llm.task', 'dead', '{}')`,
		orgID); err != nil {
		t.Fatalf("seed jobs: %v", err)
	}

	counts, err := PlatformJobCounts(ctx, pool)
	if err != nil {
		t.Fatalf("counts: %v", err)
	}
	dead := string(StatusDead)
	listed, _, err := List(ctx, pool, ListFilter{PlatformOnly: true, Status: &dead})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if counts.Dead != 2 || len(listed) != counts.Dead {
		t.Fatalf("platform dead = %d, listed = %d, want 2 each", counts.Dead, len(listed))
	}
}
