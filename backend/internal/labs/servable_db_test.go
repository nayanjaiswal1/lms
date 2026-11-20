package labs

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentrelease/servable"
	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// A bundle course without a verified active release (its release was yanked)
// takes no new lab sessions, while a session that was already running keeps
// its row untouched (invariant: yank never kills in-flight learner work).
func TestStartSession_RefusedForUnservableBundleCourse(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	orgID, userID, moduleID, labID := seedLabFixture(t, ctx, pool)

	var versionID, runningID, newcomer string
	require.NoError(t, pool.QueryRow(ctx, `SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&versionID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('newcomer@`+testdomain.Domain+`', 'N') RETURNING id`).Scan(&newcomer))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, container_id, status, expires_at)
		 VALUES ($1,$2,$3,$4,NULL,'running', now() + interval '1 hour') RETURNING id`,
		labID, versionID, userID, orgID).Scan(&runningID))

	// The course becomes a bundle course with nothing verified active.
	_, err := pool.Exec(ctx, `UPDATE lab_definitions SET course_id = (SELECT course_id FROM course_modules WHERE id=$2) WHERE id=$1`, labID, moduleID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE courses SET source='bundle' WHERE id=(SELECT course_id FROM course_modules WHERE id=$1)`, moduleID)
	require.NoError(t, err)

	svc := NewService(NewRepo(pool), &fakeRuntime{}, nil, pool, nil, nil, nil, nil,
		ent.NewService(ent.NewRepo(pool), orgID), "", nil, nil)
	_, err = svc.StartSession(ctx, labID, newcomer, orgID, false, "", &moduleID)
	require.ErrorIs(t, err, servable.ErrNotServable)

	var status string
	require.NoError(t, pool.QueryRow(ctx, `SELECT status FROM lab_sessions WHERE id=$1`, runningID).Scan(&status))
	require.Equal(t, "running", status)
}
