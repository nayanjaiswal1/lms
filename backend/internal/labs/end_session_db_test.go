package labs

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/testdb"
)

func TestEndSession_TerminalGuardAndEndReason(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	orgID, userID, _, labID := seedLabFixture(t, ctx, pool)

	var versionID string
	require.NoError(t, pool.QueryRow(ctx, `SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&versionID))
	_, err := pool.Exec(ctx,
		`INSERT INTO lab_task_version_items (task_version_id, source_task_id, position, title, description, verification_script, points, is_optional, is_stateful)
		 VALUES ($1, gen_random_uuid(), 0, 'T', 'D', 'true', 10, false, false)`, versionID)
	require.NoError(t, err)

	newSession := func() string {
		var id string
		require.NoError(t, pool.QueryRow(ctx,
			`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, container_id, status, expires_at)
			 VALUES ($1,$2,$3,$4,NULL,'running', now() + interval '1 hour') RETURNING id`,
			labID, versionID, userID, orgID).Scan(&id))
		return id
	}
	read := func(id string) (status string, endReason *string) {
		require.NoError(t, pool.QueryRow(ctx, `SELECT status, end_reason FROM lab_sessions WHERE id=$1`, id).Scan(&status, &endReason))
		return status, endReason
	}

	repo := NewRepo(pool)
	svc := NewService(repo, &fakeRuntime{}, nil, pool, nil, nil, nil, nil,
		ent.NewService(ent.NewRepo(pool), orgID), "", nil, nil)

	early := newSession()
	require.NoError(t, svc.EndSession(ctx, early, userID))
	status, reason := read(early)
	require.Equal(t, SessionStatusExpired, status)
	require.NotNil(t, reason)
	require.Equal(t, EndReasonUserEnded, *reason)

	require.ErrorIs(t, svc.EndSession(ctx, early, userID), ErrSessionTerminal)
	status, reason = read(early)
	require.Equal(t, SessionStatusExpired, status)
	require.Equal(t, EndReasonUserEnded, *reason)

	raced := newSession()
	var wg sync.WaitGroup
	var endErr, closeErr error
	var closedAs string
	wg.Add(2)
	go func() { defer wg.Done(); endErr = svc.EndSession(ctx, raced, userID) }()
	go func() { defer wg.Done(); closedAs, closeErr = repo.CloseSessionAtDeadline(ctx, raced, EndReasonTimeLimit) }()
	wg.Wait()
	require.NoError(t, closeErr)
	status, reason = read(raced)
	require.Equal(t, SessionStatusExpired, status)
	if endErr == nil {
		require.Empty(t, closedAs)
		require.Equal(t, EndReasonUserEnded, *reason)
	} else {
		require.ErrorIs(t, endErr, ErrSessionTerminal)
		require.Equal(t, SessionStatusExpired, closedAs)
		require.Equal(t, EndReasonTimeLimit, *reason)
	}
}
