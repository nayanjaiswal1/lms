package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// accessFixture is one org with a manager, a mentor of group A (with a student
// in its child group), group B the mentor does not touch, and one project in
// each of A, B and no group (workspace-origin).
type accessFixture struct {
	pool                         *pgxpool.Pool
	svc                          *Service
	org                          string
	manager, mentor              string
	student, stranger, otherMent string
	groupA, childA, groupB       string
	projA, projB, projNoGroup    string
}

func accessUser(t *testing.T, pool *pgxpool.Pool, orgID, role, tag string) string {
	t.Helper()
	ctx := context.Background()
	var id string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("gl-access-%s@"+testdomain.Domain, tag), tag).Scan(&id); err != nil {
		t.Fatalf("seed user %s: %v", tag, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, $3)`, orgID, id, role); err != nil {
		t.Fatalf("seed member %s: %v", tag, err)
	}
	if err := sysrole.Sync(ctx, pool, orgID, id, role, ""); err != nil {
		t.Fatalf("sync role %s: %v", tag, err)
	}
	return id
}

func accessGroup(t *testing.T, pool *pgxpool.Pool, orgID, createdBy, name string, parent *string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO groups (org_id, parent_id, name, slug, created_by) VALUES ($1, $2, $3, $3, $4) RETURNING id`,
		orgID, parent, name, createdBy).Scan(&id); err != nil {
		t.Fatalf("seed group %s: %v", name, err)
	}
	return id
}

func newAccessFixture(t *testing.T) accessFixture {
	t.Helper()
	ctx := context.Background()
	pool := testdb.New(t)
	// Unreachable Redis: the permission cache misses and falls through to the DB.
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	perms := authz.NewService(authz.NewRepo(pool), authz.NewCache(rdb))
	svc := NewService(pool, nil, nil, nil, nil, nil)
	svc.groups = groups.NewService(pool, perms)

	f := accessFixture{pool: pool, svc: svc}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('gl-access', 'gl-access') RETURNING id`).Scan(&f.org); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	f.manager = accessUser(t, pool, f.org, "instructor", "manager")
	f.mentor = accessUser(t, pool, f.org, "mentor", "mentor")
	f.otherMent = accessUser(t, pool, f.org, "mentor", "other-mentor")
	f.student = accessUser(t, pool, f.org, "learner", "student")
	f.stranger = accessUser(t, pool, f.org, "learner", "stranger")
	f.groupA = accessGroup(t, pool, f.org, f.manager, "a", nil)
	f.childA = accessGroup(t, pool, f.org, f.manager, "a-child", &f.groupA)
	f.groupB = accessGroup(t, pool, f.org, f.manager, "b", nil)
	for _, m := range []struct{ group, user, role string }{
		{f.groupA, f.mentor, groups.RoleMentor},
		{f.groupB, f.otherMent, groups.RoleMentor},
		{f.childA, f.student, groups.RoleStudent},
		// Mentors sit in the group too, but are not roster students.
		{f.childA, f.otherMent, groups.RoleMentor},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, $3)`, m.group, m.user, m.role); err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}
	mk := func(slug string, groupID *string) string {
		a, err := svc.repo.CreateAssignment(ctx, ProjectAssignment{
			OrgID: f.org, GroupID: groupID, Title: slug, Slug: slug, Visibility: VisibilityPrivate,
			RequiredApprovals: 1, DefaultBranch: "main", CreatedBy: f.manager,
		})
		if err != nil {
			t.Fatalf("seed project %s: %v", slug, err)
		}
		return a.ID
	}
	f.projA, f.projB, f.projNoGroup = mk("proj-a", &f.groupA), mk("proj-b", &f.groupB), mk("proj-none", nil)
	return f
}

func (f accessFixture) claims(userID string) *auth.Claims {
	return &auth.Claims{UserID: userID, OrgID: f.org}
}

func TestCreateAssignment_RejectsGroupOfAnotherOrg(t *testing.T) {
	f := newAccessFixture(t)
	var otherOrg string
	if err := f.pool.QueryRow(context.Background(), `INSERT INTO organizations (name, slug) VALUES ('gl-other', 'gl-other') RETURNING id`).Scan(&otherOrg); err != nil {
		t.Fatal(err)
	}
	foreign := accessGroup(t, f.pool, otherOrg, f.manager, "foreign", nil)
	_, err := f.svc.CreateAssignment(context.Background(), f.org, f.manager, ProjectAssignment{
		GroupID: &foreign, Title: "x", Slug: "x", Visibility: VisibilityPrivate, RequiredApprovals: 1, DefaultBranch: "main",
	})
	if !errors.Is(err, ErrGroupNotFound) {
		t.Fatalf("err = %v, want ErrGroupNotFound", err)
	}
}

func TestListAssignments_MentorSeesOnlyTheirGroups(t *testing.T) {
	f := newAccessFixture(t)
	ctx := context.Background()
	ids := func(list []ProjectAssignment) map[string]bool {
		m := map[string]bool{}
		for _, a := range list {
			m[a.ID] = true
		}
		return m
	}

	mentor, err := f.svc.ListAssignments(ctx, f.claims(f.mentor), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(mentor); len(got) != 1 || !got[f.projA] {
		t.Errorf("mentor list = %v, want only the project of their group", got)
	}

	manager, err := f.svc.ListAssignments(ctx, f.claims(f.manager), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(manager); len(got) != 3 {
		t.Errorf("manager list = %v, want all three projects including the group-less one", got)
	}

	if _, err := f.svc.ListAssignments(ctx, f.claims(f.mentor), &f.groupB); !errors.Is(err, ErrForbidden) {
		t.Errorf("mentor filtering on a group they do not mentor: err = %v, want ErrForbidden", err)
	}
}

func TestRequireProjectAccess_ScopesMentorsToTheirGroups(t *testing.T) {
	f := newAccessFixture(t)
	r := chi.NewRouter()
	r.With(f.svc.RequireProjectAccess(paramProject, groups.LevelMentor)).Get("/p/{projectID}",
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })

	cases := []struct {
		name    string
		user    string
		project string
		want    int
	}{
		{"mentor on own group's project", f.mentor, f.projA, http.StatusNoContent},
		{"mentor on another group's project", f.mentor, f.projB, http.StatusForbidden},
		{"mentor on a group-less project", f.mentor, f.projNoGroup, http.StatusForbidden},
		{"manager on a group-less project", f.manager, f.projNoGroup, http.StatusNoContent},
		{"malformed id", f.manager, "not-a-uuid", http.StatusNotFound},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/p/"+c.project, nil)
		req = req.WithContext(auth.SetClaims(req.Context(), f.claims(c.user)))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: status = %d, want %d", c.name, rec.Code, c.want)
		}
	}
}

func TestCreateTeamWithMembers_OnlySubtreeStudents(t *testing.T) {
	f := newAccessFixture(t)
	ctx := context.Background()
	// student sits in groupA's child, so counts for a project on groupA.
	if _, err := f.svc.CreateTeamWithMembers(ctx, f.org, f.manager, f.projA, "ok", "ok", []string{f.student}); err != nil {
		t.Fatalf("subtree student: %v", err)
	}
	for name, uid := range map[string]string{"a mentor of the subtree": f.otherMent, "a user outside the group": f.stranger} {
		_, err := f.svc.CreateTeamWithMembers(ctx, f.org, f.manager, f.projA, "bad-"+uid[:4], "bad-"+uid[:4], []string{uid})
		if !errors.Is(err, ErrNotGroupStudent) {
			t.Errorf("%s: err = %v, want ErrNotGroupStudent", name, err)
		}
	}
	// A group-less (workspace-origin) project skips the roster check.
	if _, err := f.svc.CreateTeamWithMembers(ctx, f.org, f.manager, f.projNoGroup, "free", "free", []string{f.stranger}); err != nil {
		t.Errorf("group-less project: %v", err)
	}
}
