package contentrelease_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/contentrelease/servable"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/storage"
	"github.com/mindforge/backend/internal/testdb"
)

type memStore struct {
	mu   sync.Mutex
	objs map[string][]byte
}

func (m *memStore) Upload(_ context.Context, key, _ string, r io.Reader, _ int64) error {
	b, err := io.ReadAll(r)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objs[key] = b
	return err
}
func (m *memStore) Download(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objs[key]
	if !ok {
		return nil, errors.New("no such blob")
	}
	return b, nil
}
func (m *memStore) Delete(context.Context, string) error                          { return nil }
func (m *memStore) List(context.Context, string) ([]storage.PrivateObject, error) { return nil, nil }

// archive builds a bundle of lessons (stable key -> body) with optional aliases.
func archive(t *testing.T, lessons map[string]string, aliases ...canonical.Alias) release.Bundle {
	t.Helper()
	c := bundle.Course{Meta: canonical.CourseMeta{SchemaVersion: 1, Slug: "demo", Title: "Demo", Aliases: aliases}}
	pos := 0
	for _, k := range []string{"a", "a2", "b", "c"} {
		body, ok := lessons[k]
		if !ok {
			continue
		}
		c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindLesson, Lesson: &canonical.Lesson{
			Common: canonical.Common{Kind: canonical.KindLesson, IDKey: "demo/" + k, Course: "demo", Section: "s", SectionTitle: "S",
				SectionPosition: 1, Title: "T " + k, Position: pos, EstimatedMinutes: 5, Source: []string{"x"}},
			Body: body,
		}})
		pos++
	}
	tr, err := bundle.FromCanonical(c)
	require.NoError(t, err)
	b, err := release.Build(tr)
	require.NoError(t, err)
	return b
}

type env struct {
	pool       *pgxpool.Pool
	svc        *contentrelease.Service
	orgA, orgB string
	user       string
}

func setup(t *testing.T) env {
	pool := testdb.New(t)
	e := env{pool: pool, svc: contentrelease.New(pool, &memStore{objs: map[string][]byte{}})}
	ctx := context.Background()
	for _, p := range []struct {
		dst  *string
		slug string
	}{{&e.orgA, "org-a"}, {&e.orgB, "org-b"}} {
		require.NoError(t, pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ($1, $1) RETURNING id`, p.slug).Scan(p.dst))
	}
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('cr@mindforge.test', 'u') RETURNING id`).Scan(&e.user))
	// The approval gate has its own tests (approval_db_test.go); every other test runs with it off.
	e.setApproval(t, e.orgA, contentrelease.ApprovalOff)
	e.setApproval(t, e.orgB, contentrelease.ApprovalOff)
	return e
}

func (e env) ingest(t *testing.T, org string, b release.Bundle) contentrelease.IngestResult {
	t.Helper()
	r, err := e.svc.Ingest(context.Background(), org, e.user, b.Archive)
	require.NoError(t, err)
	return r
}

func (e env) verifyRel(t *testing.T, org string, r contentrelease.Release) {
	t.Helper()
	require.NoError(t, e.svc.MarkVerified(context.Background(), org, r.ID, &verify.Result{Digest: r.Digest, Tenant: true}))
}

// ingestLive ingests, verifies (track-latest activates) and returns the release.
func (e env) ingestLive(t *testing.T, org string, b release.Bundle) contentrelease.Release {
	t.Helper()
	r := e.ingest(t, org, b).Release
	e.verifyRel(t, org, r)
	return r
}

func (e env) activeRelease(t *testing.T, courseID string) string {
	t.Helper()
	var id *string
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT active_release_id::text FROM courses WHERE id=$1`, courseID).Scan(&id))
	if id == nil {
		return ""
	}
	return *id
}

func (e env) tableHash(t *testing.T, tables ...string) string {
	t.Helper()
	var all string
	for _, tb := range tables {
		var h string
		require.NoError(t, e.pool.QueryRow(context.Background(),
			fmt.Sprintf(`SELECT coalesce(md5(string_agg(x::text, '|' ORDER BY x::text)), '') FROM %s x`, tb)).Scan(&h))
		all += h
	}
	return all
}

var affected = []string{"courses", "course_sections", "course_modules", "lab_definitions", "content_releases", "content_blobs", "content_blob_refs", "module_progress"}

func TestIngestLeavesLiveRowsAloneAndActivateIsIdempotent(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	b := archive(t, map[string]string{"a": "alpha", "b": "beta"})
	first := e.ingest(t, e.orgA, b)
	require.True(t, first.Created)
	course := first.Release.CourseID

	var status, source string
	var mods int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT status, source, (SELECT count(*) FROM course_modules WHERE course_id=$1) FROM courses WHERE id=$1`, course).Scan(&status, &source, &mods))
	require.Equal(t, []any{"draft", "bundle", 0}, []any{status, source, mods}, "ingest only creates a hidden stub")
	require.Empty(t, e.activeRelease(t, course))

	require.ErrorIs(t, e.svc.Activate(ctx, e.orgA, first.Release.ID), contentrelease.ErrNotVerified, "draft cannot be activated")
	e.verifyRel(t, e.orgA, first.Release) // track latest -> activates
	require.Equal(t, first.Release.ID, e.activeRelease(t, course))
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT status FROM courses WHERE id=$1`, course).Scan(&status))
	require.Equal(t, "published", status)

	before := e.tableHash(t, affected...)
	require.NoError(t, e.svc.Activate(ctx, e.orgA, first.Release.ID))
	again := e.ingest(t, e.orgA, b)
	require.False(t, again.Created)
	require.Equal(t, first.Release.ID, again.Release.ID)
	require.Equal(t, before, e.tableHash(t, affected...), "re-import + second Activate change no rows")

	// Ingesting a new release does not touch live rows until it is activated.
	live := e.tableHash(t, "courses", "course_sections", "course_modules", "lab_definitions")
	r2 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "alpha2"})).Release
	require.Equal(t, live, e.tableHash(t, "courses", "course_sections", "course_modules", "lab_definitions"))
	require.Equal(t, first.Release.ID, e.activeRelease(t, course))
	e.verifyRel(t, e.orgA, r2)
	require.Equal(t, r2.ID, e.activeRelease(t, course))
}

func TestIngestSlugTaken(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	b := archive(t, map[string]string{"a": "alpha"})
	_, err := e.pool.Exec(ctx, `INSERT INTO courses (org_id, creator_id, title, slug, description, status) VALUES ($1, $2, 'Legacy', 'demo', 'd', 'published')`, e.orgA, e.user)
	require.NoError(t, err)
	_, err = e.svc.Ingest(ctx, e.orgA, e.user, b.Archive)
	require.ErrorIs(t, err, contentrelease.ErrSlugTaken, "own legacy course")

	_, err = e.pool.Exec(ctx, `INSERT INTO courses (org_id, creator_id, title, slug, description, status, is_public) VALUES ($1, $2, 'Pub', 'demo', 'd', 'published', true)`, e.orgB, e.user)
	require.NoError(t, err)
	var orgC string
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('c','org-c') RETURNING id`).Scan(&orgC))
	_, err = e.svc.Ingest(ctx, orgC, e.user, b.Archive)
	require.ErrorIs(t, err, contentrelease.ErrSlugTaken, "another org's public course")

	e2 := setup(t) // org-b's private course never blocks or leaks
	_, err = e2.pool.Exec(ctx, `INSERT INTO courses (org_id, creator_id, title, slug, description, status) VALUES ($1, $2, 'Priv', 'demo', 'd', 'draft')`, e2.orgB, e2.user)
	require.NoError(t, err)
	_, err = e2.svc.Ingest(ctx, e2.orgA, e2.user, b.Archive)
	require.NoError(t, err)
}

func TestTenantsDoNotSeeOrDedupeEachOther(t *testing.T) {
	e := setup(t)
	b := archive(t, map[string]string{"a": "alpha"})
	inB := e.ingest(t, e.orgB, b)
	_, err := e.svc.FindByDigest(context.Background(), e.orgA, b.Digest)
	require.ErrorIs(t, err, contentrelease.ErrNotFound)

	inA := e.ingest(t, e.orgA, b) // same bytes: own course + release, not B's
	require.True(t, inA.Created)
	require.NotEqual(t, inB.Release.CourseID, inA.Release.CourseID)
	require.NotEqual(t, inB.Release.ID, inA.Release.ID)
	var n int
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT count(*) FROM courses WHERE org_id=$1`, e.orgA).Scan(&n))
	require.Equal(t, 1, n)
}

func TestRenameFollowsAliasAndRemovalSoftDeletes(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	v1 := e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha", "b": "beta"}))
	course := v1.CourseID
	modID := func(key string) string { return canonical.ID(contentrelease.Namespace(e.orgA)+"demo/"+key, "module") }
	for _, k := range []string{"a", "b"} {
		_, err := e.pool.Exec(ctx, `INSERT INTO module_progress (user_id, module_id, course_id, status) VALUES ($1,$2,$3,'completed')`, e.user, modID(k), course)
		require.NoError(t, err)
	}
	// a -> a2 (alias), b removed.
	v2 := e.ingestLive(t, e.orgA, archive(t, map[string]string{"a2": "alpha"}, canonical.Alias{FromKey: "demo/a", ToKey: "demo/a2"}))
	require.Equal(t, 2, v2.Seq)

	var onNew, onOldA, onB int
	count := func(dst *int, mod string) {
		require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM module_progress WHERE module_id=$1 AND user_id=$2`, mod, e.user).Scan(dst))
	}
	count(&onNew, modID("a2"))
	count(&onOldA, modID("a"))
	count(&onB, modID("b"))
	require.Equal(t, []int{1, 0, 1}, []int{onNew, onOldA, onB}, "progress follows the alias; removed module keeps its progress")

	deleted := func(key string) bool {
		var d bool
		require.NoError(t, e.pool.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM course_modules WHERE id=$1`, modID(key)).Scan(&d))
		return d
	}
	require.True(t, deleted("b"))
	require.True(t, deleted("a"))
	require.False(t, deleted("a2"))

	// A removed module that returns is restored, not duplicated.
	e.ingestLive(t, e.orgA, archive(t, map[string]string{"a2": "alpha", "b": "beta"}))
	require.False(t, deleted("b"))
}

func TestPinTrackYankLifecycle(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	r1 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "one"})).Release
	r2 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "two"})).Release
	r3 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "three"})).Release // stays draft
	course := r1.CourseID

	require.Empty(t, e.activeRelease(t, course), "drafts are never served")
	require.ErrorIs(t, e.svc.MarkVerified(ctx, e.orgA, r1.ID, &verify.Result{Digest: r2.Digest, Tenant: true}), contentrelease.ErrNotVerified)
	require.ErrorIs(t, e.svc.MarkVerified(ctx, e.orgB, r1.ID, &verify.Result{Digest: r1.Digest, Tenant: true}), contentrelease.ErrNotFound)
	e.verifyRel(t, e.orgA, r1)
	e.verifyRel(t, e.orgA, r2)
	require.Equal(t, r2.ID, e.activeRelease(t, course), "track-latest picks highest verified seq, not the newer draft")

	require.NoError(t, e.svc.Pin(ctx, e.orgA, course, &r1.ID))
	require.Equal(t, r1.ID, e.activeRelease(t, course), "pinning an older release re-materialises it")
	require.Error(t, e.svc.Pin(ctx, e.orgA, course, &r3.ID), "draft cannot be pinned")

	require.NoError(t, e.svc.Yank(ctx, e.orgA, r1.ID, "bad lab"))
	require.Equal(t, r2.ID, e.activeRelease(t, course), "yanked pin falls back to latest verified")
	require.ErrorIs(t, e.svc.MarkVerified(ctx, e.orgA, r1.ID, &verify.Result{Digest: r1.Digest, Tenant: true}), contentrelease.ErrInvalidTransition)
	require.ErrorIs(t, e.svc.Activate(ctx, e.orgA, r1.ID), contentrelease.ErrNotVerified, "yanked cannot be activated")

	require.NoError(t, e.svc.Pin(ctx, e.orgA, course, nil))
	require.Equal(t, r2.ID, e.activeRelease(t, course), "pin NULL = back to latest verified")

	// Pins apply to the owning org only; a foreign or unknown course is a plain 404.
	require.ErrorIs(t, e.svc.Pin(ctx, e.orgB, course, &r2.ID), contentrelease.ErrNotFound)
	require.ErrorIs(t, e.svc.Pin(ctx, e.orgB, course, nil), contentrelease.ErrNotFound)
	var pins int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM org_course_pins WHERE org_id=$1`, e.orgB).Scan(&pins))
	require.Zero(t, pins)
}

// A pin and a verify finishing at the same time, and two verifies finishing at
// the same time, must end in the state a serial order would give: the explicit
// pin wins over a later verify; otherwise the highest verified seq is active.
func TestConcurrentVerifyAndPinRespectPinAndLatest(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	r1 := e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "one"}))
	r2 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "two"})).Release
	var wg sync.WaitGroup
	var pinErr, verErr error
	wg.Add(2)
	go func() { defer wg.Done(); pinErr = e.svc.Pin(ctx, e.orgA, r1.CourseID, &r1.ID) }()
	go func() {
		defer wg.Done()
		verErr = e.svc.MarkVerified(ctx, e.orgA, r2.ID, &verify.Result{Digest: r2.Digest, Tenant: true})
	}()
	wg.Wait()
	require.NoError(t, pinErr)
	require.NoError(t, verErr)
	require.Equal(t, r1.ID, e.activeRelease(t, r1.CourseID), "the pin wins whichever finished last")

	// Two drafts verified concurrently on a fresh course (org B).
	b2 := e.ingest(t, e.orgB, archive(t, map[string]string{"a": "two"})).Release
	b3 := e.ingest(t, e.orgB, archive(t, map[string]string{"a": "three"})).Release
	for _, r := range []contentrelease.Release{b3, b2} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			require.NoError(t, e.svc.MarkVerified(ctx, e.orgB, r.ID, &verify.Result{Digest: r.Digest, Tenant: true}))
		}()
	}
	wg.Wait()
	require.Equal(t, b3.ID, e.activeRelease(t, b3.CourseID), "highest seq is active regardless of finish order")
}

type flakyStore struct {
	*memStore
	failDownload atomic.Bool
}

func (f *flakyStore) Download(ctx context.Context, key string) ([]byte, error) {
	if f.failDownload.Load() {
		return nil, errors.New("storage down")
	}
	return f.memStore.Download(ctx, key)
}

// A verify whose activation failed leaves the release verified but inactive;
// verifying again (the retry the API offers) activates it.
func TestVerifiedButNotActivatedHealsOnRetry(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	store := &flakyStore{memStore: &memStore{objs: map[string][]byte{}}}
	svc := contentrelease.New(e.pool, store)
	b := archive(t, map[string]string{"a": "one"})
	r, err := svc.Ingest(ctx, e.orgA, e.user, b.Archive)
	require.NoError(t, err)

	store.failDownload.Store(true)
	res := &verify.Result{Digest: r.Release.Digest, Tenant: true}
	require.Error(t, svc.MarkVerified(ctx, e.orgA, r.Release.ID, res))
	var status string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT status FROM content_releases WHERE id=$1`, r.Release.ID).Scan(&status))
	require.Equal(t, "verified", status)
	require.Empty(t, e.activeRelease(t, r.Release.CourseID))

	store.failDownload.Store(false)
	v := contentrelease.NewVerifier(svc, fakeIsolatedRuntime{}, verify.QueueOptions{})
	st, err := v.Start(ctx, e.orgA, r.Release.ID)
	require.NoError(t, err)
	require.Equal(t, "done", st.State)
	require.Equal(t, r.Release.ID, e.activeRelease(t, r.Release.CourseID))
}

func TestConcurrentIngestOfSameBundle(t *testing.T) {
	e := setup(t)
	b := archive(t, map[string]string{"a": "alpha", "b": "beta"})
	const n = 6
	res := make([]contentrelease.IngestResult, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res[i], errs[i] = e.svc.Ingest(context.Background(), e.orgA, e.user, b.Archive)
		}()
	}
	wg.Wait()
	created := 0
	for i := range n {
		require.NoError(t, errs[i])
		require.Equal(t, res[0].Release.ID, res[i].Release.ID)
		if res[i].Created {
			created++
		}
	}
	require.Equal(t, 1, created)
	var rows int
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT count(*) FROM content_releases`).Scan(&rows))
	require.Equal(t, 1, rows)
}

// labArchive is a one-lab bundle whose task description is desc.
func labArchive(t *testing.T, desc string) release.Bundle {
	t.Helper()
	return labArchiveWith(t, canonical.Task{IDKey: "t1", Title: "T", Points: 10, Description: desc, VerificationScript: "true"}, "echo hi", "")
}

// labArchiveWith is a one-lab bundle with the given task, setup and run script.
func labArchiveWith(t *testing.T, task canonical.Task, setup, run string) release.Bundle {
	t.Helper()
	c := bundle.Course{Meta: canonical.CourseMeta{SchemaVersion: 1, Slug: "demo", Title: "Demo"}}
	c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindLab, Lab: &canonical.Lab{
		Common: canonical.Common{Kind: canonical.KindLab, IDKey: "demo/l1", Course: "demo", Section: "s", SectionTitle: "S",
			SectionPosition: 1, Title: "Lab", Position: 0, EstimatedMinutes: 10, Source: []string{"x"}},
		LabSpec: canonical.LabSpec{LabType: "terminal", Environment: "mindforge/lab-k8s:1.31", MaxDuration: 60, MaxResets: 3,
			SetupScript: setup, RunScript: run, Tasks: []canonical.Task{task}},
	}})
	tr, err := bundle.FromCanonical(c)
	require.NoError(t, err)
	b, err := release.Build(tr)
	require.NoError(t, err)
	return b
}

func TestLabVersionsAreImmutablePerRelease(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	r1 := e.ingestLive(t, e.orgA, labArchive(t, "first"))
	labID := canonical.ID(contentrelease.Namespace(e.orgA)+"demo/l1", "lab")

	var v1ID string
	var v1Ver int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT published_version_id, (SELECT version FROM lab_task_versions WHERE id=published_version_id) FROM lab_definitions WHERE id=$1`, labID).Scan(&v1ID, &v1Ver))
	require.Equal(t, r1.Seq, v1Ver, "version = release seq")

	var session string
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, expires_at, release_id)
		VALUES ($1, $2, $3, $4, now() + interval '1 hour', $5) RETURNING id`, labID, v1ID, e.user, e.orgA, r1.ID).Scan(&session))
	var itemsV1 string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT coalesce(md5(string_agg(x::text,'|' ORDER BY x::text)),'') FROM lab_task_version_items x WHERE task_version_id=$1`, v1ID).Scan(&itemsV1))
	var verRow1 string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT x::text FROM lab_task_versions x WHERE id=$1`, v1ID).Scan(&verRow1))

	r2 := e.ingestLive(t, e.orgA, labArchive(t, "second, changed"))
	require.Equal(t, 2, r2.Seq)

	var itemsV1After, verRow1After string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT coalesce(md5(string_agg(x::text,'|' ORDER BY x::text)),'') FROM lab_task_version_items x WHERE task_version_id=$1`, v1ID).Scan(&itemsV1After))
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT x::text FROM lab_task_versions x WHERE id=$1`, v1ID).Scan(&verRow1After))
	require.Equal(t, itemsV1, itemsV1After, "pinned version's items are untouched")
	require.Equal(t, verRow1, verRow1After, "pinned version row is untouched")

	var pinnedTV, newest string
	var v2Ver int
	var desc string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT task_version_id FROM lab_sessions WHERE id=$1`, session).Scan(&pinnedTV))
	require.Equal(t, v1ID, pinnedTV)
	var pinnedRel string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT release_id::text FROM lab_sessions WHERE id=$1`, session).Scan(&pinnedRel))
	require.Equal(t, r1.ID, pinnedRel, "running session keeps its release after a new Activate")
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT d.published_version_id, v.version, i.description FROM lab_definitions d
		JOIN lab_task_versions v ON v.id = d.published_version_id JOIN lab_task_version_items i ON i.task_version_id = v.id WHERE d.id=$1`, labID).Scan(&newest, &v2Ver, &desc))
	require.NotEqual(t, v1ID, newest, "new sessions use a new version row")
	require.Equal(t, 2, v2Ver)
	require.Equal(t, "second, changed", desc)

	// Re-activating release 1 points new sessions back at its (unchanged) version.
	require.NoError(t, e.svc.Pin(ctx, e.orgA, r1.CourseID, &r1.ID))
	var back string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&back))
	require.Equal(t, v1ID, back)
}

func TestYankActiveReleaseRematerialisesOrUnpublishes(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	r1 := e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha"}))
	r2 := e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha v2"}))
	course := r1.CourseID
	require.Equal(t, r2.ID, e.activeRelease(t, course))

	// A learner already enrolled keeps their enrollment through every yank.
	var learner string
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('learner@mindforge.test', 'l') RETURNING id`).Scan(&learner))
	crepo := courses.NewRepo(e.pool)
	_, err := crepo.CreateEnrollment(ctx, courses.Enrollment{UserID: learner, CourseID: course})
	require.NoError(t, err)

	require.NoError(t, e.svc.Yank(ctx, e.orgA, r2.ID, "regression"))
	require.Equal(t, r1.ID, e.activeRelease(t, course), "the latest other verified release takes over")
	var status string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT status FROM courses WHERE id=$1`, course).Scan(&status))
	require.Equal(t, "published", status)

	require.NoError(t, e.svc.Yank(ctx, e.orgA, r1.ID, "also bad"))
	require.Empty(t, e.activeRelease(t, course), "no verified release left")
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT status FROM courses WHERE id=$1`, course).Scan(&status))
	require.Equal(t, "draft", status, "the course is unpublished")
	require.NoError(t, e.svc.Yank(ctx, e.orgA, r1.ID, "again"), "yanking twice is a no-op")

	// New entry points are closed, existing enrollments are not touched.
	other := ""
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('late@mindforge.test', 'l') RETURNING id`).Scan(&other))
	_, err = crepo.CreateEnrollment(ctx, courses.Enrollment{UserID: other, CourseID: course})
	require.ErrorIs(t, err, servable.ErrNotServable)
	ok, err := crepo.IsEnrolled(ctx, learner, course)
	require.NoError(t, err)
	require.True(t, ok)

	// A new verified release brings the course back.
	r3 := e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha v3"}))
	require.Equal(t, r3.ID, e.activeRelease(t, course))
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT status FROM courses WHERE id=$1`, course).Scan(&status))
	require.Equal(t, "published", status)
	_, err = crepo.CreateEnrollment(ctx, courses.Enrollment{UserID: other, CourseID: course})
	require.NoError(t, err)
}

// fakeIsolatedRuntime satisfies the capability checks of Verifier.Available;
// tests using it never run a lab.
type fakeIsolatedRuntime struct{ labs.ContainerRuntime }

func (fakeIsolatedRuntime) StartIsolatedValidation(context.Context, string, string) (string, string, error) {
	return "", "", errors.New("not used")
}
func (fakeIsolatedRuntime) StorageQuotaEnforced() bool { return true }

func TestIngestRejectsBundleFailingSecurityLint(t *testing.T) {
	e := setup(t)
	_, err := e.svc.Ingest(context.Background(), e.orgA, e.user, archive(t, map[string]string{"a": "hi <script>alert(1)</script>"}).Archive)
	require.ErrorIs(t, err, contentrelease.ErrInvalid)
	require.ErrorContains(t, err, "html-tag")

	// The same course without the script, and with it only inside a code fence, ingests.
	e.ingest(t, e.orgA, archive(t, map[string]string{"a": "hi\n```html\n<script>alert(1)</script>\n```"}))
}
