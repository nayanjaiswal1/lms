package authz

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/testdb"
)

// TestOrgPermissionHolders covers the effective_permissions filters: only
// active members, only active roles, and direct overrides count; other orgs
// never leak in.
func TestOrgPermissionHolders(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	const code = "admin.manage_org"

	org, admin := seedOrgAndUser(t, pool, "holders-org")
	other, otherAdmin := seedOrgAndUser(t, pool, "holders-other")
	_, suspended := seedOrgAndUser(t, pool, "holders-suspended")
	_, inactiveRole := seedOrgAndUser(t, pool, "holders-inactive-role")
	_, override := seedOrgAndUser(t, pool, "holders-override")
	_, suspendedOverride := seedOrgAndUser(t, pool, "holders-suspended-override")

	seedMember(t, pool, org, admin, "admin", "active", "tenant_admin")
	seedMember(t, pool, other, otherAdmin, "admin", "active", "tenant_admin")
	seedMember(t, pool, org, suspended, "admin", "suspended", "tenant_admin")
	seedMember(t, pool, org, inactiveRole, "learner", "active", "member")
	seedMember(t, pool, org, override, "learner", "active", "member")
	seedMember(t, pool, org, suspendedOverride, "learner", "suspended", "member")

	var customRole string
	if err := pool.QueryRow(ctx,
		`INSERT INTO roles (org_id, name, is_active) VALUES ($1, 'Disabled Admin', false) RETURNING id`, org,
	).Scan(&customRole); err != nil {
		t.Fatalf("seed custom role: %v", err)
	}
	exec(t, pool, `INSERT INTO role_permissions (role_id, permission_id) SELECT $1, id FROM permissions WHERE code = $2`, customRole, code)
	exec(t, pool, `INSERT INTO user_roles (user_id, role_id, org_id) VALUES ($1, $2, $3)`, inactiveRole, customRole, org)
	for _, u := range []string{override, suspendedOverride} {
		exec(t, pool, `INSERT INTO user_permission_overrides (user_id, org_id, permission_id)
		               SELECT $1, $2, id FROM permissions WHERE code = $3`, u, org, code)
	}

	got, err := repo.OrgPermissionHolders(ctx, org, code)
	if err != nil {
		t.Fatalf("OrgPermissionHolders: %v", err)
	}
	slices.Sort(got)
	want := []string{admin, override}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("holders = %v, want %v (admin, override)", got, want)
	}

	// Per-user resolution reads the same view.
	codes, err := repo.GetEffectivePermissions(ctx, override, org)
	if err != nil || !slices.Contains(codes, code) || !slices.Contains(codes, "practice.use") {
		t.Fatalf("override user codes = %v (err %v), want role grants plus %s", codes, err, code)
	}
	if codes, err := repo.GetEffectivePermissions(ctx, suspended, org); err != nil || len(codes) != 0 {
		t.Fatalf("suspended member codes = %v (err %v), want none", codes, err)
	}
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %.60q: %v", sql, err)
	}
}
