package courses

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// Archiving hides an enrollment from the default list but keeps it (and its progress); unenrolling is
// only for free, non-group courses and deletes the progress with the enrollment.
func TestEnrollmentArchiveAndUnenroll(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	org, user, free := seedCourseFixture(t, ctx, pool)
	var paid, module string
	if err := pool.QueryRow(ctx, `UPDATE courses SET is_free = true WHERE id = $1 RETURNING id`, free).Scan(&free); err != nil {
		t.Fatalf("free course: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO courses (org_id, creator_id, title, slug, is_free, price_cents) VALUES ($1, $2, 'Paid', 'paid', false, 999) RETURNING id`, org, user).Scan(&paid); err != nil {
		t.Fatalf("paid course: %v", err)
	}
	var section string
	if err := pool.QueryRow(ctx, `INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id`, free).Scan(&section); err != nil {
		t.Fatalf("section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO course_modules (section_id, course_id, title, type, position) VALUES ($1, $2, 'M', 'notes', 0) RETURNING id`, section, free).Scan(&module); err != nil {
		t.Fatalf("module: %v", err)
	}
	for _, id := range []string{free, paid} {
		if _, err := repo.CreateEnrollment(ctx, Enrollment{UserID: user, CourseID: id}); err != nil {
			t.Fatalf("enroll: %v", err)
		}
	}
	if _, err := repo.UpsertProgress(ctx, ModuleProgress{UserID: user, ModuleID: module, CourseID: free, Status: ProgressInProgress}); err != nil {
		t.Fatalf("progress: %v", err)
	}

	count := func(archived bool) int {
		list, err := repo.GetMyEnrollments(ctx, user, org, archived)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		return len(list)
	}
	if err := repo.SetEnrollmentArchived(ctx, org, user, free, true); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if count(false) != 1 || count(true) != 1 {
		t.Fatalf("archived course must leave the active list and join the archived one")
	}
	if err := repo.SetEnrollmentArchived(ctx, org, user, free, false); err != nil || count(false) != 2 {
		t.Fatalf("unarchive: err=%v active=%d", err, count(false))
	}

	if err := repo.Unenroll(ctx, org, user, paid); !errors.Is(err, ErrConflict) {
		t.Fatalf("paid unenroll = %v, want ErrConflict", err)
	}
	if err := repo.Unenroll(ctx, org, user, free); err != nil {
		t.Fatalf("free unenroll: %v", err)
	}
	var progress int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM module_progress WHERE user_id = $1 AND course_id = $2`, user, free).Scan(&progress); err != nil || progress != 0 {
		t.Fatalf("progress left after unenroll: n=%d err=%v", progress, err)
	}
	if err := repo.Unenroll(ctx, org, user, free); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second unenroll = %v, want ErrNotFound", err)
	}
}
