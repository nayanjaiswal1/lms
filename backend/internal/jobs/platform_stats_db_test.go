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
