package handlers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/leetcode"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// The fan-out queues one leetcode.sync_user job per stale account only: a
// second hourly run while those jobs are still queued adds nothing, and a
// freshly synced account is skipped.
func TestLeetcodeSyncFanOutQueuesEachStaleAccountOnce(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	user := func(local string) string {
		var id string
		require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, local+"@"+testdomain.Domain).Scan(&id))
		return id
	}
	never, stale, fresh := user("lc-never"), user("lc-stale"), user("lc-fresh")
	_, err := pool.Exec(ctx, `INSERT INTO leetcode_accounts (user_id, username, last_synced_at) VALUES
		($1, 'never', NULL), ($2, 'stale', now() - interval '7 hours'), ($3, 'fresh', now() - interval '1 hour')`,
		never, stale, fresh)
	require.NoError(t, err)

	h := NewLeetcodeSyncHandler(pool, leetcode.NewService(pool))
	require.NoError(t, h.Handle(ctx, jobs.Job{}))
	require.NoError(t, h.Handle(ctx, jobs.Job{}))

	var queued []string
	rows, err := pool.Query(ctx, `SELECT payload->>'user_id' FROM jobs WHERE handler = $1 ORDER BY 1`, HandlerLeetcodeSyncUser)
	require.NoError(t, err)
	for rows.Next() {
		var id string
		require.NoError(t, rows.Scan(&id))
		queued = append(queued, id)
	}
	require.NoError(t, rows.Err())
	require.ElementsMatch(t, []string{never, stale}, queued)
}
