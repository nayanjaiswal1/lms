package features

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// TestConfigVersionsBumpOnInputWrites: each kind of write Resolve depends on moves
// the counter of the scope it affects (and only that one), so a cached config
// keyed by the counters can never outlive the data it was built from.
func TestConfigVersionsBumpOnInputWrites(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var orgID, userID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('feat-ver', 'Feat ver') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('feat-ver@`+testdomain.Domain+`', 'F') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	versions := func() configVersions {
		t.Helper()
		v, err := repo.ConfigVersions(ctx, userID, orgID)
		if err != nil {
			t.Fatalf("versions: %v", err)
		}
		return v
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}

	before := versions()
	exec(`INSERT INTO org_feature_flags (org_id, feature_key, enabled, updated_by) VALUES ($1, 'wiki', false, $2)`, orgID, userID)
	afterOrg := versions()
	if afterOrg.Org <= before.Org || afterOrg.User != before.User || afterOrg.Global != before.Global {
		t.Fatalf("org flag write: %+v -> %+v, want only org bumped", before, afterOrg)
	}

	exec(`UPDATE users SET tier_id = tier_id WHERE id = $1`, userID)
	afterUser := versions()
	if afterUser.User <= afterOrg.User || afterUser.Org != afterOrg.Org {
		t.Fatalf("user tier write: %+v -> %+v, want only user bumped", afterOrg, afterUser)
	}

	exec(`UPDATE pricing_tiers SET name = name`)
	afterGlobal := versions()
	if afterGlobal.Global <= afterUser.Global || afterGlobal.User != afterUser.User {
		t.Fatalf("pricing write: %+v -> %+v, want only global bumped", afterUser, afterGlobal)
	}

	if _, err := repo.ConfigVersions(ctx, userID, ""); err != nil {
		t.Fatalf("versions without org: %v", err)
	}
}
