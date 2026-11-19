package skillgap

import "testing"

func TestLevelFromPctBoundaries(t *testing.T) {
	cases := []struct {
		pct  float64
		want Level
	}{{49.99, Beginner}, {50, Intermediate}, {69.99, Intermediate}, {70, Advanced}, {84.99, Advanced}, {85, Expert}}
	for _, c := range cases {
		if got := LevelFromPct(c.pct); got != c.want {
			t.Errorf("LevelFromPct(%v) = %v, want %v", c.pct, got, c.want)
		}
	}
}

func TestAssessRequiresEvidence(t *testing.T) {
	if l, c := Assess(0, 0); l != Beginner || c != ConfidenceNone {
		t.Errorf("no activity: %v %s", l, c)
	}
	if l, c := Assess(4, 4); l != Beginner || c != ConfidenceLow {
		t.Errorf("thin evidence must not raise level: %v %s", l, c)
	}
	if l, c := Assess(5, 5); l != Expert || c != ConfidenceOK {
		t.Errorf("enough evidence: %v %s", l, c)
	}
}

func TestGapItemOmitsMetTargetsAndSorts(t *testing.T) {
	if _, ok := gapItem(Target{"go", Advanced}, Evidence{Correct: 9, Total: 10}); ok {
		t.Error("expert vs advanced target (negative gap) must be omitted")
	}
	if _, ok := gapItem(Target{"go", Intermediate}, Evidence{Correct: 6, Total: 10}); ok {
		t.Error("equal level (gap 0) must be omitted")
	}
	a, _ := gapItem(Target{"b", Advanced}, Evidence{})
	b, _ := gapItem(Target{"a", Advanced}, Evidence{})
	c, _ := gapItem(Target{"z", Expert}, Evidence{})
	items := []Item{a, b, c}
	sortItems(items)
	if items[0].Skill != "z" || items[1].Skill != "a" || items[2].Skill != "b" {
		t.Errorf("order: %v %v %v", items[0].Skill, items[1].Skill, items[2].Skill)
	}
}
