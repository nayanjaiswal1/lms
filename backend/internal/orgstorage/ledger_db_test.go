package orgstorage

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/testdb"
)

func newLedger(t *testing.T, limit int64) (*Ledger, string) {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Storage Org', 'storage-org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE plan_limits SET numeric_value = $1 WHERE tier_id = 'org_starter' AND feature_key = 'storage_bytes'`, limit); err != nil {
		t.Fatalf("set limit: %v", err)
	}
	ent := entitlements.NewService(entitlements.NewRepo(pool), "00000000-0000-0000-0000-000000000001")
	return NewLedger(pool, ent, "00000000-0000-0000-0000-000000000001"), orgID
}

func TestReserve_ConcurrentUploadsNeverPassLimit(t *testing.T) {
	l, org := newLedger(t, 100)
	ctx := context.Background()

	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := l.Reserve(ctx, org, fmt.Sprintf("k%d", i), 30); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	used, err := l.Used(ctx, org)
	if err != nil {
		t.Fatal(err)
	}
	if ok != 3 || used != 90 {
		t.Fatalf("accepted %d uploads, used %d; want 3 and 90", ok, used)
	}
}

func TestReserve_LimitErrorCarriesKeyAndStanding(t *testing.T) {
	l, org := newLedger(t, 100)
	ctx := context.Background()

	if err := l.Reserve(ctx, org, "a", 60); err != nil {
		t.Fatal(err)
	}
	// Re-reserving the same key (a retry) must not double-count.
	if err := l.Reserve(ctx, org, "a", 60); err != nil {
		t.Fatal(err)
	}
	var le *LimitError
	err := l.Reserve(ctx, org, "b", 50)
	if !errors.As(err, &le) || le.Key != "storage_bytes" || le.Used != 60 || le.Limit != 100 {
		t.Fatalf("want LimitError{storage_bytes 60/100}, got %v", err)
	}
	// A file bigger than the whole limit is refused even on a fresh counter.
	l2, org2 := newLedger(t, 100)
	if err := l2.Reserve(ctx, org2, "huge", 101); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("want ErrLimitExceeded, got %v", err)
	}
	if u, _ := l2.Used(ctx, org2); u != 0 {
		t.Fatalf("a refused upload left %d bytes counted", u)
	}
}

func TestDiscard_GivesBackExactlyWhatWasReserved(t *testing.T) {
	l, org := newLedger(t, 100)
	ctx := context.Background()

	if err := l.Reserve(ctx, org, "a", 70); err != nil {
		t.Fatal(err)
	}
	if err := l.Discard(ctx, org, "a"); err != nil {
		t.Fatal(err)
	}
	if err := l.Discard(ctx, org, "a"); err != nil { // already gone: no double decrement
		t.Fatal(err)
	}
	if u, _ := l.Used(ctx, org); u != 0 {
		t.Fatalf("used %d after discard, want 0", u)
	}
	if err := l.Reserve(ctx, org, "b", 100); err != nil {
		t.Fatalf("space not freed: %v", err)
	}
}
