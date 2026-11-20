package contentrelease_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/testdb"
)

const (
	bundlesDir    = "../../../content/bundles"
	fixturesDir   = "../../db/fixtures"
	seededOrg     = "00000000-0000-0000-0000-000000000001"
	seededStudent = "00000000-0000-0000-0000-000000000014"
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

func courseOf(t *testing.T, slug string) bundle.Course {
	t.Helper()
	tree, err := bundle.ReadDir(filepath.Join(bundlesDir, slug))
	require.NoError(t, err, slug)
	c, err := bundle.ToCanonical(tree)
	require.NoError(t, err, slug)
	return c
}

func gitCourse(t *testing.T) bundle.Course { return courseOf(t, "git") }

// seedLegacy puts a disposable database into the state of a database seeded
// before bundles existed: dev_seed.sql, then each course rendered the way the
// retired *.generated.sql fixtures were (zero Options: seeded org and author,
// dev-student enrollment, pruning, in-place lab version 1, no id namespace,
// not additive). Bundles reproduce the old fixtures' ids and row hashes
// (drift.TestBundlesMatchBaseline), so this is the legacy state.
func seedLegacy(t *testing.T, pool *pgxpool.Pool, slugs ...string) {
	t.Helper()
	ctx := context.Background()
	seed, err := os.ReadFile(filepath.Join(fixturesDir, "dev_seed.sql"))
	require.NoError(t, err)
	_, err = pool.Exec(ctx, string(seed))
	require.NoError(t, err, "dev_seed.sql")
	for _, slug := range slugs {
		c := courseOf(t, slug)
		sql, err := generator.Render(c.Docs, c.Meta, generator.Options{})
		require.NoError(t, err, slug)
		_, err = pool.Exec(ctx, sql)
		require.NoError(t, err, slug)
	}
}

func treeOf(t *testing.T, c bundle.Course) bundle.Tree {
	t.Helper()
	tr, err := bundle.FromCanonical(c)
	require.NoError(t, err)
	return tr
}

// legacyGit loads the legacy state of the git course (seedLegacy) into a
// disposable database and adds learner rows: progress, an extra enrollment, a running lab session and a
// certificate.
func legacyGit(t *testing.T) legacyEnv {
	t.Helper()
	pool := testdb.New(t)
	seedLegacy(t, pool, "git")
	return seedLearners(t, pool, contentrelease.New(pool, &memStore{objs: map[string][]byte{}}), "git")
}

// seedLearners adds learner rows to an already seeded course: progress for two
// users, enrollments, a certificate and (when the course has labs) a running
// lab session.
func seedLearners(t *testing.T, pool *pgxpool.Pool, svc *contentrelease.Service, slug string) legacyEnv {
	t.Helper()
	ctx := context.Background()
	e := legacyEnv{pool: pool, svc: svc, slug: slug, student: seededStudent, courseID: canonical.ID(slug, "course")}
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'o') ON CONFLICT (email) DO UPDATE SET name = 'o' RETURNING id`, "other-"+slug+"@mindforge.test").Scan(&e.other))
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
	err = pool.QueryRow(ctx, `INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, expires_at)
		SELECT d.id, v.id, $2, $3, 'running', now() + interval '1 hour' FROM lab_definitions d
		JOIN lab_task_versions v ON v.lab_id = d.id WHERE d.course_id = $1 ORDER BY d.id LIMIT 1
		RETURNING id, task_version_id`, e.courseID, e.other, seededOrg).Scan(&e.session, &e.taskVer)
	if !errors.Is(err, pgx.ErrNoRows) {
		require.NoError(t, err)
	}
	return e
}

// state is everything Backfill must leave identical.
func (e legacyEnv) state(t *testing.T) map[string]string {
	t.Helper()
	q := map[string]string{
		"modules":  `SELECT count(*)::text || coalesce(md5(string_agg(x::text, '|' ORDER BY id)), '') FROM (SELECT id, title, content_body, position, deleted_at FROM course_modules WHERE course_id = '%s') x`,
		"progress": `SELECT count(*)::text || coalesce(md5(string_agg(id::text, ',' ORDER BY id)), '') FROM module_progress WHERE course_id = '%s'`,
		"certs":    `SELECT count(*)::text || coalesce(md5(string_agg(id::text, ',' ORDER BY id)), '') FROM certificates WHERE course_id = '%s'`,
		"labs":     `SELECT count(*)::text || coalesce(md5(string_agg(x::text, '|' ORDER BY id)), '') FROM (SELECT id, setup_script, run_script, published_version_id, is_published FROM lab_definitions WHERE course_id = '%s') x`,
		"versions": `SELECT count(*)::text || coalesce(md5(string_agg(x::text, '|' ORDER BY id)), '') FROM (SELECT id, version, tasks FROM lab_task_versions WHERE lab_id IN (SELECT id FROM lab_definitions WHERE course_id = '%s')) x`,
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

// publish releases tree as the course's next release with a passing attestation for its digest.
func (e legacyEnv) publish(t *testing.T, tree bundle.Tree) contentrelease.PublishResult {
	t.Helper()
	res, err := e.svc.PublishFirstParty(context.Background(), e.slug, tree, attestFor(t, tree), contentrelease.PublishOptions{})
	require.NoError(t, err)
	return res
}

func attestFor(t *testing.T, tree bundle.Tree) contentrelease.Attestation {
	t.Helper()
	b, err := release.Build(tree)
	require.NoError(t, err)
	return contentrelease.Attestation{Result: &verify.Result{Digest: b.Digest}, BlocksVerified: true}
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
	r2 := e.publish(t, treeOf(t, c)).Release
	require.Equal(t, 2, r2.Seq)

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

// PublishFirstParty: editing a lesson and adding a module of a backfilled course
// makes release #2 active with the new content, while the certificate, progress,
// a learner pinned to release #1 (still 100%) and a running lab session's task
// version are untouched. Republishing the same bundle is a no-op; a missing or
// wrong attestation releases nothing.
func TestPublishFirstPartyEditAndAddModule(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	e.backfill(t)
	before := e.state(t)

	c := gitCourse(t)
	var edited string
	for _, d := range c.Docs {
		if d.Kind == canonical.KindLesson && d.Lesson.Lab == nil {
			edited = canonical.ID(d.Lesson.IDKey, "module")
			d.Lesson.Body += "\n\nPublished edit marker.\n"
			add := *d.Lesson
			add.IDKey += "-added"
			add.Title += " added"
			add.Position = len(c.Docs)
			c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindLesson, Lesson: &add})
			break
		}
	}
	tree := treeOf(t, c)
	var modulesBefore int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM course_modules WHERE course_id = $1 AND deleted_at IS NULL`, e.courseID).Scan(&modulesBefore))

	_, err := e.svc.PublishFirstParty(ctx, e.slug, tree, contentrelease.Attestation{}, contentrelease.PublishOptions{})
	require.ErrorIs(t, err, contentrelease.ErrNotVerified)
	wrong := attestFor(t, treeOf(t, gitCourse(t)))
	_, err = e.svc.PublishFirstParty(ctx, e.slug, tree, wrong, contentrelease.PublishOptions{})
	require.ErrorIs(t, err, contentrelease.ErrNotVerified)
	_, active := e.courseRow(t)
	var seq int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT seq FROM content_releases WHERE id = $1`, *active).Scan(&seq))
	require.Equal(t, 1, seq, "a refused publish releases nothing")

	dry, err := e.svc.PublishFirstParty(ctx, e.slug, tree, attestFor(t, tree), contentrelease.PublishOptions{DryRun: true})
	require.NoError(t, err)
	require.True(t, dry.Changed)
	_, stillActive := e.courseRow(t)
	require.Equal(t, *active, *stillActive, "dry-run persists nothing")

	res := e.publish(t, tree)
	require.True(t, res.Changed)
	require.True(t, res.Created)
	require.Equal(t, 2, res.Release.Seq)
	_, active = e.courseRow(t)
	require.Equal(t, res.Release.ID, *active)

	var body string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT content_body FROM course_modules WHERE id = $1`, edited).Scan(&body))
	require.Contains(t, body, "Published edit marker.")
	var modules int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM course_modules WHERE course_id = $1 AND deleted_at IS NULL`, e.courseID).Scan(&modules))
	require.Equal(t, modulesBefore+1, modules)

	require.Equal(t, before["certs"], e.state(t)["certs"])
	require.Equal(t, before["progress"], e.state(t)["progress"])
	cp, err := courses.NewRepo(e.pool).GetCourseProgress(ctx, e.student, e.courseID)
	require.NoError(t, err)
	require.Equal(t, 100.0, cp.Pct, "pinned to release #1")
	var tv string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT task_version_id::text FROM lab_sessions WHERE id = $1`, e.session).Scan(&tv))
	require.Equal(t, e.taskVer, tv)
	pe, _ := e.pinned(t)
	require.Equal(t, 2, pe)
	var pinnedTo int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM enrollments e JOIN content_releases r ON r.id = e.release_id WHERE e.course_id = $1 AND r.seq = 1`, e.courseID).Scan(&pinnedTo))
	require.Equal(t, 2, pinnedTo)

	again, err := e.svc.PublishFirstParty(ctx, e.slug, tree, contentrelease.Attestation{}, contentrelease.PublishOptions{})
	require.NoError(t, err)
	require.False(t, again.Changed, "the active digest needs no attestation and changes nothing")
	require.Equal(t, 2, again.Release.Seq)
}

// Rollback: Unbackfill serves the legacy tables again, keeps the releases, and
// a later Backfill reuses release #1.
func TestUnbackfillRestoresLegacyBehaviour(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	before := e.state(t)
	first := e.backfill(t)

	enr, sess, err := e.svc.Unbackfill(ctx, e.slug, false)
	require.NoError(t, err)
	require.EqualValues(t, []int64{2, 1}, []int64{enr, sess})
	source, active := e.courseRow(t)
	require.Equal(t, "legacy", source)
	require.Nil(t, active)
	pe, ps := e.pinned(t)
	require.Zero(t, pe+ps)
	require.Equal(t, before, e.state(t))
	_, _, err = e.svc.Unbackfill(ctx, e.slug, false)
	require.NoError(t, err, "second rollback is a no-op")

	again := e.backfill(t)
	require.False(t, again.Created)
	require.Equal(t, first.Release.ID, again.Release.ID)
	require.EqualValues(t, 2, again.Enrolled)
}

// M7 for all 11 courses, seeded in the legacy state (seedLegacy): the backfill of each course in
// plan order changes no content or learner row, every course ends on a bundle,
// a second pass reports Already everywhere and Unbackfill restores legacy.
func TestBackfillAllCoursesInPlanOrder(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	seedLegacy(t, pool, contentrelease.BackfillOrder...)
	svc := contentrelease.New(pool, &memStore{objs: map[string][]byte{}})
	envs := map[string]legacyEnv{}
	before := map[string]map[string]string{}
	trees := map[string]bundle.Tree{}
	for _, slug := range contentrelease.BackfillOrder {
		envs[slug] = seedLearners(t, pool, svc, slug)
		before[slug] = envs[slug].state(t)
		tree, err := bundle.ReadDir(filepath.Join(bundlesDir, slug))
		require.NoError(t, err, slug)
		trees[slug] = tree
	}

	for _, slug := range contentrelease.BackfillOrder {
		res, err := svc.Backfill(ctx, slug, trees[slug])
		require.NoError(t, err, slug)
		require.True(t, res.Created, slug)
		require.Equal(t, before[slug], envs[slug].state(t), "%s: rows identical, same progress ids", slug)
		source, active := envs[slug].courseRow(t)
		require.Equal(t, "bundle", source, slug)
		require.Equal(t, res.Release.ID, *active, slug)
	}
	for _, slug := range contentrelease.BackfillOrder {
		res, err := svc.Backfill(ctx, slug, trees[slug])
		require.NoError(t, err, slug)
		require.True(t, res.Already, slug)
		require.Equal(t, before[slug], envs[slug].state(t), slug)
	}
	for _, slug := range contentrelease.BackfillOrder {
		_, _, err := svc.Unbackfill(ctx, slug, false)
		require.NoError(t, err, slug)
		source, active := envs[slug].courseRow(t)
		require.Equal(t, "legacy", source, slug)
		require.Nil(t, active, slug)
		require.Equal(t, before[slug], envs[slug].state(t), slug)
	}
}

// --dry-run proves the whole backfill and persists nothing.
func TestBackfillDryRunPersistsNothing(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	tree, err := bundle.ReadDir(filepath.Join(bundlesDir, "git"))
	require.NoError(t, err)
	res, err := e.svc.BackfillDryRun(ctx, "git", tree)
	require.NoError(t, err)
	require.True(t, res.Created)
	source, active := e.courseRow(t)
	require.Equal(t, "legacy", source)
	require.Nil(t, active)
	var releases, blobs int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM content_releases), (SELECT count(*) FROM content_blobs)`).Scan(&releases, &blobs))
	require.Zero(t, releases+blobs)
	enr, sess := e.pinned(t)
	require.Zero(t, enr+sess)
}

func (e legacyEnv) backfillErr(t *testing.T) error {
	t.Helper()
	_, err := e.svc.Backfill(context.Background(), e.slug, treeOf(t, gitCourse(t)))
	return err
}

func (e legacyEnv) requireNotBackfilled(t *testing.T) {
	t.Helper()
	source, active := e.courseRow(t)
	require.Equal(t, "legacy", source)
	require.Nil(t, active)
	var releases int
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT count(*) FROM content_releases WHERE course_id = $1`, e.courseID).Scan(&releases))
	require.Zero(t, releases)
}

// The DB must EQUAL the bundle: a module an admin added (not in the bundle), a
// rendered row that is soft-deleted, and a column the upsert would never touch
// (courses.is_free) each abort with nothing recorded.
func TestBackfillProofRequiresDBEqualsBundle(t *testing.T) {
	cases := []struct {
		name, sql, want string
	}{
		{"extra module", `INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, (SELECT id FROM course_sections WHERE course_id = $1 LIMIT 1), 'admin added', 'notes', 999)`, "course_modules has 1 rows the bundle does not"},
		{"extra task on a regular lab", `INSERT INTO lab_tasks (lab_id, position, title, description, verification_script) SELECT id, 99, 't', 'd', 'true' FROM lab_definitions WHERE course_id = $1 AND lab_type <> 'debug' LIMIT 1`, "lab_tasks has 1 rows the bundle does not"},
		{"soft-deleted module", `UPDATE course_modules SET deleted_at = now() WHERE id = (SELECT id FROM course_modules WHERE course_id = $1 ORDER BY position LIMIT 1)`, "soft-deleted"},
		{"column outside the upsert", `UPDATE courses SET is_free = NOT is_free WHERE id = $1`, "courses rows differ from the bundle"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := legacyGit(t)
			_, err := e.pool.Exec(context.Background(), tc.sql, e.courseID)
			require.NoError(t, err)
			err = e.backfillErr(t)
			require.ErrorIs(t, err, contentrelease.ErrInvalid)
			require.ErrorContains(t, err, tc.want)
			e.requireNotBackfilled(t)
		})
	}
}

// Backfill inserts missing translations, never overwrites a different one
// (abort), and Unbackfill leaves the inserted ones (identical to the bundle).
func TestBackfillTranslations(t *testing.T) {
	ctx := context.Background()
	withI18n := func(t *testing.T) (bundle.Tree, string) {
		c := gitCourse(t)
		var key string
		for _, d := range c.Docs {
			if d.Kind == canonical.KindLesson {
				key = d.Lesson.IDKey
				break
			}
		}
		c.I18n = bundle.Tree{"hi/" + key + ".md": []byte("namaste")}
		return treeOf(t, c), canonical.ID(key, "module")
	}

	t.Run("absent is inserted and survives unbackfill", func(t *testing.T) {
		e := legacyGit(t)
		tree, module := withI18n(t)
		_, err := e.svc.Backfill(ctx, e.slug, tree)
		require.NoError(t, err)
		var body string
		require.NoError(t, e.pool.QueryRow(ctx, `SELECT content_body FROM module_translations WHERE module_id = $1 AND locale = 'hi'`, module).Scan(&body))
		require.Equal(t, "namaste", body)
		_, _, err = e.svc.Unbackfill(ctx, e.slug, false)
		require.NoError(t, err)
		require.NoError(t, e.pool.QueryRow(ctx, `SELECT content_body FROM module_translations WHERE module_id = $1 AND locale = 'hi'`, module).Scan(&body))
		require.Equal(t, "namaste", body)
	})
	t.Run("different is never overwritten", func(t *testing.T) {
		e := legacyGit(t)
		tree, module := withI18n(t)
		_, err := e.pool.Exec(ctx, `INSERT INTO module_translations (module_id, locale, content_body) VALUES ($1, 'hi', 'hand edited')`, module)
		require.NoError(t, err)
		_, err = e.svc.Backfill(ctx, e.slug, tree)
		require.ErrorIs(t, err, contentrelease.ErrInvalid)
		require.ErrorContains(t, err, "module_translations differ")
		var body string
		require.NoError(t, e.pool.QueryRow(ctx, `SELECT content_body FROM module_translations WHERE module_id = $1 AND locale = 'hi'`, module).Scan(&body))
		require.Equal(t, "hand edited", body)
		e.requireNotBackfilled(t)
	})
	t.Run("different is replaced when the bundle is authoritative", func(t *testing.T) {
		e := legacyGit(t)
		tree, module := withI18n(t)
		_, err := e.pool.Exec(ctx, `INSERT INTO module_translations (module_id, locale, content_body) VALUES ($1, 'hi', 'stale')`, module)
		require.NoError(t, err)
		res, err := e.svc.AdoptBundle().Backfill(ctx, e.slug, tree)
		require.NoError(t, err)
		require.Equal(t, []string{"hi/" + module}, res.Adopted)
		var body string
		require.NoError(t, e.pool.QueryRow(ctx, `SELECT content_body FROM module_translations WHERE module_id = $1 AND locale = 'hi'`, module).Scan(&body))
		require.Equal(t, "namaste", body)
	})
}

// A stale legacy title is rewritten from the bundle only when the bundle is
// authoritative; otherwise the backfill aborts.
func TestBackfillAdoptBundleRewritesDifferingColumns(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	_, err := e.pool.Exec(ctx, `UPDATE courses SET title = 'stale title' WHERE id = $1`, e.courseID)
	require.NoError(t, err)
	require.ErrorContains(t, e.backfillErr(t), "courses rows differ from the bundle")
	e.requireNotBackfilled(t)

	res, err := e.svc.AdoptBundle().Backfill(ctx, e.slug, treeOf(t, gitCourse(t)))
	require.NoError(t, err)
	require.Contains(t, res.Rewrote, "differs in title")
	var title string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT title FROM courses WHERE id = $1`, e.courseID).Scan(&title))
	require.NotEqual(t, "stale title", title)
}

// A debug lab's tasks come from the platform lab import, so tasks the bundle
// does not render for them do not block Backfill.
func TestBackfillIgnoresPlatformImportedDebugLabTasks(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	seedLegacy(t, pool, "production-debugging")
	svc := contentrelease.New(pool, &memStore{objs: map[string][]byte{}})
	_, err := pool.Exec(ctx, `INSERT INTO lab_tasks (lab_id, position, title, description, verification_script)
		SELECT id, 99, 't', 'd', 'true' FROM lab_definitions WHERE course_id = $1 AND lab_type = 'debug' LIMIT 1`, canonical.ID("production-debugging", "course"))
	require.NoError(t, err)
	_, err = svc.Backfill(ctx, "production-debugging", treeOf(t, courseOf(t, "production-debugging")))
	require.NoError(t, err)
}

// A course not owned by the platform org is never backfilled.
func TestBackfillRefusesTenantOwnedCourse(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	var other string
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('t', 'tenant-x') RETURNING id`).Scan(&other))
	_, err := e.pool.Exec(ctx, `UPDATE courses SET org_id = $2 WHERE id = $1`, e.courseID, other)
	require.NoError(t, err)
	err = e.backfillErr(t)
	require.ErrorIs(t, err, contentrelease.ErrInvalid)
	require.ErrorContains(t, err, "not the platform org")
	e.requireNotBackfilled(t)
}

// Unbackfill is exact only before release #2, and --dry-run changes nothing.
func TestUnbackfillRefusesAfterLaterReleaseAndDryRun(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	e.backfill(t)

	enr, sess, err := e.svc.Unbackfill(ctx, e.slug, true)
	require.NoError(t, err)
	require.EqualValues(t, []int64{2, 1}, []int64{enr, sess})
	source, active := e.courseRow(t)
	require.Equal(t, "bundle", source)
	require.NotNil(t, active)
	pe, ps := e.pinned(t)
	require.EqualValues(t, []int{2, 1}, []int{pe, ps})

	c := gitCourse(t)
	c.Docs = c.Docs[:len(c.Docs)-1]
	e.publish(t, treeOf(t, c))
	_, _, err = e.svc.Unbackfill(ctx, e.slug, false)
	require.ErrorIs(t, err, contentrelease.ErrInvalid)
	source, _ = e.courseRow(t)
	require.Equal(t, "bundle", source)
}

// CheckDrift reads only bundle courses: a legacy course is not checked, a
// backfilled or published one is clean, and a hand edit of a live row (or a
// legacy re-seed overwriting it) is reported.
func TestCheckDriftReportsLiveRowsThatDifferFromActiveRelease(t *testing.T) {
	e := legacyGit(t)
	ctx := context.Background()
	rep, err := e.svc.CheckDrift(ctx)
	require.NoError(t, err)
	require.Zero(t, rep.Checked)

	e.backfill(t)
	rep, err = e.svc.CheckDrift(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, rep.Checked)
	require.Empty(t, rep.Mismatch)

	c := gitCourse(t)
	for _, d := range c.Docs {
		if d.Kind == canonical.KindLesson && d.Lesson.Lab == nil {
			d.Lesson.Body += "\n\nnext release\n"
			break
		}
	}
	e.publish(t, treeOf(t, c))
	rep, err = e.svc.CheckDrift(ctx)
	require.NoError(t, err)
	require.Empty(t, rep.Mismatch, "a published release matches its own rows")

	_, err = e.pool.Exec(ctx, `UPDATE course_modules SET content_body = content_body || ' hand edit' WHERE id = (SELECT id FROM course_modules WHERE course_id = $1 AND deleted_at IS NULL ORDER BY id LIMIT 1)`, e.courseID)
	require.NoError(t, err)
	rep, err = e.svc.CheckDrift(ctx)
	require.NoError(t, err)
	require.Len(t, rep.Mismatch, 1)
	require.Contains(t, rep.Mismatch[0], "git (release #2)")
	require.Contains(t, rep.Mismatch[0], "content_body")
}

// Replaces the old blank-database fixture test. A fresh database has no legacy seed: bootstrap creates every first-party
// course as release #1 through the normal activation. The result must equal what
// the legacy fixtures plus Backfill produce (same content and version rows, drift
// check clean), carry the platform lab recipes, and a second run is a no-op.
func TestPublishBootstrapEmptyDatabaseEqualsLegacyBaseline(t *testing.T) {
	ctx := context.Background()
	legacy := testdb.New(t)
	seedLegacy(t, legacy, contentrelease.BackfillOrder...)

	pool := testdb.New(t)
	sql, err := os.ReadFile(filepath.Join(fixturesDir, "platform-author.sql"))
	require.NoError(t, err)
	_, err = pool.Exec(ctx, string(sql))
	require.NoError(t, err)
	svc := contentrelease.New(pool, &memStore{objs: map[string][]byte{}})

	trees := map[string]bundle.Tree{}
	for _, slug := range contentrelease.BackfillOrder {
		trees[slug], err = bundle.ReadDir(filepath.Join(bundlesDir, slug))
		require.NoError(t, err, slug)
	}
	_, err = svc.PublishFirstParty(ctx, "git", trees["git"], attestFor(t, trees["git"]), contentrelease.PublishOptions{})
	require.ErrorIs(t, err, contentrelease.ErrNotFound, "without --bootstrap a missing course is refused")
	_, err = svc.PublishFirstParty(ctx, "git", trees["git"], contentrelease.Attestation{}, contentrelease.PublishOptions{Bootstrap: true})
	require.ErrorIs(t, err, contentrelease.ErrNotVerified, "bootstrap needs the same attestation")

	for _, slug := range contentrelease.BackfillOrder {
		res, err := svc.PublishFirstParty(ctx, slug, trees[slug], attestFor(t, trees[slug]), contentrelease.PublishOptions{Bootstrap: true})
		require.NoError(t, err, slug)
		require.True(t, res.Changed && res.Created, slug)
		require.Equal(t, 1, res.Release.Seq, slug)
		got := legacyEnv{pool: pool, courseID: canonical.ID(slug, "course")}.state(t)
		want := legacyEnv{pool: legacy, courseID: canonical.ID(slug, "course")}.state(t)
		for _, k := range []string{"modules", "versions"} {
			require.Equal(t, want[k], got[k], "%s: %s equals the legacy baseline", slug, k)
		}
		var source string
		var active *string
		require.NoError(t, pool.QueryRow(ctx, `SELECT source, active_release_id::text FROM courses WHERE id = $1`, canonical.ID(slug, "course")).Scan(&source, &active))
		require.Equal(t, "bundle", source, slug)
		require.Equal(t, res.Release.ID, *active, slug)
	}
	rep, err := svc.CheckDrift(ctx)
	require.NoError(t, err)
	require.Equal(t, len(contentrelease.BackfillOrder), rep.Checked)
	require.Empty(t, rep.Mismatch)
	var recipes int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM lab_recipes WHERE is_platform`).Scan(&recipes))
	require.Positive(t, recipes)

	for _, slug := range contentrelease.BackfillOrder {
		res, err := svc.PublishFirstParty(ctx, slug, trees[slug], contentrelease.Attestation{}, contentrelease.PublishOptions{Bootstrap: true})
		require.NoError(t, err, slug)
		require.False(t, res.Changed, slug)
	}
}
