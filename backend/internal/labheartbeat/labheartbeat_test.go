package labheartbeat

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/mindforge/backend/internal/testredis"
)

func TestTouchThenFlush(t *testing.T) {
	pool := testdb.New(t)
	rdb := testredis.New(t)
	ctx := context.Background()

	var orgID, userID, labID, versionID, sessionID string
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('hb-org', 'hb') RETURNING id`).Scan(&orgID))
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('hb@`+testdomain.Domain+`', 'hb') RETURNING id`).Scan(&userID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_definitions (org_id, title, lab_type, environment, created_by, scope)
		 VALUES ($1,'Lab','terminal','mindforge/lab-terminal:1',$2,'standalone') RETURNING id`, orgID, userID).Scan(&labID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_task_versions (lab_id, version, tasks, published_by) VALUES ($1,1,'[]',$2) RETURNING id`, labID, userID).Scan(&versionID))
	stale := time.Now().Add(-time.Hour).Truncate(time.Microsecond)
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, expires_at, last_active_at)
		 VALUES ($1,$2,$3,$4,'running', now() + interval '1 hour', $5) RETURNING id`,
		labID, versionID, userID, orgID, stale).Scan(&sessionID))

	lastActive := func() time.Time {
		var ts time.Time
		require.NoError(t, pool.QueryRow(ctx, `SELECT last_active_at FROM lab_sessions WHERE id=$1`, sessionID).Scan(&ts))
		return ts
	}

	// Touch only hits Redis: Postgres is untouched until the flush.
	require.NoError(t, Touch(ctx, rdb, pool, sessionID))
	require.True(t, lastActive().Equal(stale))

	n, err := Flush(ctx, rdb, pool)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.WithinDuration(t, time.Now(), lastActive(), 5*time.Second)
	require.Zero(t, rdb.ZCard(ctx, key).Val(), "flushed entries are trimmed")

	// A flush never moves last_active_at backwards.
	newer := lastActive()
	require.NoError(t, rdb.ZAdd(ctx, key, redis.Z{Score: float64(stale.UnixMilli()), Member: sessionID}).Err())
	n, err = Flush(ctx, rdb, pool)
	require.NoError(t, err)
	require.Zero(t, n)
	require.True(t, lastActive().Equal(newer))

	// No Redis: Touch falls back to a direct Postgres write.
	_, err = pool.Exec(ctx, `UPDATE lab_sessions SET last_active_at=$1 WHERE id=$2`, stale, sessionID)
	require.NoError(t, err)
	require.NoError(t, Touch(ctx, nil, pool, sessionID))
	require.WithinDuration(t, time.Now(), lastActive(), 5*time.Second)
}
