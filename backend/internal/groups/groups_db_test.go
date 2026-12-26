package groups

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type fixture struct {
	pool *pgxpool.Pool
	svc  *Service
	org  string

	root, child, leaf, sibling string
	manager, rootMentor        string
	leafMember, outsider       string
}

func seedUser(t *testing.T, pool *pgxpool.Pool, orgID, role, tag string) string {
	t.Helper()
	ctx := context.Background()
	var id string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("groups-%s@"+testdomain.Domain, tag), tag).Scan(&id); err != nil {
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

func seedGroup(t *testing.T, pool *pgxpool.Pool, orgID, createdBy, name string, parent *string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO groups (org_id, parent_id, name, slug, created_by) VALUES ($1, $2, $3, $3, $4) RETURNING id`,
		orgID, parent, name, createdBy).Scan(&id); err != nil {
		t.Fatalf("seed group %s: %v", name, err)
	}
	return id
}

func seedOrg(t *testing.T, pool *pgxpool.Pool, slug string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO organizations (name, slug) VALUES ($1, $1) RETURNING id`, slug).Scan(&id); err != nil {
		t.Fatalf("seed org %s: %v", slug, err)
	}
	return id
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	pool := testdb.New(t)

	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	perms := authz.NewService(authz.NewRepo(pool), authz.NewCache(rdb))
	f := fixture{pool: pool, svc: NewService(pool, perms), org: seedOrg(t, pool, "groups-org")}
	f.manager = seedUser(t, pool, f.org, "instructor", "manager")
	f.rootMentor = seedUser(t, pool, f.org, "mentor", "root-mentor")
	f.leafMember = seedUser(t, pool, f.org, "learner", "leaf-member")
	f.outsider = seedUser(t, pool, f.org, "learner", "outsider")
	f.root = seedGroup(t, pool, f.org, f.manager, "root", nil)
	f.child = seedGroup(t, pool, f.org, f.manager, "child", &f.root)
	f.leaf = seedGroup(t, pool, f.org, f.manager, "leaf", &f.child)
	f.sibling = seedGroup(t, pool, f.org, f.manager, "sibling", nil)
	for _, m := range []struct{ group, user, role string }{
		{f.root, f.rootMentor, RoleMentor},
		{f.leaf, f.leafMember, RoleStudent},
	} {
		if _, err := pool.Exec(context.Background(),
			`INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, $3)`, m.group, m.user, m.role); err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}
	return f
}

func (f fixture) claims(userID string) *auth.Claims {
	return &auth.Claims{UserID: userID, OrgID: f.org}
}

func TestAccessLevels(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	otherOrg := seedOrg(t, f.pool, "groups-other-org")
	foreigner := seedUser(t, f.pool, otherOrg, "instructor", "foreigner")

	cases := []struct {
		name   string
		claims *auth.Claims
		group  string
		want   Level
		err    error
	}{
		{"manager on any group", f.claims(f.manager), f.sibling, LevelManager, nil},
		{"ancestor mentor reaches descendants", f.claims(f.rootMentor), f.leaf, LevelMentor, nil},
		{"mentor stops at the subtree edge", f.claims(f.rootMentor), f.sibling, LevelNone, nil},
		{"direct member", f.claims(f.leafMember), f.leaf, LevelMember, nil},
		{"member of a child is not a member of its parent", f.claims(f.leafMember), f.child, LevelNone, nil},
		{"outsider", f.claims(f.outsider), f.leaf, LevelNone, nil},
		{"manager of another org gets not found", &auth.Claims{UserID: foreigner, OrgID: otherOrg}, f.leaf, LevelNone, ErrNotFound},
	}
	for _, c := range cases {
		got, err := f.svc.Access(ctx, c.claims, c.group)
		if !errors.Is(err, c.err) || got != c.want {
			t.Errorf("%s: got (%v, %v), want (%v, %v)", c.name, got, err, c.want, c.err)
		}
	}
}

func TestMoveRejectsCyclesAndForeignParents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	otherOrg := seedOrg(t, f.pool, "groups-move-other-org")
	foreignUser := seedUser(t, f.pool, otherOrg, "instructor", "move-foreigner")
	foreignGroup := seedGroup(t, f.pool, otherOrg, foreignUser, "foreign", nil)

	if err := f.svc.Move(ctx, f.org, f.root, &f.leaf); !errors.Is(err, ErrCyclicParent) {
		t.Errorf("moving a group under its own descendant: err = %v, want ErrCyclicParent", err)
	}
	if err := f.svc.Move(ctx, f.org, f.root, &f.root); !errors.Is(err, ErrCyclicParent) {
		t.Errorf("moving a group under itself: err = %v, want ErrCyclicParent", err)
	}
	if err := f.svc.Move(ctx, f.org, f.leaf, &foreignGroup); !errors.Is(err, ErrInvalidParent) {
		t.Errorf("cross-org parent: err = %v, want ErrInvalidParent", err)
	}
	if err := f.svc.Move(ctx, f.org, f.leaf, &f.sibling); err != nil {
		t.Errorf("valid move: %v", err)
	}
}

func TestConcurrentOppositeMovesExactlyOneSucceeds(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a := seedGroup(t, f.pool, f.org, f.manager, "race-a", nil)
	b := seedGroup(t, f.pool, f.org, f.manager, "race-b", nil)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	start := make(chan struct{})
	for i, mv := range []struct{ id, parent string }{{a, b}, {b, a}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = f.svc.Move(ctx, f.org, mv.id, &mv.parent)
		}()
	}
	close(start)
	wg.Wait()

	ok, cyclic := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrCyclicParent):
			cyclic++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if ok != 1 || cyclic != 1 {
		t.Fatalf("results = %v, want exactly one success and one ErrCyclicParent", errs)
	}
}

func TestAddStudentsEnrollsInAncestorCourses(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	var course string
	if err := f.pool.QueryRow(ctx,
		`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Group course', 'groups-c') RETURNING id`,
		f.org, f.manager).Scan(&course); err != nil {
		t.Fatalf("seed course: %v", err)
	}
	if _, err := f.pool.Exec(ctx,
		`INSERT INTO content_assignments (content_type, content_id, assignee_type, assignee_id, assigned_by)
		 VALUES ('course', $1, $2, $3, $4)`, course, AssigneeGroup, f.root, f.manager); err != nil {
		t.Fatalf("seed course assignment: %v", err)
	}

	if _, err := f.svc.AddStudents(ctx, f.org, f.leaf, f.manager, []string{f.outsider}); err != nil {
		t.Fatalf("AddStudents: %v", err)
	}
	var enrolled bool
	if err := f.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM enrollments WHERE user_id = $1 AND course_id = $2 AND group_id = $3)`,
		f.outsider, course, f.root).Scan(&enrolled); err != nil || !enrolled {
		t.Fatalf("student added to a leaf must be enrolled in the root's course: enrolled=%v err=%v", enrolled, err)
	}
}

func TestSetRoleDemotesMentorAndEnrolls(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	var course string
	if err := f.pool.QueryRow(ctx,
		`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Role course', 'groups-r') RETURNING id`,
		f.org, f.manager).Scan(&course); err != nil {
		t.Fatalf("seed course: %v", err)
	}
	if _, err := f.pool.Exec(ctx,
		`INSERT INTO content_assignments (content_type, content_id, assignee_type, assignee_id, assigned_by)
		 VALUES ('course', $1, $2, $3, $4)`, course, AssigneeGroup, f.root, f.manager); err != nil {
		t.Fatalf("seed course assignment: %v", err)
	}
	if err := f.svc.SetRole(ctx, f.org, f.root, f.rootMentor, f.manager, RoleStudent, false); err != nil {
		t.Fatalf("demote: %v", err)
	}
	var role string
	var lead, enrolled bool
	if err := f.pool.QueryRow(ctx, `SELECT role, is_lead FROM group_members WHERE group_id = $1 AND user_id = $2`, f.root, f.rootMentor).Scan(&role, &lead); err != nil {
		t.Fatalf("read row: %v", err)
	}
	if role != RoleStudent || lead {
		t.Fatalf("want non-lead student, got role=%s lead=%v", role, lead)
	}
	if err := f.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM enrollments WHERE user_id = $1 AND course_id = $2)`, f.rootMentor, course).Scan(&enrolled); err != nil || !enrolled {
		t.Fatalf("demoted mentor must be enrolled: %v %v", enrolled, err)
	}
	if err := f.svc.SetRole(ctx, f.org, f.root, f.outsider, f.manager, RoleStudent, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("non-participant: want ErrNotFound, got %v", err)
	}
}

func TestEnrollSubtreeInCoursePinsActiveRelease(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	mk := func(slug string) string {
		var id string
		if err := f.pool.QueryRow(ctx,
			`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, $3, $3) RETURNING id`,
			f.org, f.manager, slug).Scan(&id); err != nil {
			t.Fatalf("seed course %s: %v", slug, err)
		}
		return id
	}
	legacy, bundleOK, bundleNone := mk("legacy-c"), mk("bundle-ok"), mk("bundle-none")
	var rel string
	if err := f.pool.QueryRow(ctx,
		`INSERT INTO content_releases (course_id, digest, manifest) VALUES ($1, 'sha256:'||repeat('a',64), '{}') RETURNING id`, bundleOK).Scan(&rel); err != nil {
		t.Fatalf("seed release: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE content_releases SET status = 'verified' WHERE id = $1`, rel); err != nil {
		t.Fatalf("verify release: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE courses SET source = 'bundle', active_release_id = $2 WHERE id = $1`, bundleOK, rel); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE courses SET source = 'bundle' WHERE id = $1`, bundleNone); err != nil {
		t.Fatalf("mark bundle: %v", err)
	}
	for _, c := range []string{legacy, bundleOK, bundleNone} {
		if err := EnrollSubtreeInCourse(ctx, f.pool, f.leaf, c, f.manager); err != nil {
			t.Fatalf("enroll %s: %v", c, err)
		}
	}
	got := map[string]*string{}
	rows, err := f.pool.Query(ctx, `SELECT course_id::text, release_id::text FROM enrollments WHERE user_id = $1`, f.leafMember)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var c string
		var r *string
		if err := rows.Scan(&c, &r); err != nil {
			t.Fatal(err)
		}
		got[c] = r
	}
	if r, ok := got[legacy]; !ok || r != nil {
		t.Errorf("legacy course: want enrolled with NULL release, got %v (present %t)", r, ok)
	}
	if r := got[bundleOK]; r == nil || *r != rel {
		t.Errorf("bundle course: want release %s, got %v", rel, r)
	}
	if _, ok := got[bundleNone]; ok {
		t.Error("bundle course without a verified release must not be enrolled")
	}
}

func TestRestoreNeedsAnActiveParent(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.svc.Archive(ctx, f.org, f.root); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Restore(ctx, f.org, f.child); !errors.Is(err, ErrParentArchived) {
		t.Fatalf("restore under an archived parent: %v", err)
	}
	for _, id := range []string{f.root, f.child} {
		if err := f.svc.Restore(ctx, f.org, id); err != nil {
			t.Fatalf("restore: %v", err)
		}
	}
	archived, err := f.svc.List(ctx, f.org, f.manager, true, StatusArchived)
	if err != nil || len(archived) != 1 || archived[0].ID != f.leaf {
		t.Fatalf("archived = %+v, %v; want only the leaf", archived, err)
	}
}
