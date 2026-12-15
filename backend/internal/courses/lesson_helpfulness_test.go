package courses

import "testing"

func TestRateHelpfulnessFlagsOnlyWithEnoughVotes(t *testing.T) {
	cases := []struct {
		up, down int
		pct      *int
		flagged  bool
	}{
		{up: 1, down: 3},
		{up: 2, down: 3, pct: ptr(40), flagged: true},
		{up: 3, down: 2, pct: ptr(60)},
		{up: 5, down: 0, pct: ptr(100)},
	}
	for _, tc := range cases {
		l := LessonHelpfulness{Helpful: tc.up, NotHelpful: tc.down}
		rateHelpfulness(&l)
		if (l.HelpfulPct == nil) != (tc.pct == nil) || (l.HelpfulPct != nil && *l.HelpfulPct != *tc.pct) || l.Flagged != tc.flagged {
			t.Errorf("%d up / %d down: pct=%v flagged=%v, want %v %v", tc.up, tc.down, l.HelpfulPct, l.Flagged, tc.pct, tc.flagged)
		}
	}
}

func ptr(n int) *int { return &n }
