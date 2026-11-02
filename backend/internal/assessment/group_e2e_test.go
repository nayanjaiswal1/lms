package assessment

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// seedOrg inserts a minimal organization into pool.
func seedOrg(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	suffix := fmt.Sprintf("%012d", time.Now().UnixNano()%1_000_000_000_000)
	var orgID string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO organizations (name, slug) VALUES ($1, $2) RETURNING id`,
		"Group Test Org "+suffix, "gt"+suffix,
	).Scan(&orgID); err != nil {
		t.Fatalf("create org: %v", err)
	}
	return orgID
}

// seedGroupOrg returns a repo on a fresh isolated database plus one org in it.
func seedGroupOrg(t *testing.T) (*Repo, string) {
	t.Helper()
	pool := testdb.New(t)
	return NewRepo(pool), seedOrg(t, pool)
}

// seedUser inserts a minimal user row (users are only tied to an org through
// org_members / group_members).
func seedUser(t *testing.T, pool *pgxpool.Pool, orgID string) string {
	t.Helper()
	var userID string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name) VALUES ($1, 'Group Test User') RETURNING id`,
		fmt.Sprintf("group-test-%d@"+testdomain.Domain, time.Now().UnixNano()),
	).Scan(&userID); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner')`, orgID, userID); err != nil {
		t.Fatalf("add org member: %v", err)
	}
	return userID
}

// seedGroup inserts a group (optionally under parentID) directly.
func seedGroup(t *testing.T, pool *pgxpool.Pool, orgID, creatorID string, parentID *string, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO groups (org_id, parent_id, name, slug, created_by) VALUES ($1, $2, $3, $3, $4) RETURNING id`,
		orgID, parentID, name, creatorID).Scan(&id); err != nil {
		t.Fatalf("create group %s: %v", name, err)
	}
	return id
}

func seedStudent(t *testing.T, pool *pgxpool.Pool, orgID, groupID string) string {
	t.Helper()
	uid := seedUser(t, pool, orgID)
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'student')`, groupID, uid); err != nil {
		t.Fatalf("add student: %v", err)
	}
	return uid
}

func seedCourse(t *testing.T, pool *pgxpool.Pool, orgID, creatorID string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Course', $3) RETURNING id`,
		orgID, creatorID, fmt.Sprintf("course-%d", time.Now().UnixNano())).Scan(&id); err != nil {
		t.Fatalf("create course: %v", err)
	}
	return id
}

func enrolled(t *testing.T, pool *pgxpool.Pool, userID, courseID string) bool {
	t.Helper()
	var ok bool
	if err := pool.QueryRow(context.Background(),
		`SELECT EXISTS (SELECT 1 FROM enrollments WHERE user_id = $1 AND course_id = $2)`, userID, courseID).Scan(&ok); err != nil {
		t.Fatalf("check enrollment: %v", err)
	}
	return ok
}

// Assigning a course to a group enrolls the students of its whole subtree in
// the same call (not mentors), and a student who joins a child later through
// an accepted invitation is enrolled too.
func TestAssignGroupCourse_EnrollsSubtreeStudents(t *testing.T) {
	repo, orgID := seedGroupOrg(t)
	ctx := context.Background()
	creator := seedUser(t, repo.pool, orgID)

	class := seedGroup(t, repo.pool, orgID, creator, nil, "class")
	section := seedGroup(t, repo.pool, orgID, creator, &class, "section")
	inClass := seedStudent(t, repo.pool, orgID, class)
	inSection := seedStudent(t, repo.pool, orgID, section)
	mentor := seedUser(t, repo.pool, orgID)
	if _, err := repo.pool.Exec(ctx, `INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'mentor')`, class, mentor); err != nil {
		t.Fatalf("add mentor: %v", err)
	}
	course := seedCourse(t, repo.pool, orgID, creator)

	if err := repo.AssignGroupCourse(ctx, orgID, class, course, creator); err != nil {
		t.Fatalf("assign: %v", err)
	}
	for name, uid := range map[string]string{"class student": inClass, "section student": inSection} {
		if !enrolled(t, repo.pool, uid, course) {
			t.Errorf("%s not enrolled", name)
		}
	}
	if enrolled(t, repo.pool, mentor, course) {
		t.Error("mentor must not be enrolled as a student")
	}

	// Progress and analytics of the parent cover the subtree's students and the course.
	progress, err := repo.GetGroupProgress(ctx, orgID, class)
	if err != nil || len(progress) != 2 {
		t.Fatalf("progress: len=%d err=%v, want the 2 students of the subtree", len(progress), err)
	}
	for _, p := range progress {
		if p.CoursesEnrolled != 1 {
			t.Errorf("%s courses_enrolled = %d, want 1", p.UserID, p.CoursesEnrolled)
		}
	}
	if _, err := repo.GroupAnalytics(ctx, orgID, class); err != nil {
		t.Fatalf("analytics: %v", err)
	}

	// Accepting an invitation into the section enrolls via the ancestor's course.
	learner := seedUser(t, repo.pool, orgID)
	email := "group-learner@" + testdomain.Domain
	if _, err := repo.pool.Exec(ctx, `UPDATE users SET email = $2 WHERE id = $1`, learner, email); err != nil {
		t.Fatalf("set email: %v", err)
	}
	const raw = "group-enroll-token"
	if _, err := repo.pool.Exec(ctx,
		`INSERT INTO group_invitations (group_id, org_id, email, invited_by, token_hash, expires_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		section, orgID, email, creator, hashToken(raw), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("seed invitation: %v", err)
	}
	if _, _, err := repo.AcceptInvitation(ctx, raw, learner, email); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if !enrolled(t, repo.pool, learner, course) {
		t.Error("invited student not enrolled in the course assigned to the parent group")
	}
	var role string
	if err := repo.pool.QueryRow(ctx, `SELECT role FROM group_members WHERE group_id = $1 AND user_id = $2`, section, learner).Scan(&role); err != nil || role != groups.RoleStudent {
		t.Errorf("accepted member role = %q (err %v), want student", role, err)
	}
}
