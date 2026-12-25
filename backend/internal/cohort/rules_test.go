package cohort

import (
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func TestAllocateNeverPicksTheAuthorAndIsStable(t *testing.T) {
	subs := []authored{{"s1", "u1"}, {"s2", "u2"}, {"s3", "u3"}, {"s4", "u4"}}
	added, short := allocate(subs, nil, 2)
	if len(added) != 8 || short != 0 {
		t.Fatalf("added = %d, short = %d", len(added), short)
	}
	seen := map[pair]bool{}
	for _, p := range added {
		if p.Author == p.Reviewer || seen[p] {
			t.Fatalf("bad pair %+v", p)
		}
		seen[p] = true
	}
	if again, _ := allocate(subs, added, 2); len(again) != 0 {
		t.Fatalf("a second run added %d", len(again))
	}
	if added, short := allocate(subs[:2], nil, 2); len(added) != 2 || short != 2 {
		t.Fatalf("two submissions: added = %d, short = %d", len(added), short)
	}
	if added, short := allocate(subs[:1], nil, 2); len(added) != 0 || short != 1 {
		t.Fatalf("one submission: added = %d, short = %d", len(added), short)
	}
}

func TestAttendanceStatus(t *testing.T) {
	start := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	end := start.Add(100 * time.Minute)
	at := func(m int) *time.Time { return ptr(start.Add(time.Duration(m) * time.Minute)) }
	for name, c := range map[string]struct {
		joined, left *time.Time
		override     *string
		now          time.Time
		want         string
	}{
		"on time":         {at(-5), at(100), nil, end, StatusPresent},
		"late":            {at(11), nil, nil, end, StatusLate},
		"left early":      {at(0), at(74), nil, end, StatusPartial},
		"joined too late": {at(30), nil, nil, end, StatusPartial},
		"still running":   {at(0), nil, nil, *at(10), StatusPresent},
		"no record":       {nil, nil, nil, end, StatusAbsent},
		"not over yet":    {nil, nil, nil, *at(10), ""},
		"excused":         {nil, nil, ptr(StatusExcused), end, StatusExcused},
	} {
		if got := attendanceStatus(window{start, end, c.joined, c.left, c.override}, defaultGrading, c.now); got != c.want {
			t.Errorf("%s = %q, want %q", name, got, c.want)
		}
	}
}

func TestFinalGradeSpreadsMissingWeights(t *testing.T) {
	if got := finalGrade(defaultGrading, ptr(80.0), ptr(50.0), ptr(100.0), ptr(60.0)); *got != 70 {
		t.Errorf("all parts = %v", *got)
	}
	if got := finalGrade(defaultGrading, ptr(90.0), nil, nil, ptr(0.0)); *got != 51.43 {
		t.Errorf("a zero must count and missing parts must not: %v", *got)
	}
	if got := finalGrade(defaultGrading, nil, nil, nil, nil); got != nil {
		t.Errorf("no parts = %v", *got)
	}
	if (Grading{Assignments: 50, Quizzes: 20, Attendance: 10, Projects: 30, MinAttendedPercent: 75}).validate() == nil {
		t.Error("weights above 100 were accepted")
	}
}

func TestScoreApplication(t *testing.T) {
	qs := []FormQuestion{{ID: "a", Type: questionMCQ, Correct: "Go", Points: 1}, {ID: "b", Type: questionText, Points: 3}}
	if got := scoreApplication(qs, map[string]string{"a": " go "}, nil); *got != 100 {
		t.Errorf("before review = %v", *got)
	}
	if got := scoreApplication(qs, map[string]string{"a": "go"}, map[string]int{"b": 1}); *got != 50 {
		t.Errorf("after review = %v", *got)
	}
	if canMove(appRejected, appAccepted) || canMove(appWaitlisted, appWaitlisted) || !canMove(appWaitlisted, appAccepted) {
		t.Error("wrong transitions")
	}
}
