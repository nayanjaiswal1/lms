package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func hexDigest(c string) string { return "sha256:" + strings.Repeat(c, 64) }

// TestContentReleasesMigration proves 037 survives a down + re-up with
// populated rows and enforces release immutability, status transitions,
// verified-only pointers, course ownership and per-course seq.
func TestContentReleasesMigration(t *testing.T) {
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

	// Populated rows must survive down + re-up of the schema (tables themselves are rebuilt).
	pre := newRelease(course, hexDigest("a"))
	mustExec(t, pool, `INSERT INTO content_blobs (digest, size, storage_key) VALUES ($1, 1, 'k')`, hexDigest("b"))
	mustExec(t, pool, `INSERT INTO content_blob_refs (release_id, digest) VALUES ($1, $2)`, pre, hexDigest("b"))
	if err := runMigrationFile(t, pool, "044_content_release_approvals.down.sql"); err != nil {
		t.Fatalf("down 044: %v", err)
	}
	if err := runMigrationFile(t, pool, "043_content_verify_jobs.down.sql"); err != nil {
		t.Fatalf("down 043: %v", err)
	}
	if err := runMigrationFile(t, pool, "038_courses_active_release.down.sql"); err != nil {
		t.Fatalf("down 038: %v", err)
	}
	if err := runMigrationFile(t, pool, "037_content_releases.down.sql"); err != nil {
		t.Fatalf("down: %v", err)
	}
	if n := scalar(t, pool, `SELECT count(*) FROM pg_tables WHERE tablename IN ('content_releases','content_blobs','content_blob_refs','org_course_pins')`); n != 0 {
		t.Fatalf("%d content tables remain after down", n)
	}
	if n := scalar(t, pool, `SELECT count(*) FROM pg_proc WHERE proname IN ('content_releases_guard','content_releases_assign_seq','content_releases_require_verified','content_blobs_guard')`); n != 0 {
		t.Fatalf("%d content functions remain after down", n)
	}
	if err := runMigrationFile(t, pool, "037_content_releases.sql"); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if err := runMigrationFile(t, pool, "038_courses_active_release.sql"); err != nil {
		t.Fatalf("re-up 038: %v", err)
	}
	if err := runMigrationFile(t, pool, "043_content_verify_jobs.sql"); err != nil {
		t.Fatalf("re-up 043: %v", err)
	}
	if err := runMigrationFile(t, pool, "044_content_release_approvals.sql"); err != nil {
		t.Fatalf("re-up 044: %v", err)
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

	// draft release cannot be referenced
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

	// enrollment pointing at another course's release is rejected
	mustFail("enrollment on other course's release", `INSERT INTO enrollments (user_id, course_id, release_id) VALUES ($1, $2, $3)`, user, course, o1)
	mustExec(t, pool, `INSERT INTO enrollments (user_id, course_id, release_id) VALUES ($1, $2, $3)`, user, course, r1)

	// lab_session for a lab of another course's release is rejected; own course's works
	if err := insertSession(o1); err == nil {
		t.Fatal("lab_session on another course's release must fail")
	}
	if err := insertSession(r1); err != nil {
		t.Fatalf("lab_session on verified release: %v", err)
	}
	mustFail("delete release referenced by lab_session", `DELETE FROM content_releases WHERE id=$1`, r1)

	// yank is terminal; yanked releases cannot be newly referenced
	mustExec(t, pool, `UPDATE content_releases SET status='yanked', yank_reason='bad' WHERE id=$1`, r1)
	mustFail("yanked -> verified", `UPDATE content_releases SET status='verified' WHERE id=$1`, r1)
	mustFail("enrollment on yanked", `INSERT INTO enrollments (user_id, course_id, release_id) VALUES ($1, $2, $3)`, user, course, r1)
	if err := insertSession(r1); err == nil {
		t.Fatal("lab_session on yanked release must fail")
	}
}
