package courses

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestPublishCourseReportsEveryProblemThenPublishes(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	orgID, _, courseID := seedCourseFixture(t, ctx, pool)
	repo := NewRepo(pool)

	if _, err := pool.Exec(ctx,
		`UPDATE courses SET is_free = false, price_cents = 0, description = '  ' WHERE id = $1`, courseID); err != nil {
		t.Fatalf("make paid: %v", err)
	}
	var sectionID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'Intro', 0) RETURNING id`, courseID,
	).Scan(&sectionID); err != nil {
		t.Fatalf("section: %v", err)
	}

	var blocked PublishBlockedError
	if err := repo.PublishCourse(ctx, orgID, courseID); !errors.As(err, &blocked) {
		t.Fatalf("publish empty paid course: err = %v, want PublishBlockedError", err)
	}
	got := slices.Sorted(maps.Keys(blocked.Problems))
	if want := []string{"description", "modules", "price_cents"}; !slices.Equal(got, want) {
		t.Fatalf("problems = %v, want %v", got, want)
	}

	if _, err := pool.Exec(ctx,
		`UPDATE courses SET price_cents = 49900, description = 'Learn it.' WHERE id = $1`, courseID); err != nil {
		t.Fatalf("fix course: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'Welcome', 'notes', 0)`,
		courseID, sectionID); err != nil {
		t.Fatalf("module: %v", err)
	}
	if err := repo.PublishCourse(ctx, orgID, courseID); err != nil {
		t.Fatalf("publish valid course: %v", err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM courses WHERE id = $1`, courseID).Scan(&status); err != nil || status != "published" {
		t.Fatalf("status = %q err=%v, want published", status, err)
	}
}

func TestArchivedCourseComesBackAsDraft(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	orgID, _, courseID := seedCourseFixture(t, ctx, pool)
	repo := NewRepo(pool)
	if err := repo.RestoreCourse(ctx, orgID, courseID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("restore of a live course: %v, want ErrNotFound", err)
	}
	if err := repo.ArchiveCourse(ctx, orgID, courseID); err != nil {
		t.Fatal(err)
	}
	if err := repo.RestoreCourse(ctx, orgID, courseID); err != nil {
		t.Fatal(err)
	}
	c, err := repo.GetCourse(ctx, orgID, courseID)
	if err != nil || c.Status != StatusDraft {
		t.Fatalf("status = %q, %v; want draft", c.Status, err)
	}
}

func TestSlugFollowsTitleOnlyWhileDraft(t *testing.T) {
	draft := Course{Title: "Old", Slug: "old-1a2b", Status: StatusDraft}
	if got := slugAfterRename(draft, "New name"); !strings.HasPrefix(got, "new-name-") {
		t.Errorf("draft slug = %q", got)
	}
	if got := slugAfterRename(draft, "Old"); got != draft.Slug {
		t.Errorf("unchanged title changed the slug to %q", got)
	}
	live := draft
	live.Status = StatusPublished
	if got := slugAfterRename(live, "New name"); got != live.Slug {
		t.Errorf("published slug changed to %q", got)
	}
}
