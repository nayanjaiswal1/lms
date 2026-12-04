package authz

import (
	"context"
	"github.com/mindforge/backend/internal/testdomain"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestUserRoleTrigger_OrgScopeEnforced(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	var orgID, otherOrgID, userID, roleID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ('trigger-org', 'Trigger Org') RETURNING id`,
	).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ('trigger-org-2', 'Trigger Org 2') RETURNING id`,
	).Scan(&otherOrgID); err != nil {
		t.Fatalf("seed other org: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('trigger-user@`+testdomain.Domain+`', 'Trigger User') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO roles (org_id, name) VALUES ($1, 'Custom Role') RETURNING id`, orgID,
	).Scan(&roleID); err != nil {
		t.Fatalf("seed role: %v", err)
	}

	if _, err := pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id, org_id) VALUES ($1, $2, $3)`,
		userID, roleID, orgID,
	); err != nil {
		t.Fatalf("INSERT INTO user_roles with matching org_id should succeed, got: %v", err)
	}

	if _, err := pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id, org_id) VALUES ($1, $2, $3)`,
		userID, roleID, otherOrgID,
	); err == nil {
		t.Fatal("expected org-scope violation for mismatched org_id, got no error")
	}

	var systemRoleID string
	if err := pool.QueryRow(ctx,
		`SELECT id FROM roles WHERE is_system = true LIMIT 1`,
	).Scan(&systemRoleID); err != nil {
		t.Fatalf("find seeded system role: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id, org_id) VALUES ($1, $2, $3)`,
		userID, systemRoleID, orgID,
	); err != nil {
		t.Fatalf("INSERT INTO user_roles with a system role should bypass the org check, got: %v", err)
	}
}
