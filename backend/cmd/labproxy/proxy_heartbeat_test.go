package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/labheartbeat"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/mindforge/backend/internal/testredis"
	"github.com/redis/go-redis/v9"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.New(t)
}

func testRedis(t *testing.T) *redis.Client {
	t.Helper()
	return testredis.New(t)
}

// flushHeartbeats lands pending Redis heartbeats in Postgres, as the server's
// lab jobs do each minute.
func flushHeartbeats(t *testing.T, rdb *redis.Client, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := labheartbeat.Flush(context.Background(), rdb, pool); err != nil {
		t.Fatalf("flush heartbeats: %v", err)
	}
}

// TestHeartbeatPreview_Debounced is the behavior item 3 of Phase 0 exists
// for: repeated preview traffic for the same session must write
// last_active_at at most once per previewHeartbeatDebounce window, matching
// the terminal relay's own 5s cadence (ServeHTTP) — never once per request.
func TestHeartbeatPreview_Debounced(t *testing.T) {
	pool := testPool(t)
	rdb := testRedis(t)
	ctx := context.Background()

	suffix := time.Now().UnixNano()
	var orgID, userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ($1, 'Heartbeat Test Org') RETURNING id`,
		fmt.Sprintf("heartbeat-test-org-%d", suffix),
	).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ($1, 'Heartbeat Test') RETURNING id`,
		fmt.Sprintf("heartbeat-test-%d@%s", suffix, testdomain.Domain),
	).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	var labID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO lab_definitions (org_id, title, lab_type, environment, created_by, scope)
		 VALUES ($1, 'Heartbeat Test Lab', 'terminal', 'mindforge/lab-python-web:1', $2, 'standalone') RETURNING id`,
		orgID, userID,
	).Scan(&labID); err != nil {
		t.Fatalf("seed lab: %v", err)
	}
	var versionID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO lab_task_versions (lab_id, version, tasks, published_by) VALUES ($1, 1, '[]', $2) RETURNING id`,
		labID, userID,
	).Scan(&versionID); err != nil {
		t.Fatalf("seed task version: %v", err)
	}
	var sessionID string
	// Postgres timestamptz keeps microseconds; truncate so Equal compares the
	// value that round-trips through the DB.
	pastActive := time.Now().Add(-1 * time.Hour).Truncate(time.Microsecond)
	if err := pool.QueryRow(ctx,
		`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, expires_at, last_active_at)
		 VALUES ($1, $2, $3, $4, 'running', now() + interval '1 hour', $5) RETURNING id`,
		labID, versionID, userID, orgID, pastActive,
	).Scan(&sessionID); err != nil {
		t.Fatalf("seed session: %v", err)
	}

	h := &ProxyHandler{pool: pool, rdb: rdb}

	h.heartbeatPreview(ctx, sessionID)
	flushHeartbeats(t, rdb, pool)

	var firstActive time.Time
	if err := pool.QueryRow(ctx, `SELECT last_active_at FROM lab_sessions WHERE id=$1`, sessionID).Scan(&firstActive); err != nil {
		t.Fatalf("read last_active_at: %v", err)
	}
	if !firstActive.After(pastActive) {
		t.Fatalf("first heartbeatPreview call did not update last_active_at: got %v, seeded %v", firstActive, pastActive)
	}

	// Force the DB row backwards so a second write (if not debounced) would
	// be observable, then call again immediately — within the debounce
	// window the Redis key from the first call must still be set, so this
	// call must be a no-op.
	if _, err := pool.Exec(ctx, `UPDATE lab_sessions SET last_active_at=$1 WHERE id=$2`, pastActive, sessionID); err != nil {
		t.Fatalf("rewind last_active_at: %v", err)
	}
	h.heartbeatPreview(ctx, sessionID)
	flushHeartbeats(t, rdb, pool)

	var secondActive time.Time
	if err := pool.QueryRow(ctx, `SELECT last_active_at FROM lab_sessions WHERE id=$1`, sessionID).Scan(&secondActive); err != nil {
		t.Fatalf("read last_active_at (2nd): %v", err)
	}
	if !secondActive.Equal(pastActive) {
		t.Fatalf("second heartbeatPreview call within the debounce window wrote again: got %v, want unchanged %v", secondActive, pastActive)
	}
}
