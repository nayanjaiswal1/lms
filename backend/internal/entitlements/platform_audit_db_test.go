package entitlements

import (
	"context"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// Every tier or plan-limit change a platform admin makes lands in
// platform_audit_logs, and a no-op does not.
func TestPlatformMutationsAreAudited(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(NewRepo(pool), "")

	var admin, user, org string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'pa-admin') RETURNING id`, "pa-admin@"+testdomain.Domain).Scan(&admin); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'pa-user') RETURNING id`, "pa-user@"+testdomain.Domain).Scan(&user); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, status) VALUES ('PA Org', 'pa-org', 'active') RETURNING id`).Scan(&org); err != nil {
		t.Fatal(err)
	}

	if err := svc.SetAccountTier(ctx, "user", user, "individual_plus", "", admin); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetAccountTier(ctx, "user", user, "individual_plus", "", admin); err != nil { // no-op
		t.Fatal(err)
	}
	if err := svc.SetAccountTier(ctx, "org", org, "org_growth", "", admin); err != nil {
		t.Fatal(err)
	}
	on := true
	if err := svc.UpsertPlanLimit(ctx, PlanLimit{TierID: "individual_plus", FeatureKey: IndividualGateKeys[0], Kind: KindGate, BoolValue: &on}, admin); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"user_tier_changed user:" + user,
		"org_tier_changed org:" + org,
		"plan_limit_set plan_limit:individual_plus/" + IndividualGateKeys[0],
	}
	if got := auditassert.Rows(t, pool, admin); !slices.Equal(got, want) {
		t.Fatalf("audit rows = %v, want %v", got, want)
	}
}
