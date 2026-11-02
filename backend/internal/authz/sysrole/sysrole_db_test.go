package sysrole_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func seedOrg(t *testing.T, pool *pgxpool.Pool, slug string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO organizations (slug, name) VALUES ($1, $1) RETURNING id`, slug,
	).Scan(&id); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	return id
}

func seedMember(t *testing.T, pool *pgxpool.Pool, orgID, local, label, status string) string {
	t.Helper()
	ctx := context.Background()
	var id string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		local+"@"+testdomain.Domain, local,
	).Scan(&id); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, $3, $4)`,
		orgID, id, label, status,
	); err != nil {
		t.Fatalf("seed member: %v", err)
	}
	return id
}

func grant(t *testing.T, pool *pgxpool.Pool, orgID, userID, roleID string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO user_roles (user_id, role_id, org_id) VALUES ($1, $2, $3)`, userID, roleID, orgID,
	); err != nil {
		t.Fatalf("grant role: %v", err)
	}
}

func systemRoleID(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`SELECT id FROM roles WHERE name = $1 AND is_system`, name,
	).Scan(&id); err != nil {
		t.Fatalf("system role %s: %v", name, err)
	}
	return id
}

func rolesOf(t *testing.T, pool *pgxpool.Pool, orgID, userID string) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		 WHERE ur.user_id = $1 AND ur.org_id = $2 ORDER BY r.name`, userID, orgID)
	if err != nil {
		t.Fatalf("list roles: %v", err)
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan role: %v", err)
		}
		names = append(names, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("list roles: %v", err)
	}
	return names
}

func assertRoles(t *testing.T, pool *pgxpool.Pool, orgID, userID string, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := rolesOf(t, pool, orgID, userID); !slices.Equal(got, want) {
		t.Fatalf("roles = %v, want %v", got, want)
	}
}

func TestSync_LabelChangeSwapsMappedRoleAndKeepsExtras(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	orgID := seedOrg(t, pool, "sysrole-swap")
	userID := seedMember(t, pool, orgID, "swap", "learner", "active")

	var customID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO roles (org_id, name) VALUES ($1, 'Reviewer') RETURNING id`, orgID,
	).Scan(&customID); err != nil {
		t.Fatalf("seed custom role: %v", err)
	}
	grant(t, pool, orgID, userID, customID)
	grant(t, pool, orgID, userID, systemRoleID(t, pool, "viewer"))

	if err := sysrole.Sync(ctx, pool, orgID, userID, "learner", ""); err != nil {
		t.Fatalf("sync learner: %v", err)
	}
	// Idempotent.
	if err := sysrole.Sync(ctx, pool, orgID, userID, "learner", ""); err != nil {
		t.Fatalf("sync learner again: %v", err)
	}
	assertRoles(t, pool, orgID, userID, "Reviewer", "member", "viewer")

	if err := sysrole.Sync(ctx, pool, orgID, userID, "instructor", "learner"); err != nil {
		t.Fatalf("sync instructor: %v", err)
	}
	assertRoles(t, pool, orgID, userID, "Reviewer", "instructor", "viewer")

	if err := sysrole.Sync(ctx, pool, orgID, userID, "admin", "instructor"); err != nil {
		t.Fatalf("sync admin: %v", err)
	}
	assertRoles(t, pool, orgID, userID, "Reviewer", "tenant_admin", "viewer")
}

func TestSync_OwnerAddsOrgOwnerOnTopOfTenantAdmin(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	orgID := seedOrg(t, pool, "sysrole-owner")
	userID := seedMember(t, pool, orgID, "owner", "owner", "active")

	if err := sysrole.Sync(ctx, pool, orgID, userID, "owner", ""); err != nil {
		t.Fatalf("sync owner: %v", err)
	}
	assertRoles(t, pool, orgID, userID, "org_owner", "tenant_admin")
	// Demotion drops org_owner (and with it admin.manage_security) but keeps tenant_admin.
	if err := sysrole.Sync(ctx, pool, orgID, userID, "admin", "owner"); err != nil {
		t.Fatalf("sync owner->admin: %v", err)
	}
	assertRoles(t, pool, orgID, userID, "tenant_admin")
	if err := sysrole.Sync(ctx, pool, orgID, userID, "owner", "admin"); err != nil {
		t.Fatalf("sync admin->owner: %v", err)
	}
	assertRoles(t, pool, orgID, userID, "org_owner", "tenant_admin")
}

func TestSync_RejectsUnknownLabel(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	orgID := seedOrg(t, pool, "sysrole-unknown")
	userID := seedMember(t, pool, orgID, "unknown", "learner", "active")

	if err := sysrole.Sync(ctx, pool, orgID, userID, "superuser", ""); err == nil {
		t.Fatal("expected error for unknown label")
	}
	if err := sysrole.Sync(ctx, pool, orgID, userID, "learner", "superuser"); err == nil {
		t.Fatal("expected error for unknown previous label")
	}
	assertRoles(t, pool, orgID, userID)
}
