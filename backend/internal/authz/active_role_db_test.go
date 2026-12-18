package authz

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestActiveRoleNarrowsPermissionsOnlyWhenFlagOn(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	org, user := seedOrgAndUser(t, pool, "active-role-org")
	seedMember(t, pool, org, user, "admin", "active", "tenant_admin", "member")
	exec(t, pool, `INSERT INTO user_permission_overrides (user_id, org_id, permission_id)
	               SELECT $1, $2, id FROM permissions WHERE code = 'integrity.review'`, user, org)

	var memberRole, instructorRole string
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE is_system AND name = 'member'`).Scan(&memberRole); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE is_system AND name = 'instructor'`).Scan(&instructorRole); err != nil {
		t.Fatal(err)
	}

	codes := func() []string {
		t.Helper()
		c, err := repo.GetEffectivePermissions(ctx, user, org)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	full := codes()
	if !slices.Contains(full, "admin.manage_org") || !slices.Contains(full, "practice.use") {
		t.Fatalf("both roles should apply with no active role: %v", full)
	}

	if err := repo.SetActiveRole(ctx, user, org, &instructorRole); !errors.Is(err, ErrRoleNotHeld) {
		t.Fatalf("switching to an unheld role: err = %v, want ErrRoleNotHeld", err)
	}
	if err := repo.SetActiveRole(ctx, user, org, &memberRole); err != nil {
		t.Fatal(err)
	}
	if got := codes(); !slices.Equal(got, full) {
		t.Fatalf("flag off must ignore the active role: %v", got)
	}
	if err := repo.SetActiveRole(ctx, user, org, &memberRole); err != nil {
		t.Fatal(err)
	}
	var switches int
	var after string
	if err := pool.QueryRow(ctx,
		`SELECT count(*), max(after_state->>'role') FROM audit_logs
		 WHERE org_id = $1 AND actor_user_id = $2 AND target_id = $2 AND action = 'user.role.switch'`,
		org, user).Scan(&switches, &after); err != nil {
		t.Fatal(err)
	}
	if switches != 1 || after != "member" {
		t.Fatalf("one audited switch to member expected (a repeat writes nothing), got %d to %q", switches, after)
	}

	exec(t, pool, `INSERT INTO org_feature_flags (org_id, feature_key, enabled, updated_by) VALUES ($1, 'role_switch', true, $2)`, org, user)
	acting := codes()
	if slices.Contains(acting, "admin.manage_org") || slices.Contains(acting, "integrity.review") || !slices.Contains(acting, "practice.use") {
		t.Fatalf("acting as member must hold only member codes: %v", acting)
	}
	holders, err := repo.OrgPermissionHolders(ctx, org, "admin.manage_org")
	if err != nil || !slices.Contains(holders, user) {
		t.Fatalf("recipient lists keep held roles: %v (err %v)", holders, err)
	}

	exec(t, pool, `DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`, user, memberRole)
	if got := codes(); !slices.Contains(got, "admin.manage_org") {
		t.Fatalf("a revoked active role falls back to every held role: %v", got)
	}

	if err := repo.SetActiveRole(ctx, user, org, nil); err != nil {
		t.Fatal(err)
	}
}
