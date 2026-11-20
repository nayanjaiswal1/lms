package contentrelease_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/contentrelease"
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
func (m *memStore) Download(context.Context, string) ([]byte, error) {
	return nil, errors.New("unused")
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
			Common: canonical.Common{Kind: canonical.KindLesson, IDKey: k, Course: "demo", Section: "s", SectionTitle: "S",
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
	require.NoError(t, e.svc.MarkVerified(context.Background(), org, r.ID, &verify.Result{Digest: r.Digest}))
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

func TestReimportSameBundleChangesNothing(t *testing.T) {
	e := setup(t)
	b := archive(t, map[string]string{"a": "alpha", "b": "beta"})
	first := e.ingest(t, e.orgA, b)
	require.True(t, first.Created)
	before := e.tableHash(t, affected...)
	again := e.ingest(t, e.orgA, b)
	require.False(t, again.Created)
	require.Equal(t, first.Release.ID, again.Release.ID)
	require.Equal(t, before, e.tableHash(t, affected...))

	var source string
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT source FROM courses WHERE id=$1`, first.Release.CourseID).Scan(&source))
	require.Equal(t, "bundle", source)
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
	v1 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "alpha", "b": "beta"}))
	course := v1.Release.CourseID
	modID := func(key string) string { return canonical.ID(contentrelease.Namespace(e.orgA)+key, "module") }
	for _, k := range []string{"a", "b"} {
		_, err := e.pool.Exec(ctx, `INSERT INTO module_progress (user_id, module_id, course_id, status) VALUES ($1,$2,$3,'completed')`, e.user, modID(k), course)
		require.NoError(t, err)
	}
	// a -> a2 (alias), b removed.
	v2 := e.ingest(t, e.orgA, archive(t, map[string]string{"a2": "alpha"}, canonical.Alias{FromKey: "a", ToKey: "a2"}))
	require.True(t, v2.Created)
	require.Equal(t, 2, v2.Release.Seq)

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
	e.ingest(t, e.orgA, archive(t, map[string]string{"a2": "alpha", "b": "beta"}))
	require.False(t, deleted("b"))
}

func TestResolveReleasePinnedLatestNeverYanked(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	r1 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "one"})).Release
	r2 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "two"})).Release
	r3 := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "three"})).Release // stays draft
	course := r1.CourseID

	_, err := e.svc.ResolveRelease(ctx, e.orgA, course)
	require.ErrorIs(t, err, contentrelease.ErrNoRelease, "drafts are never served")

	require.ErrorIs(t, e.svc.MarkVerified(ctx, e.orgA, r1.ID, &verify.Result{Digest: r2.Digest}), contentrelease.ErrNotVerified)
	require.ErrorIs(t, e.svc.MarkVerified(ctx, e.orgB, r1.ID, &verify.Result{Digest: r1.Digest}), contentrelease.ErrNotFound)
	e.verifyRel(t, e.orgA, r1)
	e.verifyRel(t, e.orgA, r2)
	resolve := func() string {
		r, err := e.svc.ResolveRelease(ctx, e.orgA, course)
		require.NoError(t, err)
		return r.ID
	}
	require.Equal(t, r2.ID, resolve(), "track-latest picks highest verified seq, not the newer draft")

	require.NoError(t, e.svc.Pin(ctx, e.orgA, course, &r1.ID))
	require.Equal(t, r1.ID, resolve())
	require.Error(t, e.svc.Pin(ctx, e.orgA, course, &r3.ID), "draft cannot be pinned")

	require.NoError(t, e.svc.Yank(ctx, e.orgA, r1.ID, "bad lab"))
	require.Equal(t, r2.ID, resolve(), "yanked pin falls back to latest verified")
	require.ErrorIs(t, e.svc.MarkVerified(ctx, e.orgA, r1.ID, &verify.Result{Digest: r1.Digest}), contentrelease.ErrInvalidTransition)

	require.NoError(t, e.svc.Pin(ctx, e.orgA, course, nil))
	require.Equal(t, r2.ID, resolve())
	_, err = e.svc.ResolveRelease(ctx, e.orgB, course)
	require.ErrorIs(t, err, contentrelease.ErrNoRelease, "another org's private course is not resolvable")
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
