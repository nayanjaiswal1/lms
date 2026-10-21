package labs

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// With the free pool full, a free-tier user starting a NEW session is turned
// away, but one with an existing active session for the lab resumes it.
func TestStartSession_FreePoolCap(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	orgID, _, _, labID := seedLabFixture(t, ctx, pool)

	var versionID string
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&versionID))

	newFreeUser := func(name string) string {
		var id string
		require.NoError(t, pool.QueryRow(ctx,
			`INSERT INTO users (email, name, tier_id) VALUES ($1 || '@`+testdomain.Domain+`', $1, $2) RETURNING id`,
			name, FreeTierID).Scan(&id))
		return id
	}
	holder, newcomer := newFreeUser("holder"), newFreeUser("newcomer")

	var heldSession string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, container_id, status, expires_at)
		 VALUES ($1,$2,$3,$4,NULL,'provisioning', now() + interval '1 hour') RETURNING id`,
		labID, versionID, holder, orgID).Scan(&heldSession))

	svc := NewService(NewRepo(pool), &fakeRuntime{}, nil, pool, nil, nil, nil, nil,
		ent.NewService(ent.NewRepo(pool), orgID), "", nil, nil)
	svc.freePoolMax = 1

	_, err := svc.StartSession(ctx, labID, newcomer, orgID, false, "", nil)
	require.ErrorIs(t, err, ErrFreePoolFull, "a still-provisioning session already holds a slot")

	var rejections int
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM lab_capacity_rejections WHERE user_id=$1`, newcomer).Scan(&rejections))
	require.Equal(t, 1, rejections)

	resumed, err := svc.StartSession(ctx, labID, holder, orgID, false, "", nil)
	require.NoError(t, err)
	require.Equal(t, heldSession, resumed.ID)
}
