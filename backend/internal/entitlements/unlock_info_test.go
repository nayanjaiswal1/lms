package entitlements

import (
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/pricing"
)

func TestUnlockInfoFor_NeverOffersAnUpgradeThatCannotBeBought(t *testing.T) {
	infos := UnlockInfos{
		audience: pricing.AudienceIndividual,
		tiers: map[string]UnlockingTier{
			"certificates":  {Name: "Plus", OnSale: false},
			"system_design": {Name: "Pro", OnSale: true},
		},
	}

	planned := infos.For("certificates")
	if strings.Contains(planned.CTALabel, "Upgrade") || !strings.Contains(planned.Reason, "not on sale") {
		t.Fatalf("plan not on sale must not offer an upgrade, got %+v", planned)
	}
	if onSale := infos.For("system_design"); onSale.CTALabel != "Upgrade to Pro" {
		t.Fatalf("plan on sale should offer its upgrade, got %+v", onSale)
	}
	if missing := infos.For("load_test"); strings.Contains(missing.CTALabel, "Upgrade") {
		t.Fatalf("feature on no plan must not offer an upgrade, got %+v", missing)
	}
}
