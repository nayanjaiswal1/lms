package labkinds

import (
	"slices"
	"testing"
)

func TestVerifyMatrixProvesTheGraderBothWays(t *testing.T) {
	runs := DebugKind{}.VerifyMatrix(VerifyInput{Issues: []VerifyIssue{
		{Label: "a", Cheats: []string{"hardcode"}}, {Label: "b", Masked: true},
	}})
	byName := map[string]VerifyRun{}
	for _, r := range runs {
		byName[r.Name] = r
	}
	broken := byName["broken"]
	if broken.Overlay != "" || !slices.Contains(broken.ExpectTasksFail, modeSymptom) || !slices.Equal(broken.ExpectIssuesFail, []int{0}) {
		t.Errorf("the untouched lab must fail its symptom, and only for issues that show: %+v", broken)
	}
	if step := byName["chain-step-1"]; step.Overlay != OverlayFix(1) || !slices.Equal(step.ExpectIssuesFail, []int{1}) {
		t.Errorf("fixing one issue must leave the next one failing: %+v", step)
	}
	if fix := byName["full-fix"]; fix.Overlay != OverlayFix(2) || fix.Seeds != debugFullFixSeeds || len(fix.ExpectTasksPass) != 2 {
		t.Errorf("the full fix must pass every task on every seed: %+v", fix)
	}
	if cheat := byName["cheat-1-1"]; !cheat.ExpectAnyRequiredFail || cheat.Overlay != OverlayCheat(0, 0) {
		t.Errorf("a cheat must be rejected: %+v", cheat)
	}
}

func TestFnMatch(t *testing.T) {
	cases := []struct {
		pattern, name string
		want          bool
	}{
		{"tests/*.py", "tests/test_a.py", true},
		{"test_?.py", "test_ab.py", false},
		{"*.test.js", "a.test.js", true},
		{"*.test.js", "a_test_js", false},
		{"[ab].go", "b.go", true},
		{"[ab.go", "b.go", false},
	}
	for _, c := range cases {
		if got := FnMatch(c.pattern, c.name); got != c.want {
			t.Errorf("FnMatch(%q, %q) = %v", c.pattern, c.name, got)
		}
	}
}
