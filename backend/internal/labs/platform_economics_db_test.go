package labs

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdb"
)

func TestPlatformEconomics(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	orgID, userID, _, labID := seedLabFixture(t, ctx, pool)

	var versionID string
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&versionID))

	// Two overlapping 1h sessions and one later 1h session: peak 2, 3 lab-hours.
	var sessionIDs []string
	for _, offset := range []string{"3 hours", "2 hours 30 minutes", "1 hour"} {
		var id string
		require.NoError(t, pool.QueryRow(ctx,
			`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, container_id, status, started_at, completed_at, expires_at)
			 VALUES ($1,$2,$3,$4,'abc123def456','completed', now() - $5::interval, now() - $5::interval + interval '1 hour', now() + interval '1 hour')
			 RETURNING id`, labID, versionID, userID, orgID, offset).Scan(&id))
		sessionIDs = append(sessionIDs, id)
	}
	require.NoError(t, repo.RecordSessionContainerUsageBatch(ctx, sessionIDs))

	// Mark the sessions as having taken 10s to start, and queue one learner:
	// rejected 90s before their (third) session started.
	_, err := pool.Exec(ctx, `UPDATE lab_sessions SET running_at = started_at + interval '10 seconds'`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx,
		`INSERT INTO lab_capacity_rejections (user_id, org_id, rejected_at)
		 SELECT user_id, org_id, started_at - interval '90 seconds' FROM lab_sessions WHERE id = $1`, sessionIDs[2])
	require.NoError(t, err)

	e, err := repo.PlatformEconomics(ctx, 300000, 30)
	require.NoError(t, err)
	require.InDelta(t, 3.0, e.LabHours, 0.01)
	require.EqualValues(t, 1, e.ActiveLearners)
	require.EqualValues(t, 2, e.PeakConcurrentSessions)
	require.EqualValues(t, 100000, e.CostPerLabHourPaise)
	require.EqualValues(t, 300000, e.CostPerActiveLearnerPaise)
	require.EqualValues(t, 0, e.AbuseKills)
	require.InDelta(t, 10, e.StartLatencyP95Seconds, 0.5)
	require.EqualValues(t, 1, e.QueueRejections)
	require.InDelta(t, 90, e.QueueWaitP95Seconds, 0.5)
}
