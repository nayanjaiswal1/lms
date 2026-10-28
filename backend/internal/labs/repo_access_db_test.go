package labs

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// TestCanAccessLab_RequiresEnrollmentForCourseLabs guards the audit finding
// that lab read/start ignored enrollment for course-placed labs.
func TestCanAccessLab_RequiresEnrollmentForCourseLabs(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	orgID, _, moduleID, labID := seedLabFixture(t, ctx, pool)

	var studentID, courseID string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('stu@`+testdomain.Domain+`', 'Stu') RETURNING id`).Scan(&studentID))
	require.NoError(t, pool.QueryRow(ctx, `SELECT course_id FROM course_modules WHERE id=$1`, moduleID).Scan(&courseID))
	lab, err := repo.GetLab(ctx, labID, orgID)
	require.NoError(t, err)

	ok, err := repo.CanAccessLab(ctx, studentID, orgID, lab, &moduleID)
	require.NoError(t, err)
	require.False(t, ok, "unenrolled student must not open a course-placed lab")

	// A lab opened without a module is not open to everyone either.
	ok, err = repo.CanAccessLab(ctx, studentID, orgID, lab, nil)
	require.NoError(t, err)
	require.False(t, ok, "unenrolled student must not open a standalone lab directly")

	// Course-scoped lab requires enrollment too.
	lab.Scope, lab.CourseID = ScopeCourse, &courseID
	ok, err = repo.CanAccessLab(ctx, studentID, orgID, lab, nil)
	require.NoError(t, err)
	require.False(t, ok)

	_, err = pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1,$2)`, studentID, courseID)
	require.NoError(t, err)
	ok, err = repo.CanAccessLab(ctx, studentID, orgID, lab, &moduleID)
	require.NoError(t, err)
	require.True(t, ok)

	// Enrollment in the course placing the lab also opens it without a module.
	lab.Scope, lab.CourseID = ScopeStandalone, nil
	ok, err = repo.CanAccessLab(ctx, studentID, orgID, lab, nil)
	require.NoError(t, err)
	require.True(t, ok)
}
