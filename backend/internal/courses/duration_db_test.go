package courses

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// Titles and schedules that already state a timeline become duration_days; a duration someone set is kept.
func TestApplyCourseDurations(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var org, user string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('d-org', 'd-org') RETURNING id`).Scan(&org); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('d@x.io', 'D') RETURNING id`).Scan(&user); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	seed := func(title, slug, extra string) {
		q := `INSERT INTO courses (org_id, creator_id, title, slug, difficulty, status, is_free) VALUES ($1, $2, $3, $4, 'beginner', 'published', true)`
		if _, err := pool.Exec(ctx, q, org, user, title, slug); err != nil {
			t.Fatalf("seed %s: %v", slug, err)
		}
		if extra != "" {
			if _, err := pool.Exec(ctx, `UPDATE courses SET `+extra+` WHERE slug = $1`, slug); err != nil {
				t.Fatalf("extra %s: %v", slug, err)
			}
		}
	}
	seed("45-Day Interview Preparation Bootcamp", "c-45", "")
	seed("100 Days of DevOps", "c-100", "")
	seed("Docker Essentials", "c-sched", "starts_at = now(), ends_at = now() + interval '14 days'")
	seed("Linux Basics", "c-kept", "duration_days = 20")
	seed("Plain Course", "c-none", "")
	seed("45-Day Bundle Bootcamp", "c-bundle", "source = 'bundle'")
	if _, err := pool.Exec(ctx, `SELECT apply_course_durations()`); err != nil {
		t.Fatalf("apply: %v", err)
	}
	for slug, want := range map[string]struct {
		title string
		days  int
	}{
		"c-45":    {"Interview Preparation Bootcamp", 45},
		"c-100":   {"100 Days of DevOps", 100},
		"c-sched": {"Docker Essentials", 14},
		"c-kept":  {"Linux Basics", 20},
		"c-none":  {"Plain Course", 0},
		// a bundle course keeps its authored title (it is the release content) and still gets its duration
		"c-bundle": {"45-Day Bundle Bootcamp", 45},
	} {
		var title string
		var days *int
		if err := pool.QueryRow(ctx, `SELECT title, duration_days FROM courses WHERE slug = $1`, slug).Scan(&title, &days); err != nil {
			t.Fatalf("read %s: %v", slug, err)
		}
		if title != want.title || (want.days == 0) != (days == nil) || (days != nil && *days != want.days) {
			t.Errorf("%s: got %q / %v, want %q / %d", slug, title, days, want.title, want.days)
		}
	}
}
