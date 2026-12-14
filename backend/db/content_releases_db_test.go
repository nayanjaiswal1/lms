package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/testdb"
)

func hexDigest(c string) string { return "sha256:" + strings.Repeat(c, 64) }

func mustExec(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func TestContentReleaseInvariants(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	scan := func(dst *string, q string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, q, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustFail := func(what, q string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, q, args...); err == nil {
			t.Fatalf("%s: expected error, got none", what)
		}
	}

	var org, user, course, course2, lab, version string
	scan(&org, `INSERT INTO organizations (name, slug) VALUES ('Rel Org', 'rel-org') RETURNING id`)
	scan(&user, `INSERT INTO users (email, name) VALUES ('rel-user@mindforge.test', 'u') RETURNING id`)
	scan(&course, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Course One', 'c1') RETURNING id`, org, user)
	scan(&course2, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Course Two', 'c2') RETURNING id`, org, user)
	scan(&lab, `INSERT INTO lab_definitions (org_id, course_id, title, lab_type, environment, is_published, created_by, library_visibility, scope)
		VALUES ($1, $2, 'Lab', 'terminal', 'mindforge/lab-terminal:1', true, $3, 'org', 'course') RETURNING id`, org, course, user)
	scan(&version, `INSERT INTO lab_task_versions (lab_id, version, tasks, published_by) VALUES ($1, 1, '[]'::jsonb, $2) RETURNING id`, lab, user)

	newRelease := func(courseID, digest string) string {
		var id string
		scan(&id, `INSERT INTO content_releases (course_id, digest, manifest) VALUES ($1, $2, '{}') RETURNING id`, courseID, digest)
		return id
	}
	verify := func(id string) { mustExec(t, pool, `UPDATE content_releases SET status='verified' WHERE id=$1`, id) }
	insertSession := func(rel string) error {
		_, err := pool.Exec(ctx, `INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, expires_at, release_id)
			VALUES ($1, $2, $3, $4, 'provisioning', now() + interval '1 hour', $5)`, lab, version, user, org, rel)
		return err
	}

	r1 := newRelease(course, hexDigest("1"))
	r2 := newRelease(course, hexDigest("2"))
	o1 := newRelease(course2, hexDigest("3"))
	var s1, s2, so int
	for id, dst := range map[string]*int{r1: &s1, r2: &s2, o1: &so} {
		if err := pool.QueryRow(ctx, `SELECT seq FROM content_releases WHERE id=$1`, id).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	if s1 != 1 || s2 != 2 || so != 1 {
		t.Fatalf("seq per course = %d,%d,%d want 1,2,1", s1, s2, so)
	}

	mustFail("duplicate (course_id, digest)", `INSERT INTO content_releases (course_id, digest, manifest) VALUES ($1, $2, '{}')`, course, hexDigest("1"))

	mustFail("enrollment on draft", `INSERT INTO enrollments (user_id, course_id, release_id) VALUES ($1, $2, $3)`, user, course, r1)
	if err := insertSession(r1); err == nil {
		t.Fatal("lab_session on draft release must fail")
	}

	mustFail("active_release on draft", `UPDATE courses SET active_release_id=$2 WHERE id=$1`, course, r1)
	verify(r1)
	verify(o1)
	mustFail("active_release of another course", `UPDATE courses SET active_release_id=$2 WHERE id=$1`, course, o1)
	mustExec(t, pool, `UPDATE courses SET active_release_id=$2 WHERE id=$1`, course, r1)
	mustFail("verified manifest update", `UPDATE content_releases SET manifest='{"x":1}' WHERE id=$1`, r1)

	mustFail("enrollment on other course's release", `INSERT INTO enrollments (user_id, course_id, release_id) VALUES ($1, $2, $3)`, user, course, o1)
	mustExec(t, pool, `INSERT INTO enrollments (user_id, course_id, release_id) VALUES ($1, $2, $3)`, user, course, r1)

	if err := insertSession(o1); err == nil {
		t.Fatal("lab_session on another course's release must fail")
	}
	if err := insertSession(r1); err != nil {
		t.Fatalf("lab_session on verified release: %v", err)
	}
	mustFail("delete release referenced by lab_session", `DELETE FROM content_releases WHERE id=$1`, r1)

	mustExec(t, pool, `UPDATE content_releases SET status='yanked', yank_reason='bad' WHERE id=$1`, r1)
	mustFail("yanked -> verified", `UPDATE content_releases SET status='verified' WHERE id=$1`, r1)
	mustFail("enrollment on yanked", `INSERT INTO enrollments (user_id, course_id, release_id) VALUES ($1, $2, $3)`, user, course, r1)
	if err := insertSession(r1); err == nil {
		t.Fatal("lab_session on yanked release must fail")
	}
}
