package db_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/jobs/handlers"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestUserTopicsBackfillIsIdempotent(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	backfill, err := os.ReadFile("migrations/005_user_topics_backfill.sql")
	require.NoError(t, err)

	var user, path, question string
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('topics@`+testdomain.Domain+`', 'T') RETURNING id`).Scan(&user))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO paths (name, slug, is_system, created_by) VALUES ('Sheet', 'sheet-backfill', false, $1) RETURNING id`, user).Scan(&path))
	_, err = pool.Exec(ctx, `INSERT INTO user_paths (user_id, path_id, role) VALUES ($1, $2, 'owner')`, user, path)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO path_items (path_id, title, topic_key, group_path) VALUES
		($1, 'Two sum', 'two-sum', '{Arrays}'), ($1, 'Acked', 'acked', '{Arrays}')`, path)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO user_topics (user_id, topic_key, status, notes) VALUES
		($1, 'two-sum', 'known', '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"use a map"}]}]}')`, user)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO path_item_acks (user_id, path_id, topic_tag) VALUES ($1, $2, 'acked')`, user, path)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO user_concept_state (user_id, concept_key, point_key, label, cluster_key, ref)
		VALUES ($1, 'Go/maps', 'p1', 'Why maps?', 'Go', 1)`, user)
	require.NoError(t, err)
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO learning_questions (user_id, concept_key, point_key, title, fp, notes)
		 VALUES ($1, 'Go/maps', 'p1', 'Why maps?', 'fp1', 'hash buckets') RETURNING id`, user).Scan(&question))
	_, err = pool.Exec(ctx, `INSERT INTO concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint)
		VALUES ($1, 'Go', 'Go/maps', 'explanation', 'Maps', 'body', 'fp-x')`, user)
	require.NoError(t, err)

	notes := handlers.NewTopicNotesBackfillHandler(pool)
	for range 2 {
		_, err = pool.Exec(ctx, string(backfill))
		require.NoError(t, err)
		require.NoError(t, notes.Handle(ctx, jobs.Job{}))
	}

	var acked, subject string
	require.NoError(t, pool.QueryRow(ctx, `SELECT status FROM user_topics WHERE user_id = $1 AND topic_key = 'acked'`, user).Scan(&acked))
	require.Equal(t, "known", acked, "a sheet confirmation becomes the topic's done status")
	require.NoError(t, pool.QueryRow(ctx, `SELECT subject FROM user_topics WHERE user_id = $1 AND topic_key = 'Go/maps'`, user).Scan(&subject))
	require.Equal(t, "Go", subject)

	var pathNotes, questionNotes, links int
	var pathNoteBody, pathNotePath string
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT count(*), max(body), max(path_id::text) FROM concept_sections WHERE user_id = $1 AND fingerprint = 'path-note'`, user).
		Scan(&pathNotes, &pathNoteBody, &pathNotePath))
	require.Equal(t, 1, pathNotes, "one path note across two runs")
	require.Contains(t, pathNoteBody, "use a map")
	require.Equal(t, path, pathNotePath)
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT count(*) FROM concept_sections WHERE user_id = $1 AND fingerprint = 'question-note:' || $2`, user, question).Scan(&questionNotes))
	require.Equal(t, 1, questionNotes, "one question note across two runs")
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT count(*) FROM concept_links WHERE user_id = $1 AND ref_type = 'question' AND ref_id = $2`, user, question).Scan(&links))
	require.Equal(t, 1, links)

	var learnItems int
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT count(*) FROM path_items pi JOIN paths p ON p.id = pi.path_id WHERE p.created_by = $1 AND p.category = 'learn-with-ai' AND pi.topic_key = 'two-sum'`,
		user).Scan(&learnItems))
	require.Zero(t, learnItems, "a path note does not add its topic to the Learn with AI path")
}
