package jobs_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.New(t)
}

func createTestOrg(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	suffix := fmt.Sprintf("%012d", time.Now().UnixNano()%1_000_000_000_000)
	slug := "ta" + suffix
	name := "Test Org " + suffix

	var id string
	err := pool.QueryRow(context.Background(),
		`INSERT INTO organizations (name, slug) VALUES ($1, $2) RETURNING id`,
		name, slug,
	).Scan(&id)
	require.NoError(t, err)

	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM organizations WHERE id = $1`, id) //nolint:errcheck
	})
	return id
}

func setQuota(t *testing.T, pool *pgxpool.Pool, orgID string, q jobs.Quota) {
	t.Helper()
	err := jobs.UpdateQuota(context.Background(), pool, orgID, q)
	require.NoError(t, err)
}

func setupRegistry(handlers map[string]jobs.Handler) *jobs.Registry {
	r := jobs.NewRegistry()
	for k, h := range handlers {
		r.Register(k, h)
	}
	return r
}

type fakeHandler struct{ err error }

func (f *fakeHandler) Handle(_ context.Context, _ jobs.Job) error { return f.err }

func enqueueForOrg(
	t *testing.T,
	pool *pgxpool.Pool,
	orgID, handlerKey string,
	priority jobs.Priority,
	maxRetries int,
) jobs.Job {
	t.Helper()
	reg := setupRegistry(map[string]jobs.Handler{handlerKey: &fakeHandler{}})
	p := jobs.EnqueueParams{
		Handler:    handlerKey,
		Priority:   priority,
		Payload:    map[string]string{"test": "true"},
		MaxRetries: &maxRetries,
		OrgID:      &orgID,
	}
	j, err := jobs.Enqueue(context.Background(), pool, reg, p)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM jobs WHERE id = $1`, j.ID) //nolint:errcheck
	})
	return j
}

func resetRunAt(t *testing.T, pool *pgxpool.Pool, jobID string) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`UPDATE jobs SET run_at = NOW() WHERE id = $1`, jobID,
	)
	require.NoError(t, err)
}

func jobStatus(t *testing.T, pool *pgxpool.Pool, jobID string) (status string, retryCount int) {
	t.Helper()
	err := pool.QueryRow(context.Background(),
		`SELECT status, retry_count FROM jobs WHERE id = $1`, jobID,
	).Scan(&status, &retryCount)
	require.NoError(t, err)
	return
}

const workerID = "test-worker-e2e"

func TestE2E_EnqueueAndClaim(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)
	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})

	const handlerKey = "e2e.enqueue_and_claim"
	j := enqueueForOrg(t, pool, orgID, handlerKey, jobs.PriorityNormal, 3)

	claimed, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, claimed, "expected a claimed job")
	require.Equal(t, j.ID, claimed.Job.ID)
	require.Equal(t, jobs.StatusRunning, claimed.Job.Status)
	require.Equal(t, handlerKey, claimed.Job.Handler)
	require.NotEmpty(t, claimed.RunID)

	err = jobs.Complete(ctx, pool, claimed.Job.ID, claimed.RunID, 42)
	require.NoError(t, err)

	status, _ := jobStatus(t, pool, j.ID)
	require.Equal(t, jobs.StatusSuccess, status)
}

func TestE2E_RetryOnFailure(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)
	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})

	const handlerKey = "e2e.retry_on_failure"
	j := enqueueForOrg(t, pool, orgID, handlerKey, jobs.PriorityNormal, 2)

	claimed, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, claimed)
	require.Equal(t, j.ID, claimed.Job.ID)

	err = jobs.Fail(ctx, pool, nil, claimed.Job.ID, claimed.RunID, errors.New("first failure"), 10)
	require.NoError(t, err)

	status, retryCount := jobStatus(t, pool, j.ID)
	require.Equal(t, jobs.StatusQueued, status, "job should be re-queued after first failure")
	require.Equal(t, 1, retryCount, "retry_count should be 1 after first failure")

	resetRunAt(t, pool, j.ID)

	claimed, err = jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, claimed)
	require.Equal(t, j.ID, claimed.Job.ID)

	err = jobs.Fail(ctx, pool, nil, claimed.Job.ID, claimed.RunID, errors.New("second failure"), 10)
	require.NoError(t, err)

	status, _ = jobStatus(t, pool, j.ID)
	require.Equal(t, jobs.StatusDead, status, "job should be dead after exhausting max_retries")
}

func TestE2E_IdempotentEnqueue(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)
	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})

	ikey := fmt.Sprintf("test-%d-idempotent", time.Now().UnixNano())
	const handlerKey = "e2e.idempotent_enqueue"
	reg := setupRegistry(map[string]jobs.Handler{handlerKey: &fakeHandler{}})
	maxRetries := 3

	first, err := jobs.Enqueue(ctx, pool, reg, jobs.EnqueueParams{
		Handler:        handlerKey,
		Priority:       jobs.PriorityNormal,
		Payload:        nil,
		MaxRetries:     &maxRetries,
		OrgID:          &orgID,
		IdempotencyKey: &ikey,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM jobs WHERE id = $1`, first.ID) //nolint:errcheck
	})

	_, err = jobs.Enqueue(ctx, pool, reg, jobs.EnqueueParams{
		Handler:        handlerKey,
		Priority:       jobs.PriorityNormal,
		Payload:        nil,
		MaxRetries:     &maxRetries,
		OrgID:          &orgID,
		IdempotencyKey: &ikey,
	})
	require.ErrorIs(t, err, jobs.ErrDuplicateKey, "second enqueue with same key must return ErrDuplicateKey")

	var count int
	err = pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM jobs WHERE idempotency_key = $1`, ikey,
	).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 1, count, "exactly one job row must exist for the idempotency key")
}

func TestE2E_QuotaEnforcement(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)

	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 2, MaxQueued: 100, PriorityFloor: 5})

	const handlerKey = "e2e.quota_enforcement"
	reg := setupRegistry(map[string]jobs.Handler{handlerKey: &fakeHandler{}})
	maxRetries := 3

	var jobIDs []string
	for i := 0; i < 5; i++ {
		j, err := jobs.Enqueue(ctx, pool, reg, jobs.EnqueueParams{
			Handler:    handlerKey,
			Priority:   jobs.PriorityLow,
			Payload:    nil,
			MaxRetries: &maxRetries,
			OrgID:      &orgID,
		})
		require.NoError(t, err)
		jobIDs = append(jobIDs, j.ID)
	}
	t.Cleanup(func() {
		for _, id := range jobIDs {
			pool.Exec(context.Background(), `DELETE FROM jobs WHERE id = $1`, id) //nolint:errcheck
		}
	})

	c1, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, c1, "first claim must succeed")

	c2, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, c2, "second claim must succeed")

	c3, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.Nil(t, c3, "third claim must be nil: quota saturated at max_concurrent=2")

	_ = jobs.Complete(ctx, pool, c1.Job.ID, c1.RunID, 1)
	_ = jobs.Complete(ctx, pool, c2.Job.ID, c2.RunID, 1)
}

func TestE2E_PriorityBypassesQuota(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)
	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 2, MaxQueued: 100, PriorityFloor: 5})

	const lowKey = "e2e.priority_bypass_low"
	const highKey = "e2e.priority_bypass_high"
	reg := setupRegistry(map[string]jobs.Handler{
		lowKey:  &fakeHandler{},
		highKey: &fakeHandler{},
	})
	maxRetries := 3

	var lowJobIDs []string
	for i := 0; i < 2; i++ {
		j, err := jobs.Enqueue(ctx, pool, reg, jobs.EnqueueParams{
			Handler:    lowKey,
			Priority:   jobs.PriorityLow,
			Payload:    nil,
			MaxRetries: &maxRetries,
			OrgID:      &orgID,
		})
		require.NoError(t, err)
		lowJobIDs = append(lowJobIDs, j.ID)
	}
	t.Cleanup(func() {
		for _, id := range lowJobIDs {
			pool.Exec(context.Background(), `DELETE FROM jobs WHERE id = $1`, id) //nolint:errcheck
		}
	})

	c1, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, c1)

	c2, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, c2)

	highJob, err := jobs.Enqueue(ctx, pool, reg, jobs.EnqueueParams{
		Handler:    highKey,
		Priority:   jobs.PriorityHigh,
		Payload:    nil,
		MaxRetries: &maxRetries,
		OrgID:      &orgID,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM jobs WHERE id = $1`, highJob.ID) //nolint:errcheck
	})

	c3, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, c3, "P2 job must bypass quota and be claimed")
	require.Equal(t, highJob.ID, c3.Job.ID, "claimed job must be the high-priority one")
	require.Equal(t, jobs.PriorityHigh, c3.Job.Priority)

	_ = jobs.Complete(ctx, pool, c1.Job.ID, c1.RunID, 1)
	_ = jobs.Complete(ctx, pool, c2.Job.ID, c2.RunID, 1)
	_ = jobs.Complete(ctx, pool, c3.Job.ID, c3.RunID, 1)
}

func TestE2E_OrphanRecovery(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)
	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})

	var jobID string
	err := pool.QueryRow(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, max_retries, retry_count, timeout_ms, org_id)
		 VALUES ('e2e.orphan', 'running', 3, '{}', 3, 0, 30000, $1)
		 RETURNING id`,
		orgID,
	).Scan(&jobID)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM jobs WHERE id = $1`, jobID) //nolint:errcheck
	})

	var runID int64
	err = pool.QueryRow(ctx,
		`INSERT INTO job_runs (job_id, status, attempt, worker_id, started_at, heartbeat_at)
		 VALUES ($1, 'running', 1, $2, NOW() - interval '5 minutes', NOW() - interval '5 minutes')
		 RETURNING id`,
		jobID, workerID,
	).Scan(&runID)
	require.NoError(t, err)

	const threshold = "2 minutes"
	rows, err := pool.Query(ctx,
		`SELECT j.id, jr.id AS run_id
		 FROM jobs j
		 JOIN job_runs jr ON jr.job_id = j.id
		 WHERE j.status = 'running'
		   AND jr.status = 'running'
		   AND jr.heartbeat_at < NOW() - $1::interval
		   AND j.deleted_at IS NULL`,
		threshold,
	)
	require.NoError(t, err)
	defer rows.Close()

	type orphan struct {
		jobID string
		runID int64
	}
	var orphans []orphan
	for rows.Next() {
		var o orphan
		require.NoError(t, rows.Scan(&o.jobID, &o.runID))
		orphans = append(orphans, o)
	}
	require.NoError(t, rows.Err())

	found := false
	for _, o := range orphans {
		if o.jobID == jobID {
			found = true
		}
	}
	require.True(t, found, "orphan detection must find the stale job")

	for _, o := range orphans {
		if o.jobID != jobID {
			continue
		}
		err = jobs.Fail(ctx, pool, nil, o.jobID, o.runID, errors.New("orphan: worker heartbeat lost"), 0)
		require.NoError(t, err)
	}

	status, retryCount := jobStatus(t, pool, jobID)
	require.Equal(t, jobs.StatusQueued, status, "orphan must be re-queued")
	require.Equal(t, 1, retryCount, "retry_count must be 1 after orphan reap")
}

func TestE2E_CancelJob(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)
	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})

	const handlerKey = "e2e.cancel_job"
	j := enqueueForOrg(t, pool, orgID, handlerKey, jobs.PriorityNormal, 3)

	err := jobs.Cancel(ctx, pool, j.ID, &orgID)
	require.NoError(t, err)

	status, _ := jobStatus(t, pool, j.ID)
	require.Equal(t, jobs.StatusCancelled, status)

	claimed, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)

	if claimed != nil {
		require.NotEqual(t, j.ID, claimed.Job.ID, "cancelled job must not be claimed")

		_ = jobs.Complete(ctx, pool, claimed.Job.ID, claimed.RunID, 1)
	}
}

func TestE2E_TenantIsolation(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgAID := createTestOrg(t, pool)
	orgBID := createTestOrg(t, pool)

	setQuota(t, pool, orgAID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})
	setQuota(t, pool, orgBID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})

	const handlerKey = "e2e.tenant_isolation"
	j := enqueueForOrg(t, pool, orgBID, handlerKey, jobs.PriorityNormal, 3)

	_, err := jobs.GetByID(ctx, pool, j.ID, &orgAID)
	require.ErrorIs(t, err, jobs.ErrJobNotFound, "orgA must not be able to retrieve orgB's job")

	got, err := jobs.GetByID(ctx, pool, j.ID, &orgBID)
	require.NoError(t, err)
	require.Equal(t, j.ID, got.ID)
}

func TestE2E_ForceRetry(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)
	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})

	const handlerKey = "e2e.force_retry"
	j := enqueueForOrg(t, pool, orgID, handlerKey, jobs.PriorityNormal, 1)

	claimed, err := jobs.ClaimOne(ctx, pool, workerID)
	require.NoError(t, err)
	require.NotNil(t, claimed)
	require.Equal(t, j.ID, claimed.Job.ID)

	err = jobs.Fail(ctx, pool, nil, claimed.Job.ID, claimed.RunID, errors.New("fatal error"), 5)
	require.NoError(t, err)

	status, _ := jobStatus(t, pool, j.ID)
	require.Equal(t, jobs.StatusDead, status, "job with max_retries=1 must die on first failure")

	err = jobs.ForceRetry(ctx, pool, j.ID)
	require.NoError(t, err)

	status, retryCount := jobStatus(t, pool, j.ID)
	require.Equal(t, jobs.StatusQueued, status)
	require.Equal(t, 0, retryCount, "retry_count must be reset to 0 after ForceRetry")
}

func TestE2E_ListWithCursor(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	orgID := createTestOrg(t, pool)
	setQuota(t, pool, orgID, jobs.Quota{MaxConcurrent: 5, MaxQueued: 100, PriorityFloor: 5})

	const handlerKey = "e2e.list_cursor"
	reg := setupRegistry(map[string]jobs.Handler{handlerKey: &fakeHandler{}})
	maxRetries := 3

	var allIDs []string
	createdBase := time.Now().Add(-time.Hour).UTC()
	for i := 0; i < 5; i++ {
		j, err := jobs.Enqueue(ctx, pool, reg, jobs.EnqueueParams{
			Handler:    handlerKey,
			Priority:   jobs.PriorityNormal,
			Payload:    nil,
			MaxRetries: &maxRetries,
			OrgID:      &orgID,
		})
		require.NoError(t, err)

		_, err = pool.Exec(ctx, `UPDATE jobs SET created_at = $2 WHERE id = $1`, j.ID, createdBase.Add(time.Duration(i)*time.Second))
		require.NoError(t, err)
		allIDs = append(allIDs, j.ID)
	}
	t.Cleanup(func() {
		for _, id := range allIDs {
			pool.Exec(context.Background(), `DELETE FROM jobs WHERE id = $1`, id) //nolint:errcheck
		}
	})

	page1, cursor1, err := jobs.List(ctx, pool, jobs.ListFilter{
		OrgID: &orgID,
		Limit: 2,
	})
	require.NoError(t, err)
	require.Len(t, page1, 2, "page 1 must have exactly 2 jobs")
	require.NotEmpty(t, cursor1, "page 1 must return a next cursor")

	page2, cursor2, err := jobs.List(ctx, pool, jobs.ListFilter{
		OrgID: &orgID,
		Limit: 2,
		After: cursor1,
	})
	require.NoError(t, err)
	require.Len(t, page2, 2, "page 2 must have exactly 2 jobs")
	require.NotEmpty(t, cursor2, "page 2 must return a next cursor")

	page1IDs := map[string]bool{page1[0].ID: true, page1[1].ID: true}
	for _, j := range page2 {
		require.False(t, page1IDs[j.ID], "page 2 must not overlap with page 1")
	}

	page3, cursor3, err := jobs.List(ctx, pool, jobs.ListFilter{
		OrgID: &orgID,
		Limit: 2,
		After: cursor2,
	})
	require.NoError(t, err)
	require.Len(t, page3, 1, "page 3 must have exactly 1 job (the last remaining)")
	require.Empty(t, cursor3, "page 3 must have no next cursor (end of results)")

	seen := map[string]bool{}
	for _, j := range append(append(page1, page2...), page3...) {
		require.False(t, seen[j.ID], "each job must appear exactly once across pages")
		seen[j.ID] = true
	}
	for _, id := range allIDs {
		require.True(t, seen[id], "all enqueued jobs must appear in paginated results")
	}
}
