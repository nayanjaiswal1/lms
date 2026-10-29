package authz

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func roleIDByName(t *testing.T, s *AdminService, name string) string {
	t.Helper()
	var id string
	if err := s.adminRepo.pool.QueryRow(context.Background(),
		`SELECT id FROM roles WHERE is_system AND name = $1`, name).Scan(&id); err != nil {
		t.Fatalf("role %s: %v", name, err)
	}
	return id
}

// An org admin must not strip the owner's RBAC role, and the last owner cannot
// lose tenant_admin even by their own hand.
func TestAdminService_RBACWritesOutrankAndLastOwner(t *testing.T) {
	pool := testdb.New(t)
	svc := newDBService(pool)
	s := NewAdminService(NewAdminRepo(pool), NewAuditRepo(pool), svc, nil)
	ctx := context.Background()

	org, owner := seedOrgAndUser(t, pool, "rbac-outrank")
	_, admin := seedOrgAndUser(t, pool, "rbac-outrank-admin")
	seedMember(t, pool, org, owner, "owner", "active", "tenant_admin")
	seedMember(t, pool, org, admin, "admin", "active", "tenant_admin")
	tenantAdmin := roleIDByName(t, s, "tenant_admin")
	member := roleIDByName(t, s, "member")

	if err := s.RevokeRole(ctx, admin, org, owner, tenantAdmin); !errors.Is(err, ErrOutranked) {
		t.Fatalf("admin revoking owner's tenant_admin: err=%v, want ErrOutranked", err)
	}
	if err := s.AssignRole(ctx, admin, org, owner, member); !errors.Is(err, ErrOutranked) {
		t.Fatalf("admin assigning role to owner: err=%v, want ErrOutranked", err)
	}
	if err := s.RevokeRole(ctx, owner, org, owner, tenantAdmin); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("last owner revoking own tenant_admin: err=%v, want ErrLastOwner", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM user_roles WHERE user_id=$1 AND role_id=$2`, owner, tenantAdmin).Scan(&n); err != nil || n != 1 {
		t.Fatalf("owner tenant_admin rows = %d err=%v, want 1", n, err)
	}
}

// An admin must not mint another admin through RBAC: assigning tenant_admin,
// a custom role carrying owner-only permissions, or org_owner needs an owner.
func TestAdminService_AdminGrantsAreOwnerOnly(t *testing.T) {
	pool := testdb.New(t)
	svc := newDBService(pool)
	s := NewAdminService(NewAdminRepo(pool), NewAuditRepo(pool), svc, nil)
	ctx := context.Background()

	org, owner := seedOrgAndUser(t, pool, "rbac-ownergrant")
	_, admin := seedOrgAndUser(t, pool, "rbac-ownergrant-admin")
	_, learner := seedOrgAndUser(t, pool, "rbac-ownergrant-learner")
	seedMember(t, pool, org, owner, "owner", "active", "tenant_admin")
	seedMember(t, pool, org, admin, "admin", "active", "tenant_admin")
	seedMember(t, pool, org, learner, "learner", "active", "member")
	tenantAdmin := roleIDByName(t, s, "tenant_admin")
	orgOwner := roleIDByName(t, s, "org_owner")

	if err := s.AssignRole(ctx, admin, org, learner, tenantAdmin); !errors.Is(err, ErrOwnerOnly) {
		t.Fatalf("admin assigning tenant_admin: err=%v, want ErrOwnerOnly", err)
	}
	if err := s.AssignRole(ctx, owner, org, learner, orgOwner); !errors.Is(err, ErrOwnerOnly) {
		t.Fatalf("owner assigning org_owner via RBAC: err=%v, want ErrOwnerOnly", err)
	}
	if err := s.AssignRole(ctx, owner, org, learner, tenantAdmin); err != nil {
		t.Fatalf("owner assigning tenant_admin: %v", err)
	}
}

// A grantor must hold every permission it hands out.
func TestAdminService_GrantRequiresHeldPermission(t *testing.T) {
	pool := testdb.New(t)
	svc := newDBService(pool)
	s := NewAdminService(NewAdminRepo(pool), NewAuditRepo(pool), svc, nil)
	ctx := context.Background()

	org, owner := seedOrgAndUser(t, pool, "rbac-grant")
	_, learner := seedOrgAndUser(t, pool, "rbac-grant-learner")
	seedMember(t, pool, org, owner, "owner", "active", "member")
	seedMember(t, pool, org, learner, "learner", "active", "member")

	var permID string
	if err := pool.QueryRow(ctx,
		`SELECT p.id FROM permissions p WHERE p.is_active AND p.code = 'admin.manage_members'`).Scan(&permID); err != nil {
		t.Fatalf("permission lookup: %v", err)
	}
	// owner here holds only the member role, not admin.manage_members.
	if err := s.GrantUserPermission(ctx, owner, org, learner, permID); !errors.Is(err, ErrNotHeld) {
		t.Fatalf("grant of unheld permission: err=%v, want ErrNotHeld", err)
	}
}
