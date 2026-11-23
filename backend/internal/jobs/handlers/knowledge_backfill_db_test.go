package handlers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// Replaying the mistake log twice must record each annotation once, keep the
// original event time, and fold repeats of one category into one point.
func TestKnowledgeBackfillIsIdempotent(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var user string
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('bf@`+testdomain.Domain+`', 'Bf') RETURNING id`).Scan(&user))
	_, err := pool.Exec(ctx, `INSERT INTO learning_annotations (user_id, source_type, annotation_type, text, meta, created_at) VALUES
		($1, 'lesson', 'mistake', 'a', '{"category":"Off by one","topic_tag":"go/loops"}', now() - interval '90 days'),
		($1, 'lesson', 'mistake', 'b', '{"category":"off-by-one","topic_tag":"go/loops"}', now() - interval '80 days'),
		($1, 'lesson', 'note', 'not a mistake', '{}', now())`, user)
	require.NoError(t, err)

	h := NewKnowledgeBackfillHandler(pool)
	for range 2 {
		require.NoError(t, h.Handle(ctx, jobs.Job{}))
	}

	var attempts, points int
	var oldest bool
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*), count(DISTINCT point_key), bool_and(occurred_at < now() - interval '30 days')
		FROM concept_attempts WHERE user_id = $1 AND source = 'backfill'`, user).Scan(&attempts, &points, &oldest))
	require.Equal(t, 2, attempts, "each mistake recorded once across two runs")
	require.Equal(t, 1, points, "same category snaps to one point")
	require.True(t, oldest, "backfill keeps the original event time")
}
