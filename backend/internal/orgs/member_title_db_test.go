package orgs

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestMemberTitleIsLabelOnly(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	owner := rbacSeedUser(t, pool, "title-owner")
	org, err := NewOrgService(pool, nil, nil).Create(ctx, owner, CreateOrgRequest{Name: "Title Org", Slug: "title-org"})
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	learner := rbacSeedUser(t, pool, "title-learner")
	if _, err := pool.Exec(ctx,
		`INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', 'active')`, org.ID, learner,
	); err != nil {
		t.Fatalf("seed learner: %v", err)
	}
	sessionVersion := func() int {
		var v int
		if err := pool.QueryRow(ctx, `SELECT session_version FROM users WHERE id = $1`, learner).Scan(&v); err != nil {
			t.Fatalf("session version: %v", err)
		}
		return v
	}
	before := sessionVersion()
	rolesBefore := rbacRoles(t, pool, org.ID, learner)

	members := NewMemberService(pool, nil)
	row := memberRowID(t, pool, org.ID, learner)
	title := "Chief Executive Officer"
	got, err := members.Update(ctx, org.ID, owner, RoleOwner, row, UpdateMemberRequest{Title: &title})
	if err != nil {
		t.Fatalf("set title: %v", err)
	}
	if got.Title == nil || *got.Title != title || got.Role != RoleLearner {
		t.Fatalf("member = %+v, want learner titled %q", got, title)
	}
	if sessionVersion() != before {
		t.Fatal("a title change must not bump session_version")
	}
	if after := rbacRoles(t, pool, org.ID, learner); len(after) != len(rolesBefore) {
		t.Fatalf("roles changed: %v -> %v", rolesBefore, after)
	}

	blank := ""
	got, err = members.Update(ctx, org.ID, owner, RoleOwner, row, UpdateMemberRequest{Title: &blank})
	if err != nil || got.Title != nil {
		t.Fatalf("clear title: %+v, %v", got, err)
	}
}
