package gitlab

import "testing"

func TestPlanToTier(t *testing.T) {
	cases := []struct {
		plan     string
		wantTier string
		wantOK   bool
	}{
		{"ultimate", TierUltimate, true},
		{"Ultimate", TierUltimate, true},
		{"  ultimate  ", TierUltimate, true},
		{"premium", TierPremium, true},
		{"PREMIUM", TierPremium, true},
		{"free", "", false},
		{"starter", "", false},
		{"", "", false},
		{"bronze", "", false},
	}
	for _, tc := range cases {
		tier, ok := planToTier(tc.plan)
		if tier != tc.wantTier || ok != tc.wantOK {
			t.Errorf("planToTier(%q) = (%q, %v), want (%q, %v)", tc.plan, tier, ok, tc.wantTier, tc.wantOK)
		}
	}
}
