package codingpractice

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type scriptedJudge struct{ pass bool }

func (j *scriptedJudge) Available() bool { return true }

func (j *scriptedJudge) Run(context.Context, string, string, assessment.CodingContent) (assessment.RunResult, error) {
	c := assessment.CaseResult{Passed: j.pass, Status: statusAccepted}
	if !j.pass {
		c.Status = statusWrongAnswer
	}
	r := assessment.RunResult{Status: "passed", TestsTotal: 1, Cases: []assessment.CaseResult{c}}
	if j.pass {
		r.TestsPassed = 1
	}
	return r, nil
}

func seedContestProblem(t *testing.T, pool *pgxpool.Pool, slug string) (orgID, userID, problemID string) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ($1, $1) RETURNING id`, slug).Scan(&orgID))
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'Org') RETURNING id`, slug+"@"+testdomain.Domain).Scan(&userID))
	var courseID, sectionID, moduleID string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO courses (org_id, creator_id, title, slug, status) VALUES ($1, $2, 'Course', $3, 'published') RETURNING id`, orgID, userID, slug).Scan(&courseID))
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO course_sections (course_id, title) VALUES ($1, 'S') RETURNING id`, courseID).Scan(&sectionID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO course_modules (course_id, section_id, title, type) VALUES ($1, $2, 'M', 'coding') RETURNING id`, courseID, sectionID).Scan(&moduleID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO coding_problems (module_id, position, title, difficulty, content)
		 VALUES ($1, 0, 'Two Sum', 'easy', '{"prompt":"p","languages":["python"],"test_cases":[{"id":"t","stdin":"1","expected":"1"}]}') RETURNING id`,
		moduleID).Scan(&problemID))
	return orgID, userID, problemID
}

func TestContestLifecycle(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	judge := &scriptedJudge{}
	svc := &service{pool: pool, exec: judge, timeout: time.Second}

	orgID, organiserID, problemID := seedContestProblem(t, pool, "contest-org")
	_, _, foreignProblem := seedContestProblem(t, pool, "contest-other")
	player, latecomer := "", ""
	for i, dst := range []*string{&player, &latecomer} {
		require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
			fmt.Sprintf("player%d@%s", i, testdomain.Domain), fmt.Sprintf("P%d", i)).Scan(dst))
	}
	organiser := learner{orgID, organiserID}
	in := ContestInput{Title: "Weekly", Scoring: scoringICPC, StartsAt: time.Now().Add(time.Hour), EndsAt: time.Now().Add(2 * time.Hour),
		Problems: []ContestProblemInput{{ProblemID: foreignProblem, Points: 100}}}

	_, err := svc.createContest(ctx, organiser, in)
	require.ErrorIs(t, err, errContestBadProblems, "another org's problem is rejected")

	in.Problems[0].ProblemID = problemID
	c, err := svc.createContest(ctx, organiser, in)
	require.NoError(t, err)
	require.Equal(t, phaseDraft, c.Phase)
	_, err = svc.registerContest(ctx, learner{orgID, player}, c.ID)
	require.ErrorIs(t, err, errContestNotFound, "a draft is invisible to learners")

	_, err = svc.publishContest(ctx, organiser, c.ID)
	require.NoError(t, err)
	_, err = svc.registerContest(ctx, organiser, c.ID)
	require.ErrorIs(t, err, errContestOrganiser)
	_, err = svc.registerContest(ctx, learner{orgID, player}, c.ID)
	require.NoError(t, err)

	_, err = svc.contestSubmit(ctx, learner{orgID, player}, c.ID, problemID, "python", "x")
	require.ErrorIs(t, err, errContestNotRunning, "no submissions before the start")
	got, err := svc.getContest(ctx, learner{orgID, player}, false, c.ID)
	require.NoError(t, err)
	require.Empty(t, got.Problems[0].Title, "problem titles stay hidden until the start")

	_, err = pool.Exec(ctx, `UPDATE contests SET starts_at = now() - interval '10 minutes', ends_at = now() + interval '1 hour' WHERE id = $1`, c.ID)
	require.NoError(t, err)
	_, err = svc.updateContest(ctx, organiser, c.ID, ContestInput{Title: "Late", Scoring: scoringICPC, StartsAt: time.Now().Add(time.Hour),
		EndsAt: time.Now().Add(2 * time.Hour), Problems: in.Problems})
	require.ErrorIs(t, err, errContestStarted)
	_, err = svc.registerContest(ctx, learner{orgID, latecomer}, c.ID)
	require.ErrorIs(t, err, errContestClosed, "no late join unless the contest allows it")
	_, err = svc.contestSubmit(ctx, learner{orgID, latecomer}, c.ID, problemID, "python", "x")
	require.ErrorIs(t, err, errContestNotEntered)

	judge.pass = false
	res, err := svc.contestSubmit(ctx, learner{orgID, player}, c.ID, problemID, "python", "x")
	require.NoError(t, err)
	require.False(t, res.Solved)
	judge.pass = true
	res, err = svc.contestSubmit(ctx, learner{orgID, player}, c.ID, problemID, "python", "y")
	require.NoError(t, err)
	require.True(t, res.Solved)

	board, err := svc.contestBoard(ctx, learner{orgID, player}, false, c.ID)
	require.NoError(t, err)
	require.Len(t, board.Rows, 1)
	require.Equal(t, 1, board.Rows[0].Solved)
	require.Equal(t, 30, board.Rows[0].PenaltyMinutes, "10 minutes in plus 20 for the wrong attempt")

	_, err = pool.Exec(ctx, `UPDATE contests SET starts_at = now() - interval '2 hours', ends_at = now() - interval '1 minute' WHERE id = $1`, c.ID)
	require.NoError(t, err)
	_, err = svc.contestSubmit(ctx, learner{orgID, player}, c.ID, problemID, "python", "z")
	require.ErrorIs(t, err, errContestNotRunning, "late submissions are refused")

	n, err := svc.finalizeDue(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	var rank int
	require.NoError(t, pool.QueryRow(ctx, `SELECT rank FROM contest_results WHERE contest_id = $1 AND user_id = $2`, c.ID, player).Scan(&rank))
	require.Equal(t, 1, rank)
	n, err = svc.finalizeDue(ctx)
	require.NoError(t, err)
	require.Zero(t, n, "a contest is finalized once")
}
