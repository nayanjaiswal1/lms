package handlers

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type cpuRuntime struct {
	labs.ContainerRuntime
	cpu     float64
	profile labs.ImageProfile
	killed  []string
}

func (c *cpuRuntime) Classify(string) labs.ImageProfile { return c.profile }

func (c *cpuRuntime) CPUPercent(context.Context, string) (float64, error) { return c.cpu, nil }
func (c *cpuRuntime) Kill(_ context.Context, id string) error {
	c.killed = append(c.killed, id)
	return nil
}

// seedMonitoredSession inserts a running, container-backed lab session whose
// last student activity was activeAgo (a Postgres interval literal) ago.
func seedMonitoredSession(t *testing.T, ctx context.Context, pool *pgxpool.Pool, slug, containerID, activeAgo string) string {
	t.Helper()
	var orgID, userID, labID, versionID, sessionID string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ($1, $1) RETURNING id`, slug).Scan(&orgID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ($1 || '@`+testdomain.Domain+`', 'U') RETURNING id`, slug).Scan(&userID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_definitions (org_id, title, lab_type, environment, is_published, created_by, library_visibility, scope)
		 VALUES ($1,'Lab','terminal','mindforge/lab-terminal:1',true,$2,'org','standalone') RETURNING id`,
		orgID, userID).Scan(&labID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_task_versions (lab_id, version, tasks, published_by) VALUES ($1,1,'[]'::jsonb,$2) RETURNING id`,
		labID, userID).Scan(&versionID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, container_id, status, expires_at, last_active_at, started_at)
		 VALUES ($1,$2,$3,$4,$5,'running', now() + interval '1 hour', now() - $6::interval, now() - interval '20 minutes')
		 RETURNING id`, labID, versionID, userID, orgID, containerID, activeAgo).Scan(&sessionID))
	return sessionID
}

func TestLabMonitor_KillsSustainedIdleCPU(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	sessionID := seedMonitoredSession(t, ctx, pool, "miner", "abc123def456", "10 minutes")

	rt := &cpuRuntime{cpu: 99}
	h := NewLabMonitorHandler(pool, nil, rt)

	for i := 1; i < labs.AbuseStrikeLimit; i++ {
		require.NoError(t, h.Handle(ctx, jobs.Job{}))
		var strikes int
		require.NoError(t, pool.QueryRow(ctx, `SELECT cpu_strikes FROM lab_sessions WHERE id=$1`, sessionID).Scan(&strikes))
		require.Equal(t, i, strikes)
		require.Empty(t, rt.killed, "must not kill before the strike limit")
	}

	require.NoError(t, h.Handle(ctx, jobs.Job{}))
	var status, reason string
	require.NoError(t, pool.QueryRow(ctx, `SELECT status, end_reason FROM lab_sessions WHERE id=$1`, sessionID).Scan(&status, &reason))
	require.Equal(t, labs.SessionStatusTerminatedAbuse, status)
	require.Equal(t, labs.EndReasonCPUAbuse, reason)
	require.Equal(t, []string{"abc123def456"}, rt.killed)

	var flags int
	require.NoError(t, pool.QueryRow(ctx, `SELECT COUNT(*) FROM lab_abuse_flags WHERE session_id=$1`, sessionID).Scan(&flags))
	require.Equal(t, 1, flags)

	// Idempotent: the terminated session is no longer sampled.
	require.NoError(t, h.Handle(ctx, jobs.Job{}))
	require.Len(t, rt.killed, 1)
}

func TestLabMonitor_ActiveStudentIsNeverStruck(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	sessionID := seedMonitoredSession(t, ctx, pool, "builder", "fff111fff111", "0 seconds")

	rt := &cpuRuntime{cpu: 100}
	h := NewLabMonitorHandler(pool, nil, rt)
	for i := 0; i < labs.AbuseStrikeLimit+2; i++ {
		require.NoError(t, h.Handle(ctx, jobs.Job{}))
	}
	var status string
	require.NoError(t, pool.QueryRow(ctx, `SELECT status FROM lab_sessions WHERE id=$1`, sessionID).Scan(&status))
	require.Equal(t, labs.SessionStatusRunning, status)
	require.Empty(t, rt.killed)
}

// A 2-core profile keeping one core busy (docker stats 99) is using half its
// allotment, under the abuse share, so it is never struck.
func TestLabMonitor_MultiCoreProfileScalesThreshold(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	sessionID := seedMonitoredSession(t, ctx, pool, "multicore", "aaa222bbb333", "10 minutes")

	rt := &cpuRuntime{cpu: 99, profile: labs.ImageProfile{Name: "debug-ide", CPU: labs.DebugIDEContainerCPU}}
	h := NewLabMonitorHandler(pool, nil, rt)
	require.NoError(t, h.Handle(ctx, jobs.Job{}))
	var strikes int
	require.NoError(t, pool.QueryRow(ctx, `SELECT cpu_strikes FROM lab_sessions WHERE id=$1`, sessionID).Scan(&strikes))
	require.Zero(t, strikes)

	rt.cpu = 190 // both cores pegged
	require.NoError(t, h.Handle(ctx, jobs.Job{}))
	require.NoError(t, pool.QueryRow(ctx, `SELECT cpu_strikes FROM lab_sessions WHERE id=$1`, sessionID).Scan(&strikes))
	require.Equal(t, 1, strikes)
}
