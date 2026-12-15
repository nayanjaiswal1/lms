package codingpractice

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/assessment"
)

func TestVerdictOf(t *testing.T) {
	ok := assessment.CaseResult{Passed: true, Status: statusAccepted}
	for name, tc := range map[string]struct {
		run  assessment.RunResult
		want string
	}{
		"all pass":      {assessment.RunResult{Status: "passed", TestsTotal: 1, TestsPassed: 1, Cases: []assessment.CaseResult{ok}}, statusAccepted},
		"first failure": {assessment.RunResult{Status: "failed", TestsTotal: 3, TestsPassed: 1, Cases: []assessment.CaseResult{ok, {Status: "tle"}, {Status: "wrong_answer"}}}, "tle"},
		"compile error": {assessment.RunResult{Status: runStatusError, TestsTotal: 2}, statusCompileError},
		"no cases ran":  {assessment.RunResult{Status: "passed"}, statusWrongAnswer},
	} {
		require.Equal(t, tc.want, verdictOf(tc.run), name)
	}
}

func TestRedactHidden(t *testing.T) {
	r := assessment.RunResult{Cases: []assessment.CaseResult{
		{Stdout: "sample", Stderr: "e"},
		{Hidden: true, Stdout: "secret input", Stderr: "secret trace"},
	}}
	redactHidden(&r)
	require.Equal(t, "sample", r.Cases[0].Stdout)
	require.Empty(t, r.Cases[1].Stdout)
	require.Empty(t, r.Cases[1].Stderr)
}

func TestBeatsPctHidesLowSamplesAndRoundsDown(t *testing.T) {
	require.Nil(t, beatsPct(minStandingSolvers-1, 3))
	require.Equal(t, 66, *beatsPct(6, 4))
	require.Equal(t, 0, *beatsPct(5, 0))
	require.Equal(t, 100, *beatsPct(5, 5))
}

func TestEstimateSuccessConfidenceCapsAndNoAttempts(t *testing.T) {
	require.Nil(t, estimateSuccess(0, 0))
	e := estimateSuccess(3, 4)
	require.InDelta(t, 0.75, e.Probability, 1e-9)
	require.InDelta(t, 0.2, e.Confidence, 1e-9)
	require.InDelta(t, 0.95, estimateSuccess(30, 40).Confidence, 1e-9)
}
