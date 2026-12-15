package contentrelease_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/courses"
)

func TestEnrollmentPinKeepsCompletionStable(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()
	r1 := e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha", "b": "beta"}))
	course := r1.CourseID
	var legacy string
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('legacy@mindforge.test', 'l') RETURNING id`).Scan(&legacy))
	crepo := courses.NewRepo(e.pool)
	_, err := crepo.CreateEnrollment(ctx, courses.Enrollment{UserID: e.user, CourseID: course})
	require.NoError(t, err)

	_, err = e.pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1,$2)`, legacy, course)
	require.NoError(t, err)

	var pinned *string
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT release_id::text FROM enrollments WHERE user_id=$1 AND course_id=$2`, e.user, course).Scan(&pinned))
	require.NotNil(t, pinned)
	require.Equal(t, r1.ID, *pinned)

	for _, u := range []string{e.user, legacy} {
		for _, k := range []string{"a", "b"} {
			_, err := e.pool.Exec(ctx, `INSERT INTO module_progress (user_id, module_id, course_id, status) VALUES ($1,$2,$3,'completed')`,
				u, canonical.ID(contentrelease.Namespace(e.orgA)+"demo/"+k, "module"), course)
			require.NoError(t, err)
		}
	}
	cp, err := crepo.GetCourseProgress(ctx, e.user, course)
	require.NoError(t, err)
	require.Equal(t, 100.0, cp.Pct)

	e.ingestLive(t, e.orgA, archive(t, map[string]string{"a": "alpha", "b": "beta", "c": "gamma"}))

	cp, err = crepo.GetCourseProgress(ctx, e.user, course)
	require.NoError(t, err)
	require.Equal(t, []int{2, 2}, []int{cp.Completed, cp.Total}, "pinned learner stays complete")
	require.Equal(t, 100.0, cp.Pct)

	cp, err = crepo.GetCourseProgress(ctx, legacy, course)
	require.NoError(t, err)
	require.Equal(t, []int{2, 3}, []int{cp.Completed, cp.Total}, "unpinned enrollment counts the live module set")
}

func TestActivateMaterialisesTranslationsWithFallback(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()
	b := archive(t, map[string]string{"a": "alpha", "b": "beta"})

	tree, err := release.ReadArchive(b.Archive)
	require.NoError(t, err)
	tree["i18n/hi/demo/a.md"] = []byte("अल्फा\n")
	nb, err := release.Build(tree)
	require.NoError(t, err, "fixture with a translation must build")
	e.ingestLive(t, e.orgA, nb)

	crepo := courses.NewRepo(e.pool)
	modA := canonical.ID(contentrelease.Namespace(e.orgA)+"demo/a", "module")
	modB := canonical.ID(contentrelease.Namespace(e.orgA)+"demo/b", "module")
	got, err := crepo.ListModuleTranslations(ctx, e.orgA, modA)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "hi", got[0].Locale)
	none, err := crepo.ListModuleTranslations(ctx, e.orgA, modB)
	require.NoError(t, err)
	require.Empty(t, none)
	require.NotNil(t, none)
}

func TestIngestRejectsNonPlatformImage(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ok := labArchive(t, "x")
	_, err := e.svc.Ingest(context.Background(), e.orgA, e.user, ok.Archive)
	require.NoError(t, err, "platform image accepted")

	tree, err := release.ReadArchive(ok.Archive)
	require.NoError(t, err)
	for p, b := range tree {
		if strings.HasSuffix(p, "lab.yaml") || strings.HasSuffix(p, ".yaml") || strings.HasSuffix(p, ".yml") {
			tree[p] = bytes.ReplaceAll(b, []byte("mindforge/lab-k8s:1.31"), []byte("evil/miner:1"))
		}
	}
	bad, err := release.Build(tree)
	require.NoError(t, err, "fixture with a non-platform image must build so Ingest can reject it")
	_, err = e.svc.Ingest(context.Background(), e.orgA, e.user, bad.Archive)
	require.ErrorIs(t, err, contentrelease.ErrInvalid)
}
