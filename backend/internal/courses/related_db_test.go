package courses

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/embedcache"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestRelatedCoursesScopeAndFallback(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(NewRepo(pool), nil, nil, &config.Config{}, nil, nil)
	svc.SetEmbeddings(embedcache.New(pool, nil, "", 0))
	orgID, creator, source := seedCourseFixture(t, ctx, pool)

	course := func(org, slug, status string, tags []string) string {
		t.Helper()
		if tags == nil {
			tags = []string{}
		}
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO courses (org_id, creator_id, title, slug, status, tags) VALUES ($1, $2, $3, $3, $4, $5) RETURNING id`,
			org, creator, slug, status, tags).Scan(&id); err != nil {
			t.Fatalf("seed course %s: %v", slug, err)
		}
		return id
	}
	user := func(name string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, name+"@"+testdomain.Domain, name).Scan(&id); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		return id
	}
	enroll := func(userID, courseID string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, userID, courseID); err != nil {
			t.Fatalf("enroll: %v", err)
		}
	}
	var otherOrg string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('related-other', 'O') RETURNING id`).Scan(&otherOrg); err != nil {
		t.Fatalf("seed org: %v", err)
	}

	together := course(orgID, "together", "published", nil)
	topical := course(orgID, "topical", "published", []string{"go"})
	taken := course(orgID, "taken", "published", nil)
	draft := course(orgID, "draft", "draft", nil)
	foreign := course(otherOrg, "foreign", "published", nil)
	if _, err := pool.Exec(ctx, `UPDATE courses SET tags = '{go}' WHERE id = $1`, source); err != nil {
		t.Fatal(err)
	}

	viewer := user("related-viewer")
	enroll(viewer, taken)
	for _, name := range []string{"related-a", "related-b"} {
		u := user(name)
		enroll(u, source)
		enroll(u, together)
		enroll(u, foreign)
	}

	got, err := svc.RelatedCourses(ctx, orgID, viewer, source)
	if err != nil {
		t.Fatalf("related: %v", err)
	}
	ids := make([]string, len(got))
	for i, c := range got {
		ids[i] = c.ID
	}
	for _, banned := range []string{source, taken, draft, foreign} {
		if slices.Contains(ids, banned) {
			t.Fatalf("result %v must not contain %s", ids, banned)
		}
	}
	if len(ids) != 2 || !slices.Contains(ids, together) || !slices.Contains(ids, topical) {
		t.Fatalf("got %v, want together and topical", ids)
	}

	if _, err := svc.RelatedCourses(ctx, otherOrg, viewer, source); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other org asking about this course: err=%v, want ErrNotFound", err)
	}
}
