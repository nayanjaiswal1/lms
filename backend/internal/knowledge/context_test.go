package knowledge

import (
	"fmt"
	"strings"
	"testing"
)

// A learner with 500 points still gets a plan under the token cap, shed in the
// documented order: rollups, error detail, clusters, then the lowest-ranked targets.
func TestContextFitHoldsTokenCapWith500Points(t *testing.T) {
	cands := make([]Candidate, 0, 500)
	for i := 1; i <= 500; i++ {
		cands = append(cands, Candidate{Ref: i, Cluster: fmt.Sprintf("c%d", i%9), Status: StatusGap, Level: i % 5, IntervalDays: 3, DueAt: day(-i)})
	}
	ranked := Ranked(cands, day(0))
	long := strings.Repeat("x", 400)
	c := Context{Mode: ModeReturning, T: []Target{}}
	for _, r := range ranked[:Room(Prefs{SessionTargets: 5, DailyReviewCap: 20}, 0)] {
		c.T = append(c.T, Target{R: r.Ref, C: "go/concurrency", P: long[:60], L: r.Level, M: StatusGap, E: "misconception", S: long, Ru: long})
	}
	for i := 0; i < maxClusters; i++ {
		c.Cl = append(c.Cl, Cluster{K: fmt.Sprintf("cluster-%d", i), NPts: 50, Mastered: 10, Gaps: 5, LastSeen: "2026-01-01"})
	}
	if EstimateTokens(c) <= MaxContextTokens {
		t.Fatalf("fixture must start over the cap, got %d", EstimateTokens(c))
	}
	c.fit(0)
	if got := EstimateTokens(c); got > MaxContextTokens {
		t.Errorf("plan is %d tokens, cap %d", got, MaxContextTokens)
	}
	if len(c.T) == 0 || c.T[0].R != ranked[0].Ref {
		t.Errorf("highest-ranked target must survive first, got %+v", c.T)
	}
	if len(c.T) < 5 && c.Next == "" {
		t.Error("dropped targets must set next")
	}
}
