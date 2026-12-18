package labs

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

func TestLabScoreRowsAggregatePerLearnerAndStayInOrg(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	orgID, userID, _, labID := seedLabFixture(t, ctx, pool)

	var versionID, otherOrg string
	require.NoError(t, pool.QueryRow(ctx, `SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&versionID))
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('score-other', 'Other') RETURNING id`).Scan(&otherOrg))

	add := func(org, status string, score int, test bool) {
		_, err := pool.Exec(ctx, `
			INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, score, is_test, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, now() + interval '1 hour')`,
			labID, versionID, userID, org, status, score, test)
		require.NoError(t, err)
	}
	add(orgID, "completed", 80, false)
	add(orgID, "expired", 20, false)
	add(orgID, "completed", 100, true)
	add(otherOrg, "completed", 99, false)

	rows, err := repo.LabScoreRows(ctx, orgID, time.Now().AddDate(0, 0, -1))
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, []string{"2", "1", "80"}, rows[0][3:6], "sessions, completed, best: test and other-org sessions excluded")
}
