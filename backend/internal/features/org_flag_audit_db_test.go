package features

import (
	"context"
	"slices"
	"testing"

	"github.com/redis/go-redis/v9"

	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// A platform admin's org flag change is audited with the old and new state;
// clearing a flag that was never set writes nothing.
func TestOrgFeatureFlagChangesAreAudited(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	svc := NewService(NewRepo(pool), ent.NewService(ent.NewRepo(pool), ""), rdb)

	var orgID, admin string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('flag-audit', 'F') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'fa') RETURNING id`, "fa@"+testdomain.Domain).Scan(&admin); err != nil {
		t.Fatal(err)
	}
	key := alwaysOrgEnabled[0]
	target := orgID + "/" + key

	if err := svc.ClearOrgFeatureFlag(ctx, orgID, key, admin); err != nil { // nothing to clear
		t.Fatal(err)
	}
	if err := svc.SetOrgFeatureFlag(ctx, orgID, key, false, admin); err != nil {
		t.Fatal(err)
	}
	if err := svc.ClearOrgFeatureFlag(ctx, orgID, key, admin); err != nil {
		t.Fatal(err)
	}
	want := []string{"org_feature.set org_feature:" + target, "org_feature.cleared org_feature:" + target}
	if got := auditassert.Rows(t, pool, admin); !slices.Equal(got, want) {
		t.Fatalf("audit = %v, want %v", got, want)
	}
}
