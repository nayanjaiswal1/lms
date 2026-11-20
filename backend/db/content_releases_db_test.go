package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// TestContentReleasesMigration proves 037 is additive and reversible: legacy
// course/enrollment/lab_session rows (NULL release_id, source 'legacy') survive
// a down + re-up unchanged, and a release is unique per (course_id, digest).
func TestContentReleasesMigration(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	scan := func(dst *string, q string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, q, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	var org, user, course, lab, version, enrollment, session string
	scan(&org, `INSERT INTO organizations (name, slug) VALUES ('Rel Org', 'rel-org') RETURNING id`)
	scan(&user, `INSERT INTO users (email, name) VALUES ('rel-user@mindforge.test', 'u') RETURNING id`)
	scan(&course, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Legacy course', 'legacy') RETURNING id`, org, user)
	scan(&enrollment, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2) RETURNING id`, user, course)
	scan(&lab, `INSERT INTO lab_definitions (org_id, title, lab_type, environment, is_published, created_by, library_visibility, scope)
		VALUES ($1, 'Lab', 'terminal', 'mindforge/lab-terminal:1', true, $2, 'org', 'standalone') RETURNING id`, org, user)
	scan(&version, `INSERT INTO lab_task_versions (lab_id, version, tasks, published_by) VALUES ($1, 1, '[]'::jsonb, $2) RETURNING id`, lab, user)
	scan(&session, `INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, expires_at)
		VALUES ($1, $2, $3, $4, 'provisioning', now() + interval '1 hour') RETURNING id`, lab, version, user, org)

	if err := runMigrationFile(t, pool, "037_content_releases.down.sql"); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := runMigrationFile(t, pool, "037_content_releases.sql"); err != nil {
		t.Fatalf("re-up: %v", err)
	}

	var source, enrRelease, sessRelease *string
	if err := pool.QueryRow(ctx, `SELECT source FROM courses WHERE id=$1`, course).Scan(&source); err != nil || source == nil || *source != "legacy" {
		t.Fatalf("legacy course source = %v, err %v", source, err)
	}
	if err := pool.QueryRow(ctx, `SELECT release_id::text FROM enrollments WHERE id=$1`, enrollment).Scan(&enrRelease); err != nil || enrRelease != nil {
		t.Fatalf("legacy enrollment release_id = %v, err %v", enrRelease, err)
	}
	if err := pool.QueryRow(ctx, `SELECT release_id::text FROM lab_sessions WHERE id=$1`, session).Scan(&sessRelease); err != nil || sessRelease != nil {
		t.Fatalf("legacy lab_session release_id = %v, err %v", sessRelease, err)
	}

	mustExec(t, pool, `INSERT INTO content_releases (course_id, digest, manifest) VALUES ($1, 'sha256:aa', '{}')`, course)
	_, err := pool.Exec(ctx, `INSERT INTO content_releases (course_id, digest, manifest) VALUES ($1, 'sha256:aa', '{}')`, course)
	if err == nil || !strings.Contains(err.Error(), "content_releases_course_digest_key") {
		t.Fatalf("duplicate (course_id, digest) must violate the unique key, got %v", err)
	}
}
