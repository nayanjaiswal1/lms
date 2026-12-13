package db_test

import (
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestBackfillMemberRolesGrantsWhatSignUpWould(t *testing.T) {
	pool := testdb.New(t)
	const defaultOrg = "00000000-0000-0000-0000-000000000001"
	mustExec(t, pool, `INSERT INTO organizations (id, name, slug) VALUES ($1, 'Default', 'default-backfill') ON CONFLICT (id) DO NOTHING`, defaultOrg)
	mustExec(t, pool, `INSERT INTO organizations (id, name, slug) VALUES ('7e0f6c8a-1d2b-4c3e-9f40-5a6b7c8d9e01', 'Acme', 'acme-backfill')`)

	user := func(email string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(t.Context(), `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, email).Scan(&id); err != nil {
			t.Fatalf("user %s: %v", email, err)
		}
		return id
	}
	learner, owner, removed, loner := user("learner@backfill.test"), user("owner@backfill.test"), user("removed@backfill.test"), user("loner@backfill.test")
	const acme = "7e0f6c8a-1d2b-4c3e-9f40-5a6b7c8d9e01"
	mustExec(t, pool, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner'), ($1, $3, 'owner')`, acme, learner, owner)
	mustExec(t, pool, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', 'removed')`, acme, removed)

	if err := runMigrationFile(t, pool, "081_backfill_member_roles.sql"); err != nil {
		t.Fatalf("migration: %v", err)
	}
	if err := runMigrationFile(t, pool, "081_backfill_member_roles.sql"); err != nil {
		t.Fatalf("migration is not re-runnable: %v", err)
	}

	has := func(userID, orgID, code string) bool {
		return scalar(t, pool, `SELECT count(*) FROM effective_permissions WHERE user_id = $1 AND org_id = $2 AND code = $3`, userID, orgID, code) > 0
	}
	if !has(learner, acme, "practice.use") {
		t.Error("learner member has no practice.use, so labs and practice problems stay forbidden")
	}
	if !has(owner, acme, "admin.manage_security") || !has(owner, acme, "admin.manage_members") {
		t.Error("owner did not get tenant_admin and org_owner")
	}
	if has(removed, acme, "courses.view") {
		t.Error("a removed member was granted roles")
	}
	if !has(loner, defaultOrg, "courses.enroll") {
		t.Error("an account with no organization did not join the default one as a learner")
	}
	if n := scalar(t, pool, `SELECT count(*) FROM org_members WHERE user_id = $1`, learner); n != 1 {
		t.Errorf("learner with an organization got %d memberships, want 1", n)
	}
	if n := scalar(t, pool, `SELECT count(*) FROM org_members WHERE user_id = $1`, removed); n != 2 {
		t.Errorf("removed member has %d memberships, want the removed one plus the default organization", n)
	}
}
