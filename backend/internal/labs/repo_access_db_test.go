package labs

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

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

	ok, err = repo.CanAccessLab(ctx, studentID, orgID, lab, nil)
	require.NoError(t, err)
	require.False(t, ok, "unenrolled student must not open a standalone lab directly")

	lab.Scope, lab.CourseID = ScopeCourse, &courseID
	ok, err = repo.CanAccessLab(ctx, studentID, orgID, lab, nil)
	require.NoError(t, err)
	require.False(t, ok)

	_, err = pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1,$2)`, studentID, courseID)
	require.NoError(t, err)
	ok, err = repo.CanAccessLab(ctx, studentID, orgID, lab, &moduleID)
	require.NoError(t, err)
	require.True(t, ok)

	lab.Scope, lab.CourseID = ScopeStandalone, nil
	ok, err = repo.CanAccessLab(ctx, studentID, orgID, lab, nil)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestGetLabForSession_PlatformLabFromAnotherOrg(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	ownerOrgID, _, _, labID := seedLabFixture(t, ctx, pool)

	var learnerOrgID, versionID string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ('learner-org', 'Learner Org') RETURNING id`).Scan(&learnerOrgID))
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT published_version_id FROM lab_definitions WHERE id=$1`, labID).Scan(&versionID))
	session := &LabSession{LabID: labID, TaskVersionID: versionID, OrgID: learnerOrgID}

	_, err := repo.GetLabForSession(ctx, session)
	require.ErrorIs(t, err, ErrNotFound, "another org's private lab must stay invisible")

	_, err = pool.Exec(ctx, `UPDATE lab_definitions SET library_visibility='platform' WHERE id=$1`, labID)
	require.NoError(t, err)
	lab, err := repo.GetLabForSession(ctx, session)
	require.NoError(t, err)
	require.Equal(t, labID, lab.ID)
	require.Equal(t, ownerOrgID, lab.OrgID)
}
