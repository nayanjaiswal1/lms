package aiusage

import "testing"

func TestCostMicros(t *testing.T) {
	p, err := ParsePrices(`{"claude-sonnet-4-6": {"input": 3, "output": 15}, "claude": {"input": 1, "output": 1}}`, Price{Input: 0.3, Output: 2.5})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		model   string
		in, out int
		want    int64
	}{
		{"claude-sonnet-4-6-20250929", 1_000_000, 100_000, 4_500_000}, // longest prefix wins, dated suffix still matches
		{"claude-haiku", 1_000_000, 0, 1_000_000},                     // shorter prefix
		{"gemini-x", 1_000_000, 1_000_000, 2_800_000},                 // fallback
		{"gemini-x", 3, 1, 3},                                         // 0.9 + 2.5 rounds, never truncates to 0
	} {
		if got := p.CostMicros(tc.model, tc.in, tc.out); got != tc.want {
			t.Errorf("%s %d/%d = %d, want %d", tc.model, tc.in, tc.out, got, tc.want)
		}
	}
	if _, err := ParsePrices(`{"m": {"input": -1, "output": 1}}`, Price{}); err == nil {
		t.Error("negative price must be rejected at startup")
	}
	if _, err := ParsePrices(`[1]`, Price{}); err == nil {
		t.Error("non-object must be rejected")
	}
}
