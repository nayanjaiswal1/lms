package db_test

import (
	"context"
	"sync"
	"testing"

	"github.com/mindforge/backend/db"
	"github.com/mindforge/backend/internal/testdb"
)

// Replicas booting beside the pre-upgrade migrate Job all call RunMigrations: they must serialise on the
// advisory lock, none may fail, and the lock must be free again afterwards.
func TestRunMigrationsConcurrentRunnersReleaseLock(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < cap(errs); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- db.RunMigrations(ctx, pool)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent RunMigrations: %v", err)
		}
	}

	var free bool
	if err := pool.QueryRow(ctx, `SELECT pg_try_advisory_lock(5568222966414721364)`).Scan(&free); err != nil || !free {
		t.Fatalf("migration advisory lock still held after all runners finished (free=%v, err=%v)", free, err)
	}
}
