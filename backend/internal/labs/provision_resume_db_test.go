package labs

import (
	"context"
	"testing"

	"github.com/nayanjaiswal1/kit/redistest"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdb"
)

func TestResumeProvisioningPicksUpOnlyInterruptedSetups(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	rdb := redistest.New(t)
	orgID, userID, _, labID := seedLabFixture(t, ctx, pool)
	var versionID, id string
	require.NoError(t, pool.QueryRow(ctx, `SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&versionID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, started_at, expires_at)
		 VALUES ($1,$2,$3,$4,'provisioning', now() - interval '1 minute', now() + interval '1 hour') RETURNING id`,
		labID, versionID, userID, orgID).Scan(&id))
	status := func() string {
		var s string
		require.NoError(t, pool.QueryRow(ctx, `SELECT status FROM lab_sessions WHERE id=$1`, id).Scan(&s))
		return s
	}
	svc := NewService(NewRepo(pool), &fakeRuntime{running: true}, rdb, pool, nil, nil, nil, nil, nil, "test-secret", nil, nil)

	release, held := svc.holdProvision(ctx, id)
	require.True(t, held)
	n, err := svc.ResumeProvisioning(ctx)
	require.NoError(t, err)
	require.Zero(t, n, "a setup another server is still running must be left alone")
	require.Equal(t, SessionStatusProvisioning, status())
	release()

	n, err = svc.ResumeProvisioning(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, SessionStatusRunning, status())

	_, err = pool.Exec(ctx, `UPDATE lab_sessions SET status='provisioning' WHERE id=$1`, id)
	require.NoError(t, err)
	n, err = svc.ResumeProvisioning(ctx)
	require.NoError(t, err)
	require.Zero(t, n, "a setup that already used its tries is left to the timeout")
}
