package codingpractice

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBuildBoardICPC(t *testing.T) {
	start := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	at := func(min int) time.Time { return start.Add(time.Duration(min) * time.Minute) }
	users := []boardUser{{"a", "Ann"}, {"b", "Bob"}, {"c", "Cid"}, {"d", "Dee"}}
	attempts := []boardAttempt{
		{"a", "p1", statusWrongAnswer, at(5)},
		{"a", "p1", statusCompileError, at(6)},
		{"a", "p1", statusAccepted, at(10)},
		{"a", "p1", statusWrongAnswer, at(11)},
		{"a", "p2", statusWrongAnswer, at(40)},
		{"b", "p1", statusAccepted, at(30)},
		{"c", "p2", statusAccepted, at(20)},
		{"c", "p1", statusAccepted, at(10)},
	}
	rows := buildBoard(start, scoringICPC, []string{"p1", "p2"}, map[string]int{"p1": 100, "p2": 100}, users, attempts)

	require.Equal(t, "c", rows[0].UserID, "two solves outrank one")
	require.Equal(t, 30, rows[0].PenaltyMinutes)
	require.Equal(t, []string{"a", "b"}, []string{rows[1].UserID, rows[2].UserID}, "equal penalty orders by name")
	require.Equal(t, 30, rows[1].PenaltyMinutes, "10 min + 20 per wrong attempt; compile errors and attempts after the solve and on unsolved problems add nothing")
	require.Equal(t, 2, rows[1].Rank)
	require.Equal(t, 2, rows[2].Rank, "same solved and penalty share a rank")
	require.Equal(t, 2, rows[1].Cells[0].Attempts)
	require.Equal(t, 1, rows[1].Cells[1].Attempts)
	require.False(t, rows[1].Cells[1].Solved)
	require.Equal(t, "d", rows[3].UserID)
	require.Equal(t, 4, rows[3].Rank)
}

func TestBuildBoardPointsBreaksTiesByLastAccepted(t *testing.T) {
	start := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	users := []boardUser{{"a", "Ann"}, {"b", "Bob"}, {"c", "Cid"}}
	attempts := []boardAttempt{
		{"a", "hard", statusAccepted, start.Add(50 * time.Minute)},
		{"b", "easy", statusAccepted, start.Add(5 * time.Minute)},
		{"b", "mid", statusAccepted, start.Add(40 * time.Minute)},
		{"c", "hard", statusAccepted, start.Add(30 * time.Minute)},
	}
	rows := buildBoard(start, scoringPoints, []string{"easy", "mid", "hard"}, map[string]int{"easy": 100, "mid": 200, "hard": 300}, users, attempts)
	require.Equal(t, []string{"c", "b", "a"}, []string{rows[0].UserID, rows[1].UserID, rows[2].UserID})
	require.Equal(t, []int{1, 2, 3}, []int{rows[0].Rank, rows[1].Rank, rows[2].Rank})
	require.Equal(t, 300, rows[1].Score)
}

func TestNormalizeContestInput(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	valid := func() ContestInput {
		return ContestInput{
			Title: " Weekly ", StartsAt: now.Add(time.Hour), EndsAt: now.Add(3 * time.Hour),
			Problems: []ContestProblemInput{{ProblemID: "6f1f5f0e-8a3c-4d4b-9a51-1b2c3d4e5f60"}},
		}
	}
	in := valid()
	require.Empty(t, normalizeContestInput(&in, now))
	require.Equal(t, "Weekly", in.Title)
	require.Equal(t, scoringICPC, in.Scoring)
	require.Equal(t, defaultProblemPts, in.Problems[0].Points)

	for name, tc := range map[string]struct {
		mut   func(*ContestInput)
		field string
	}{
		"start in the past":       {func(c *ContestInput) { c.StartsAt = now.Add(-time.Minute) }, "starts_at"},
		"ends before start":       {func(c *ContestInput) { c.EndsAt = c.StartsAt }, "ends_at"},
		"longer than 14 days":     {func(c *ContestInput) { c.EndsAt = c.StartsAt.Add(15 * 24 * time.Hour) }, "ends_at"},
		"freeze covers it all":    {func(c *ContestInput) { c.FreezeMinutes = 120 }, "freeze_minutes"},
		"duplicate problem":       {func(c *ContestInput) { c.Problems = append(c.Problems, c.Problems[0]) }, "problems"},
		"unknown scoring":         {func(c *ContestInput) { c.Scoring = "elo" }, "scoring"},
		"no problems":             {func(c *ContestInput) { c.Problems = nil }, "problems"},
		"points out of range":     {func(c *ContestInput) { c.Problems[0].Points = 10001 }, "problems"},
		"blank title after trims": {func(c *ContestInput) { c.Title = "   " }, "title"},
	} {
		in := valid()
		tc.mut(&in)
		require.Contains(t, normalizeContestInput(&in, now), tc.field, name)
	}
}
