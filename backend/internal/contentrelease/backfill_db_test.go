package contentrelease_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/testdb"
)

const (
	legacyCourses      = "../../../content/courses"
	legacyTranslations = "../../../content/translations"
	fixturesDir        = "../../db/fixtures"
	seededOrg          = "00000000-0000-0000-0000-000000000001"
	seededStudent      = "00000000-0000-0000-0000-000000000014"
)

type legacyEnv struct {
	pool     *pgxpool.Pool
	svc      *contentrelease.Service
	slug     string
	courseID string
	student  string
	other    string
	session  string // running lab session
	taskVer  string // its task_version_id
	cert     string
}

func gitCourse(t *testing.T) bundle.Course {
	t.Helper()
	c, err := bundle.LoadLegacy(legacyCourses, legacyTranslations, "git")
	require.NoError(t, err)
	return c
}

func treeOf(t *testing.T, c bundle.Course) bundle.Tree {
	t.Helper()
	tr, err := bundle.FromCanonical(c)
	require.NoError(t, err)
	return tr
}

// legacyGit loads the legacy state of the git course exactly as `coursegen`
// seeds it (dev_seed.sql then git.generated.sql) into a disposable database and
// adds learner rows: progress, an extra enrollment, a running lab session and a
// certificate.
func legacyGit(t *testing.T) legacyEnv {
	t.Helper()
	ctx := context.Background()
	pool := testdb.New(t)
	for _, f := range []string{"dev_seed.sql", "git.generated.sql"} {
		sql, err := os.ReadFile(filepath.Join(fixturesDir, f))
		require.NoError(t, err)
		_, err = pool.Exec(ctx, string(sql))
		require.NoError(t, err, f)
	}
	e := legacyEnv{pool: pool, svc: contentrelease.New(pool, &memStore{objs: map[string][]byte{}}), slug: "git", student: seededStudent}
	e.courseID = canonical.ID("git", "course")
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('other@mindforge.test', 'o') RETURNING id`).Scan(&e.other))
	for _, u := range []string{e.student, e.other} {
		_, err := pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, u, e.courseID)
		require.NoError(t, err)
	}
	_, err := pool.Exec(ctx, `INSERT INTO module_progress (user_id, module_id, course_id, status)
		SELECT $1, id, course_id, 'completed' FROM course_modules WHERE course_id = $2 AND deleted_at IS NULL`, e.student, e.courseID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO module_progress (user_id, module_id, course_id, status)
		SELECT $1, id, course_id, 'in_progress' FROM course_modules WHERE course_id = $2 AND deleted_at IS NULL ORDER BY position LIMIT 2`, e.other, e.courseID)
	require.NoError(t, err)
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO certificates (user_id, course_id) VALUES ($1, $2) RETURNING id`, e.student, e.courseID).Scan(&e.cert))
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, expires_at)
		SELECT d.id, v.id, $2, $3, 'running', now() + interval '1 hour' FROM lab_definitions d
		JOIN lab_task_versions v ON v.lab_id = d.id WHERE d.course_id = $1 ORDER BY d.id LIMIT 1
		RETURNING id, task_version_id`, e.courseID, e.other, seededOrg).Scan(&e.session, &e.taskVer))
	return e
}

// state is everything Backfill must leave identical.
func (e legacyEnv) state(t *testing.T) map[string]string {
	t.Helper()
	q := map[string]string{
		"modules":  `SELECT count(*)::text || md5(string_agg(x::text, '|' ORDER BY id)) FROM (SELECT id, title, content_body, position, deleted_at FROM course_modules WHERE course_id = '%s') x`,
		"progress": `SELECT count(*)::text || coalesce(md5(string_agg(id::text, ',' ORDER BY id)), '') FROM module_progress WHERE course_id = '%s'`,
		"certs":    `SELECT count(*)::text || coalesce(md5(string_agg(id::text, ',' ORDER BY id)), '') FROM certificates WHERE course_id = '%s'`,
		"labs":     `SELECT count(*)::text || md5(string_agg(x::text, '|' ORDER BY id)) FROM (SELECT id, setup_script, run_script, published_version_id, is_published FROM lab_definitions WHERE course_id = '%s') x`,
		"versions": `SELECT count(*)::text || md5(string_agg(x::text, '|' ORDER BY id)) FROM (SELECT id, version, tasks FROM lab_task_versions WHERE lab_id IN (SELECT id FROM lab_definitions WHERE course_id = '%s')) x`,
	}
	out := map[string]string{}
	for k, sql := range q {
		var v string
		require.NoError(t, e.pool.QueryRow(context.Background(), fmt.Sprintf(sql, e.courseID)).Scan(&v), k)
		out[k] = v
	}
	return out
}

func (e legacyEnv) courseRow(t *testing.T) (source string, active *string) {
	t.Helper()
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT source, active_release_id::text FROM courses WHERE id = $1`, e.courseID).Scan(&source, &active))
	return
}

func (e legacyEnv) pinned(t *testing.T) (enrollments, sessions int) {
	t.Helper()
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM enrollments WHERE course_id = $1 AND release_id IS NOT NULL),
		(SELECT count(*) FROM lab_sessions WHERE release_id IS NOT NULL)`, e.courseID).Scan(&enrollments, &sessions))
	return
}

func (e legacyEnv) backfill(t *testing.T) contentrelease.BackfillResult {
	t.Helper()
	res, err := e.svc.Backfill(context.Background(), e.slug, treeOf(t, gitCourse(t)))
	require.NoError(t, err)
	return res
}

// M6 pilot: moving the legacy git course to release #1 touches no content or
// learner row; it only flips the source, sets the active release and pins
// existing enrollments and sessions. A running session keeps its task version.
func TestBackfillLegacyCourseChangesNoRows(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	before := e.state(t)

	res := e.backfill(t)
	require.True(t, res.Created)
	require.Equal(t, 1, res.Release.Seq)
	require.Equal(t, "verified", res.Release.Status)
	require.EqualValues(t, 2, res.Enrolled)
	require.EqualValues(t, 1, res.Sessions)
	require.Equal(t, before, e.state(t), "module_progress ids, certificates, content rows identical")

	source, active := e.courseRow(t)
	require.Equal(t, "bundle", source)
	require.Equal(t, res.Release.ID, *active)
	var tv string
	var rel *string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT task_version_id::text, release_id::text FROM lab_sessions WHERE id = $1`, e.session).Scan(&tv, &rel))
	require.Equal(t, e.taskVer, tv, "running session keeps its task version")
	require.Equal(t, res.Release.ID, *rel)
	var refs int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM content_blob_refs WHERE release_id = $1`, res.Release.ID).Scan(&refs))
	require.Positive(t, refs)

	// Top-10 #1: running it again changes nothing.
	again := e.backfill(t)
	require.True(t, again.Already)
	require.Equal(t, res.Release.ID, again.Release.ID)
	require.Equal(t, before, e.state(t))
}

// A DB whose rows differ from the bundle (a stale legacy seed) aborts the whole
// backfill: nothing is pinned, no release is recorded.
func TestBackfillAbortsWhenDBDiffersFromBundle(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	_, err := e.pool.Exec(ctx, `UPDATE course_modules SET title = title || ' (edited)' WHERE id = (SELECT id FROM course_modules WHERE course_id = $1 ORDER BY position LIMIT 1)`, e.courseID)
	require.NoError(t, err)

	_, err = e.svc.Backfill(ctx, e.slug, treeOf(t, gitCourse(t)))
	require.ErrorIs(t, err, contentrelease.ErrInvalid)
	source, active := e.courseRow(t)
	require.Equal(t, "legacy", source)
	require.Nil(t, active)
	var releases int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM content_releases WHERE course_id = $1`, e.courseID).Scan(&releases))
	require.Zero(t, releases)
	enr, sess := e.pinned(t)
	require.Zero(t, enr+sess)
}

// Top-10 #3: a later release without a module soft-deletes it; its progress
// rows stay, and an enrollment pinned to release #1 still counts it.
func TestBackfilledCourseRemovedModuleKeepsProgress(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	e.backfill(t)
	progress := e.state(t)["progress"]

	c := gitCourse(t)
	var dropped string
	for i := len(c.Docs) - 1; i >= 0; i-- {
		if d := c.Docs[i]; d.Kind == canonical.KindLesson && d.Lesson.Lab == nil {
			dropped = canonical.ID(d.Lesson.IDKey, "module")
			c.Docs = append(c.Docs[:i], c.Docs[i+1:]...)
			break
		}
	}
	require.NotEmpty(t, dropped)
	r2, err := e.svc.AddFirstPartyRelease(ctx, treeOf(t, c))
	require.NoError(t, err)
	require.Equal(t, 2, r2.Seq)
	require.NoError(t, e.svc.Activate(ctx, seededOrg, r2.ID))

	var deleted bool
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM course_modules WHERE id = $1`, dropped).Scan(&deleted))
	require.True(t, deleted)
	require.Equal(t, progress, e.state(t)["progress"])
	_, active := e.courseRow(t)
	require.Equal(t, r2.ID, *active)

	cp, err := courses.NewRepo(e.pool).GetCourseProgress(ctx, e.student, e.courseID)
	require.NoError(t, err)
	require.Equal(t, 100.0, cp.Pct, "pinned to release #1, whose module set still has it")
}

// Top-10 #6: a module added by a later release leaves the certificate alone and
// a learner pinned to release #1 complete.
func TestBackfilledCourseAddedModuleKeepsCertificate(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	e.backfill(t)
	before := e.state(t)

	c := gitCourse(t)
	for _, d := range c.Docs {
		if d.Kind == canonical.KindLesson && d.Lesson.Lab == nil {
			add := *d.Lesson
			add.IDKey += "-added"
			add.Title += " added"
			add.Position = len(c.Docs)
			c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindLesson, Lesson: &add})
			break
		}
	}
	r2, err := e.svc.AddFirstPartyRelease(ctx, treeOf(t, c))
	require.NoError(t, err)
	require.NoError(t, e.svc.Activate(ctx, seededOrg, r2.ID))

	require.Equal(t, before["certs"], e.state(t)["certs"])
	require.Equal(t, before["progress"], e.state(t)["progress"])
	cp, err := courses.NewRepo(e.pool).GetCourseProgress(ctx, e.student, e.courseID)
	require.NoError(t, err)
	require.Equal(t, 100.0, cp.Pct)
}

// Rollback: Unbackfill serves the legacy tables again, keeps the releases, and
// a later Backfill reuses release #1.
func TestUnbackfillRestoresLegacyBehaviour(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	before := e.state(t)
	first := e.backfill(t)

	enr, sess, err := e.svc.Unbackfill(ctx, e.slug)
	require.NoError(t, err)
	require.EqualValues(t, []int64{2, 1}, []int64{enr, sess})
	source, active := e.courseRow(t)
	require.Equal(t, "legacy", source)
	require.Nil(t, active)
	pe, ps := e.pinned(t)
	require.Zero(t, pe+ps)
	require.Equal(t, before, e.state(t))
	_, _, err = e.svc.Unbackfill(ctx, e.slug)
	require.NoError(t, err, "second rollback is a no-op")

	again := e.backfill(t)
	require.False(t, again.Created)
	require.Equal(t, first.Release.ID, again.Release.ID)
	require.EqualValues(t, 2, again.Enrolled)
}
