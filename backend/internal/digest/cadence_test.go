package digest

import (
	"testing"
	"time"
)

func day(n int) time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)
}

func TestDueCadences_FirstDigestIsAnchorOnly(t *testing.T) {
	if got := DueCadences(time.Time{}, day(0)); got != nil {
		t.Fatalf("expected nil for zero anchor, got %v", got)
	}
}

func TestDueCadences_AnchorDayItselfIsNotDue(t *testing.T) {
	anchor := day(0)
	if got := DueCadences(anchor, anchor); got != nil {
		t.Fatalf("expected nil on the anchor day itself, got %v", got)
	}
}

func TestDueCadences_Merge(t *testing.T) {
	anchor := day(0)

	got := DueCadences(anchor, day(21))
	want := map[Cadence]bool{CadenceD3: true, CadenceWeekly: true}
	if len(got) != len(want) {
		t.Fatalf("expected %d cadences, got %v", len(want), got)
	}
	for _, c := range got {
		if !want[c] {
			t.Fatalf("unexpected cadence %v in %v", c, got)
		}
	}
}

func TestDueCadences_Monthly(t *testing.T) {
	anchor := day(0)

	got := DueCadences(anchor, day(30))
	want := map[Cadence]bool{CadenceD3: true, CadenceMonthly: true}
	if len(got) != len(want) {
		t.Fatalf("expected %d cadences, got %v", len(want), got)
	}
	for _, c := range got {
		if !want[c] {
			t.Fatalf("unexpected cadence %v in %v", c, got)
		}
	}
}

func TestMergeCadences_NoActivityNoDue(t *testing.T) {
	got := MergeCadences(false, nil)
	if ShouldSend(got) {
		t.Fatalf("expected ShouldSend=false when there is no activity and nothing due, got cadences %v", got)
	}
}

func TestMergeCadences_ActivityOnly(t *testing.T) {
	got := MergeCadences(true, nil)
	if !ShouldSend(got) || len(got) != 1 || got[0] != CadenceDaily {
		t.Fatalf("expected [daily], got %v", got)
	}
}

func TestMergeCadences_QuietNightButWeeklyDue(t *testing.T) {
	got := MergeCadences(false, []Cadence{CadenceWeekly})
	if !ShouldSend(got) || len(got) != 1 || got[0] != CadenceWeekly {
		t.Fatalf("expected [weekly], got %v", got)
	}
}

func TestMergeCadences_EverythingAtOnce(t *testing.T) {
	got := MergeCadences(true, []Cadence{CadenceD3, CadenceWeekly, CadenceMonthly})
	if len(got) != 4 {
		t.Fatalf("expected 4 merged cadences (1 email, never split), got %v", got)
	}
}

func TestWindowFor_LocalMidnight(t *testing.T) {
	ist := time.FixedZone("IST", 5*3600+1800)

	now := time.Date(2026, 1, 10, 21, 0, 0, 0, ist)
	midnight := time.Date(2026, 1, 10, 0, 0, 0, 0, ist)

	start, end := WindowFor([]Cadence{CadenceDaily}, now, ist)
	if !end.Equal(now) || !start.Equal(midnight) {
		t.Fatalf("daily: got [%v, %v), want [%v, %v)", start, end, midnight, now)
	}

	start, _ = WindowFor([]Cadence{CadenceDaily, CadenceWeekly, CadenceD3}, now, ist)
	if want := midnight.AddDate(0, 0, -6); !start.Equal(want) {
		t.Fatalf("weekly: got start %v, want %v", start, want)
	}
}
