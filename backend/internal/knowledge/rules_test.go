package knowledge

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

func day(n int) time.Time { return t0.AddDate(0, 0, n) }

func hit(d, level, q int, src string) Attempt {
	return Attempt{Outcome: OutcomeHit, Level: level, Quality: q, Source: src, OccurredAt: day(d)}
}

func miss(d, level int, sig string) Attempt {
	return Attempt{Outcome: OutcomeMiss, Level: level, Quality: 0, Source: SourcePractice, ErrSig: sig, OccurredAt: day(d)}
}

func TestQualityFromScore(t *testing.T) {
	for score, want := range map[int]int{0: 0, 39: 0, 40: 1, 69: 1, 70: 2, 89: 2, 90: 3, 100: 3} {
		if got := QualityFromScore(score); got != want {
			t.Errorf("score %d: got %d want %d", score, got, want)
		}
	}
}

func TestClampOccurred(t *testing.T) {
	rec := t0
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{"zero is now", time.Time{}, rec},
		{"future clamped", rec.Add(time.Hour), rec},
		{"too old clamped", rec.Add(-48 * time.Hour), rec.Add(-ClockSkew)},
		{"inside window kept", rec.Add(-time.Hour), rec.Add(-time.Hour)},
	}
	for _, tc := range tests {
		if got := ClampOccurred(tc.in, rec); !got.Equal(tc.want) {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestFold(t *testing.T) {
	voided := hit(0, 0, 3, SourcePractice)
	voided.Voided = true
	tests := []struct {
		name       string
		rows       []Attempt
		now        time.Time
		wantStatus Status
		wantLevel  int
	}{
		{"empty is new", nil, day(0), StatusNew, 0},
		{"voided rows are ignored", []Attempt{voided}, day(0), StatusNew, 0},
		{"first hit is learning", []Attempt{hit(0, 0, 3, SourcePractice)}, day(0), StatusLearning, 1},
		{"miss opens a gap", []Attempt{hit(0, 0, 3, SourcePractice), miss(1, 1, "off by one")}, day(1), StatusGap, 0},
		{"three misses are stuck", []Attempt{miss(0, 0, "a"), miss(1, 0, "b"), miss(2, 0, "c")}, day(2), StatusStuck, 0},
		{"same-level hit after miss is not fixed", []Attempt{miss(0, 1, "a"), hit(1, 1, 3, SourcePractice)}, day(1), StatusGap, 1},
		{"higher-level hit after miss is fixed", []Attempt{miss(0, 1, "a"), hit(1, 2, 3, SourcePractice)}, day(1), StatusFixed, 1},
		{"weak hit does not level up", []Attempt{hit(0, 0, 1, SourcePractice)}, day(0), StatusLearning, 0},
		{"taught never counts", []Attempt{{Outcome: OutcomeTaught, OccurredAt: day(0)}}, day(0), StatusTaught, 0},
		{"known", []Attempt{{Outcome: OutcomeKnown, OccurredAt: day(0)}}, day(0), StatusKnown, 0},
		{"suppress wins", []Attempt{miss(0, 0, "a"), {Outcome: OutcomeSuppress, OccurredAt: day(1)}}, day(1), StatusSuppressed, 0},
		{"reset forgets", []Attempt{miss(0, 0, "a"), {Outcome: OutcomeReset, OccurredAt: day(1)}}, day(1), StatusNew, 0},
	}
	for _, tc := range tests {
		got := Fold(tc.rows, tc.now)
		if got.Status != tc.wantStatus || got.Level != tc.wantLevel {
			t.Errorf("%s: got %s/L%d want %s/L%d", tc.name, got.Status, got.Level, tc.wantStatus, tc.wantLevel)
		}
	}
}

func TestFoldIsOrderIndependent(t *testing.T) {
	rows := []Attempt{miss(0, 1, "a"), hit(1, 2, 3, SourcePractice), hit(3, 2, 2, SourcePractice)}
	rev := []Attempt{rows[2], rows[1], rows[0]}
	if a, b := Fold(rows, day(5)), Fold(rev, day(5)); a != b {
		t.Fatalf("fold depends on input order:\n%+v\n%+v", a, b)
	}
}

func masteryRows(src string, sameDay bool) []Attempt {
	rows := make([]Attempt, 0, 4)
	for i := range 4 {
		d := i * 2
		if sameDay {
			d = 0
		}
		rows = append(rows, hit(d, i, 3, src))
	}
	return rows
}

func TestFoldMastery(t *testing.T) {
	tests := []struct {
		name string
		rows []Attempt
		now  time.Time
		want Status
	}{
		{"two in-app sessions master", masteryRows(SourcePractice, false), day(7), StatusMastered},
		{"one session never masters", masteryRows(SourcePractice, true), day(1), StatusLearning},
		{"self reports alone are too light", masteryRows(SourceManual, false), day(7), StatusLearning},
		{"long overdue decays", masteryRows(SourcePractice, false), day(400), StatusLearning},
	}
	for _, tc := range tests {
		if got := Fold(tc.rows, tc.now).Status; got != tc.want {
			t.Errorf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
}

func TestFoldRollupAndSigLimit(t *testing.T) {
	long := make([]rune, 300)
	for i := range long {
		long[i] = 'x'
	}
	s := Fold([]Attempt{miss(0, 0, string(long))}, day(0))
	if len([]rune(s.LastErrSig)) != maxSigRunes {
		t.Fatalf("sig not truncated: %d", len([]rune(s.LastErrSig)))
	}
	if s.Rollup != "" {
		t.Fatalf("rollup before first checkpoint should be empty, got %q", s.Rollup)
	}
	var rows []Attempt
	for i := range RollupEvery {
		rows = append(rows, miss(i, 0, "sig"))
	}
	if got := Fold(rows, day(RollupEvery)).Rollup; got != "sig" {
		t.Fatalf("rollup at checkpoint: %q", got)
	}
}

func TestPrefsValidate(t *testing.T) {
	tests := []struct {
		name    string
		p       Prefs
		wantErr bool
	}{
		{"zero uses defaults", Prefs{}, false},
		{"defaults ok", DefaultPrefs(), false},
		{"cap too high", Prefs{DailyReviewCap: 500}, true},
		{"negative targets", Prefs{SessionTargets: -1}, true},
		{"returning too short", Prefs{ReturningAfterDays: 3}, true},
	}
	for _, tc := range tests {
		if err := tc.p.Validate(); (err != nil) != tc.wantErr {
			t.Errorf("%s: err=%v", tc.name, err)
		}
	}
}

func TestSelect(t *testing.T) {
	now := day(100)
	due := func(ref int, status Status, daysLate int) Candidate {
		return Candidate{Ref: ref, Status: status, IntervalDays: 5, DueAt: now.AddDate(0, 0, -daysLate)}
	}
	cands := []Candidate{due(1, StatusLearning, 1), due(2, StatusLearning, 10), due(3, StatusSuppressed, 50), due(4, StatusLearning, 5)}

	got := Select(cands, Prefs{SessionTargets: 2}, 0, now)
	if len(got) != 2 || got[0].Ref != 2 || got[1].Ref != 4 {
		t.Fatalf("most overdue first, suppressed excluded: %+v", got)
	}
	if got := Select(cands, Prefs{DailyReviewCap: 20}, 20, now); len(got) != 0 {
		t.Fatalf("daily cap reached must return none: %+v", got)
	}
	if got := Select(cands, Prefs{DailyReviewCap: 20, SessionTargets: 5}, 19, now); len(got) != 1 {
		t.Fatalf("only the cap remainder: %+v", got)
	}
}

func TestRankGoalDate(t *testing.T) {
	now := day(0)
	soon, far := now.AddDate(0, 0, 5), now.AddDate(0, 0, 300)
	base := Candidate{Status: StatusLearning, IntervalDays: 5, DueAt: now.AddDate(0, 0, -5)}
	near, distant := base, base
	near.GoalDate, distant.GoalDate = &soon, &far
	if Rank(near, now) <= Rank(distant, now) {
		t.Fatal("a nearer goal date must rank higher")
	}
}

func TestNextIndexEasyWin(t *testing.T) {
	rem := []Candidate{{Status: StatusGap, Level: 0}, {Status: StatusLearning, Level: 3}, {Status: StatusLearning, Level: 1}}
	if got := NextIndex(rem, 1, DefaultPrefs()); got != 0 {
		t.Fatalf("below fail limit keeps rank order, got %d", got)
	}
	if got := NextIndex(rem, 2, DefaultPrefs()); got != 2 {
		t.Fatalf("after fail limit pick lowest non-failing level, got %d", got)
	}
	if got := NextIndex(nil, 5, DefaultPrefs()); got != -1 {
		t.Fatalf("empty: %d", got)
	}
}

func TestIsReturningAndCanary(t *testing.T) {
	if IsReturning(time.Time{}, day(500), Prefs{}) {
		t.Fatal("never seen is not returning")
	}
	if !IsReturning(day(0), day(60), Prefs{}) || IsReturning(day(0), day(59), Prefs{}) {
		t.Fatal("returning threshold is 60 days")
	}
	if d, skip := CanaryInterval(5, true); d != CanaryPassDays || !skip {
		t.Fatalf("pass: %d %v", d, skip)
	}
	if d, skip := CanaryInterval(5, false); d != 5 || skip {
		t.Fatalf("fail: %d %v", d, skip)
	}
}
