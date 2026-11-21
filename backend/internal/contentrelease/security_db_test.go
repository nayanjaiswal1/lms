package contentrelease_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/contentrelease"
)

const evilText = "x\nUPDATE users SET name='pwned'; --"

func lessonDoc(key, course, title string) *canonical.Document {
	return &canonical.Document{Kind: canonical.KindLesson, Lesson: &canonical.Lesson{
		Common: canonical.Common{Kind: canonical.KindLesson, IDKey: key, Course: course, Section: "s", SectionTitle: "S",
			SectionPosition: 1, Title: title, EstimatedMinutes: 5, Source: []string{"x"}},
		Body: "body",
	}}
}

func buildTree(t *testing.T, meta canonical.CourseMeta, docs ...*canonical.Document) (release.Bundle, error) {
	t.Helper()
	tr, err := bundle.FromCanonical(bundle.Course{Meta: meta, Docs: docs})
	require.NoError(t, err)
	return release.Build(tr)
}

// A title with a line break must be rejected at Build; and even rendered
// directly (bypassing Build) and executed, it never touches other tables.
func TestHostileTitlesAreRejectedAndInertInSQL(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	meta := canonical.CourseMeta{SchemaVersion: 1, Slug: "demo", Title: "Demo"}

	for name, c := range map[string]struct {
		meta canonical.CourseMeta
		doc  *canonical.Document
	}{
		"lesson title": {meta, lessonDoc("demo/a", "demo", evilText)},
		"course title": {canonical.CourseMeta{SchemaVersion: 1, Slug: "demo", Title: evilText}, lessonDoc("demo/a", "demo", "T")},
		"section title": {meta, func() *canonical.Document {
			d := lessonDoc("demo/a", "demo", "T")
			d.Lesson.SectionTitle = evilText
			return d
		}()},
	} {
		_, err := buildTree(t, c.meta, c.doc)
		require.Error(t, err, name)
	}

	usersBefore, orgsBefore := e.tableHash(t, "users"), e.tableHash(t, "organizations")
	docs := []*canonical.Document{lessonDoc("demo/a", "demo", evilText)}
	docs[0].Lesson.SectionTitle = evilText
	sql, err := generator.Render(docs, canonical.CourseMeta{Title: evilText}, generator.Options{
		OrgID: e.orgA, CreatorID: e.user, IDNamespace: contentrelease.Namespace(e.orgA), Additive: true})
	require.NoError(t, err)
	tx, err := e.pool.Begin(ctx)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, sql)
	require.NoError(t, err)
	require.NoError(t, tx.Commit(ctx))
	require.Equal(t, usersBefore, e.tableHash(t, "users"))
	require.Equal(t, orgsBefore, e.tableHash(t, "organizations"))
	var n int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE name = 'pwned'`).Scan(&n))
	require.Zero(t, n)
}

// Course B may not reuse course A's stable keys: they would derive A's row ids.
func TestIngestRejectsKeysOutsideCourseSlug(t *testing.T) {
	e := setup(t)
	e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha"}))
	before := e.tableHash(t, "course_modules", "course_sections", "courses")

	b, err := buildTree(t, canonical.CourseMeta{SchemaVersion: 1, Slug: "other", Title: "Other"}, lessonDoc("demo/a", "other", "Hijack"))
	require.NoError(t, err)
	_, err = e.svc.Ingest(context.Background(), e.orgA, e.user, b.Archive)
	require.ErrorIs(t, err, contentrelease.ErrInvalid)

	b, err = buildTree(t, canonical.CourseMeta{SchemaVersion: 1, Slug: "other", Title: "Other",
		Aliases: []canonical.Alias{{FromKey: "demo/a", ToKey: "other/b"}}}, lessonDoc("other/b", "other", "B"))
	require.NoError(t, err)
	_, err = e.svc.Ingest(context.Background(), e.orgA, e.user, b.Archive)
	require.ErrorIs(t, err, contentrelease.ErrInvalid, "alias into another course")

	after := e.tableHash(t, "course_modules", "course_sections", "courses")
	// the rejected ingests must not even add a course stub for "other"
	require.Equal(t, before, after)
}

// Invariant 5: recipe labs are platform content.
func TestIngestRejectsRecipeLabs(t *testing.T) {
	e := setup(t)
	lab := &canonical.Document{Kind: canonical.KindLab, Lab: &canonical.Lab{
		Common: canonical.Common{Kind: canonical.KindLab, IDKey: "demo/l", Course: "demo", Section: "s", SectionTitle: "S",
			SectionPosition: 1, Title: "L", EstimatedMinutes: 5, Source: []string{"x"}},
		LabSpec: canonical.LabSpec{Recipe: bundle.RecipeMarker, RecipeSpec: &canonical.RecipeSpec{
			LabKind: "debug", Blocks: []canonical.RecipeBlock{{Block: "k@1"}}}},
	}}
	b, err := buildTree(t, canonical.CourseMeta{SchemaVersion: 1, Slug: "demo", Title: "Demo"}, lab)
	require.NoError(t, err, "first-party build still accepts recipe labs")
	_, err = e.svc.Ingest(context.Background(), e.orgA, e.user, b.Archive)
	require.ErrorIs(t, err, contentrelease.ErrInvalid)
}

// MarkVerified only accepts a result produced under the tenant rules.
func TestMarkVerifiedRequiresTenantResult(t *testing.T) {
	e := setup(t)
	r := e.ingest(t, e.orgA, archive(t, map[string]string{"a": "alpha"})).Release
	ctx := context.Background()
	require.ErrorIs(t, e.svc.MarkVerified(ctx, e.orgA, r.ID, &verify.Result{Digest: r.Digest}), contentrelease.ErrNotVerified, "first-party-mode result")
	require.ErrorIs(t, e.svc.MarkVerified(ctx, e.orgA, r.ID, &verify.Result{Digest: r.Digest, Tenant: true,
		Labs: []verify.LabResult{{Key: "l", Skipped: "why"}}}), contentrelease.ErrNotVerified, "non-exempt skip")
	require.NoError(t, e.svc.MarkVerified(ctx, e.orgA, r.ID, &verify.Result{Digest: r.Digest, Tenant: true,
		Labs: []verify.LabResult{{Key: "l", Skipped: "code lab", Exempt: true}}}))
}

func demoCourse(t *testing.T, e env, org string) string {
	t.Helper()
	var id string
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT id::text FROM courses WHERE org_id=$1 AND slug='demo'`, org).Scan(&id))
	return id
}

func courseRows(t *testing.T, e env, courseID string) string {
	t.Helper()
	var h string
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT coalesce(md5(string_agg(x::text, '|' ORDER BY x::text)), '') FROM (
		SELECT c::text FROM courses c WHERE id=$1 UNION ALL SELECT m::text FROM course_modules m WHERE course_id=$1
		UNION ALL SELECT s::text FROM course_sections s WHERE course_id=$1) x(x)`, courseID).Scan(&h))
	return h
}

// Two orgs importing the same stable keys get disjoint row ids, and activating
// a new release for one never touches the other's rows.
func TestSameKeysAcrossOrgsAreIsolated(t *testing.T) {
	e := setup(t)
	e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha"}))
	e.ingestLive(t, e.orgB, archive(t, map[string]string{"a": "alpha"}))
	a, b := demoCourse(t, e, e.orgA), demoCourse(t, e, e.orgB)
	require.NotEqual(t, a, b)
	var shared int
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT count(*) FROM course_modules x JOIN course_modules y ON x.id=y.id AND x.course_id=$1 AND y.course_id=$2`, a, b).Scan(&shared))
	require.Zero(t, shared)

	beforeB := courseRows(t, e, b)
	e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha v2", "b": "beta"}))
	require.Equal(t, beforeB, courseRows(t, e, b))
}

// A tenant bundle that reuses first-party stable keys derives other ids, and a
// tenant release whose manifest lost its namespace cannot be activated: it
// would upsert over the first-party rows.
func TestTenantCannotReachFirstPartyRows(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	_, err := e.pool.Exec(ctx, `INSERT INTO organizations (id, name, slug) VALUES ($1, 'platform', 'platform') ON CONFLICT DO NOTHING`, generator.PlatformOrgID)
	require.NoError(t, err)
	fpCourse, fpModule := canonical.ID("demo", "course"), canonical.ID("demo/a", "module")
	_, err = e.pool.Exec(ctx, `INSERT INTO courses (id, org_id, creator_id, title, slug, description, difficulty, tags, status, is_free, is_public, estimated_hours)
		VALUES ($1, $2, $3, 'First party', 'demo', 'd', 'beginner', '{}', 'draft', true, false, 1.0)`, fpCourse, generator.PlatformOrgID, e.user)
	require.NoError(t, err)
	before := courseRows(t, e, fpCourse)

	rel := e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha"}))
	require.NotEqual(t, fpCourse, rel.CourseID)
	var n int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM course_modules WHERE id=$1`, fpModule).Scan(&n))
	require.Zero(t, n)
	require.Equal(t, before, courseRows(t, e, fpCourse))

	// releases are immutable in the DB; bypass that trigger to simulate a corrupted manifest
	tx, err := e.pool.Begin(ctx)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, `SET LOCAL session_replication_role = replica`)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, `UPDATE content_releases SET manifest = manifest - 'id_namespace' WHERE id=$1`, rel.ID)
	require.NoError(t, err)
	require.NoError(t, tx.Commit(ctx))
	require.ErrorIs(t, e.svc.Activate(ctx, e.orgA, rel.ID), contentrelease.ErrInvalid)
	require.Equal(t, before, courseRows(t, e, fpCourse))
}

// ":" in a key is the canonical.ID row-kind separator; tenant keys may not use it.
func TestIngestRejectsSeparatorInKeys(t *testing.T) {
	e := setup(t)
	b, err := buildTree(t, canonical.CourseMeta{SchemaVersion: 1, Slug: "demo", Title: "Demo"}, lessonDoc("demo/a:question:x", "demo", "A"))
	require.NoError(t, err)
	_, err = e.svc.Ingest(context.Background(), e.orgA, e.user, b.Archive)
	require.ErrorIs(t, err, contentrelease.ErrInvalid)
}
