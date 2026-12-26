package authz

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/auth"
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

	if err := s.GrantUserPermission(ctx, owner, org, learner, permID); !errors.Is(err, ErrNotHeld) {
		t.Fatalf("grant of unheld permission: err=%v, want ErrNotHeld", err)
	}
}

func TestRBACRead_ViewMembersSeesRoleNamesOnly(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	h := New(pool, redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1}), nil)
	org, admin := seedOrgAndUser(t, pool, "rbac-read-admin")
	_, mentor := seedOrgAndUser(t, pool, "rbac-read-mentor")
	seedMember(t, pool, org, admin, "admin", "active", "tenant_admin")
	seedMember(t, pool, org, mentor, "mentor", "active", "mentor")

	r := chi.NewRouter()
	h.RegisterRoutes(r)
	get := func(userID, path string) (int, string) {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req = req.WithContext(auth.SetClaims(ctx, &auth.Claims{UserID: userID, OrgID: org}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	if code, _ := get(mentor, "/api/admin/rbac/permissions"); code != http.StatusForbidden {
		t.Errorf("mentor permission catalogue: %d, want 403", code)
	}
	code, body := get(mentor, "/api/admin/rbac/roles")
	if code != http.StatusOK || strings.Contains(body, "description") || strings.Contains(body, "is_editable") {
		t.Errorf("mentor roles: %d %s, want 200 with ids and names only", code, body)
	}
	if code, body := get(admin, "/api/admin/rbac/roles"); code != http.StatusOK || !strings.Contains(body, "description") {
		t.Errorf("admin roles: %d %s, want full records", code, body)
	}
	if code, _ := get(admin, "/api/admin/rbac/permissions"); code != http.StatusOK {
		t.Errorf("admin permission catalogue: %d, want 200", code)
	}
}

func TestDeleteRoleRefusesRolesInUse(t *testing.T) {
	pool := testdb.New(t)
	s := NewAdminService(NewAdminRepo(pool), NewAuditRepo(pool), newDBService(pool), nil)
	ctx := context.Background()
	org, owner := seedOrgAndUser(t, pool, "rbac-delete-role")
	otherOrg, _ := seedOrgAndUser(t, pool, "rbac-delete-role-other")
	seedMember(t, pool, org, owner, "owner", "active", "tenant_admin")

	if _, err := s.CreateRole(ctx, owner, org, CreateRoleRequest{Name: "QA <b>role</b>"}); !errors.Is(err, ErrRoleName) {
		t.Fatalf("role name with markup: %v, want ErrRoleName", err)
	}
	role, err := s.CreateRole(ctx, owner, org, CreateRoleRequest{Name: "content-reviewer"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id, org_id) VALUES ($1, $2, $3)`, owner, role.ID, org); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteRole(ctx, owner, org, role.ID); !errors.Is(err, ErrRoleInUse) {
		t.Fatalf("delete assigned role: %v, want ErrRoleInUse", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM user_roles WHERE role_id = $1`, role.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteRole(ctx, owner, otherOrg, role.ID); !isNotFound(err) {
		t.Fatalf("delete from another org: %v, want not found", err)
	}
	if err := s.DeleteRole(ctx, owner, org, role.ID); err != nil {
		t.Fatalf("delete unused role: %v", err)
	}
}
