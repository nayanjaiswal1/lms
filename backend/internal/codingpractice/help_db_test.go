package codingpractice

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/testdb"
)

func TestHintsAndEditorialStayLockedUntilEarned(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	orgID, userID, problemID := seedContestProblem(t, pool, "help-org")
	_, err := pool.Exec(ctx,
		`UPDATE coding_problems SET content = content || '{"editorial":"SECRET-EDITORIAL","hints":["first","SECRET-HINT"],"hint_penalty_pct":10}' WHERE id = $1`, problemID)
	require.NoError(t, err)
	var moduleID, courseID string
	require.NoError(t, pool.QueryRow(ctx, `SELECT m.id, m.course_id FROM coding_problems p JOIN course_modules m ON m.id = p.module_id WHERE p.id = $1`, problemID).Scan(&moduleID, &courseID))
	_, err = pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, userID, courseID)
	require.NoError(t, err)

	judge := &scriptedJudge{}
	svc := &service{pool: pool, courses: courses.NewService(courses.NewRepo(pool), nil, nil, nil, nil, nil), exec: judge, timeout: time.Second}
	l := learner{orgID, userID}

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { _, _ = svc.revealHint(ctx, l, problemID, 0) })
	}
	wg.Wait()
	problems, err := svc.list(ctx, l, moduleID)
	require.NoError(t, err)
	require.Equal(t, &HintView{Count: 2, Revealed: []string{"first"}, PenaltyPct: 10}, problems[0].Hints, "two concurrent calls reveal one hint")
	raw, err := json.Marshal(problems)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "SECRET")

	_, err = svc.revealHint(ctx, l, problemID, 2)
	require.ErrorIs(t, err, errNoMoreHints)
	_, err = svc.editorial(ctx, l, problemID)
	require.ErrorIs(t, err, errEditorialLocked)
	_, err = svc.giveUp(ctx, l, problemID)
	require.ErrorIs(t, err, errTooFewAttempts)

	for range giveUpAttempts {
		_, err = svc.submit(ctx, l, problemID, "python", "x")
		require.NoError(t, err)
	}
	_, err = svc.editorial(ctx, l, problemID)
	require.ErrorIs(t, err, errEditorialLocked, "attempts alone do not unlock it")
	_, err = svc.giveUp(ctx, l, problemID)
	require.NoError(t, err)
	body, err := svc.editorial(ctx, l, problemID)
	require.NoError(t, err)
	require.Equal(t, "SECRET-EDITORIAL", body.Markdown)

	judge.pass = true
	_, err = svc.submit(ctx, l, problemID, "python", "x")
	require.NoError(t, err)
	problems, err = svc.list(ctx, l, moduleID)
	require.NoError(t, err)
	require.True(t, problems[0].Solved)
	require.False(t, problems[0].Editorial.SolvedWithout, "solved after reading the editorial")
}
