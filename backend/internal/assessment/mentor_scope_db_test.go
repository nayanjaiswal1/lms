package assessment

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type mentorFixture struct {
	pool                         *pgxpool.Pool
	perms                        *authz.Service
	groups                       *groups.Service
	orgID                        string
	mentorA, mentorB, instructor string
	groupA, groupB, childOfA     string
}

func mentorSeedUser(t *testing.T, pool *pgxpool.Pool, orgID, role, tag string) string {
	t.Helper()
	ctx := context.Background()
	var id string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("mentor-scope-%s@"+testdomain.Domain, tag), tag).Scan(&id); err != nil {
		t.Fatalf("seed user %s: %v", tag, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, $3)`, orgID, id, role); err != nil {
		t.Fatalf("seed member %s: %v", tag, err)
	}
	if err := sysrole.Sync(ctx, pool, orgID, id, role, ""); err != nil {
		t.Fatalf("sync role %s: %v", tag, err)
	}
	return id
}

func mentorSeedGroup(t *testing.T, pool *pgxpool.Pool, orgID, createdBy string, parentID, mentorID *string, slug string) string {
	t.Helper()
	id := seedGroup(t, pool, orgID, createdBy, parentID, slug)
	if mentorID != nil {
		if _, err := pool.Exec(context.Background(),
			`INSERT INTO group_members (group_id, user_id, role, is_lead) VALUES ($1, $2, 'mentor', true)`, id, *mentorID); err != nil {
			t.Fatalf("seed mentor %s: %v", slug, err)
		}
	}
	return id
}

// newMentorFixture: mentorA mentors groupA (which has childOfA below it);
// mentorB mentors groupB.
func newMentorFixture(t *testing.T) mentorFixture {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	// Unreachable Redis: the permission cache misses and falls through to the DB.
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	perms := authz.NewService(authz.NewRepo(pool), authz.NewCache(rdb))
	f := mentorFixture{pool: pool, perms: perms, groups: groups.NewService(pool, perms)}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Mentor Scope Org', 'mentor-scope-org') RETURNING id`).Scan(&f.orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	f.mentorA = mentorSeedUser(t, pool, f.orgID, "mentor", "a")
	f.mentorB = mentorSeedUser(t, pool, f.orgID, "mentor", "b")
	f.instructor = mentorSeedUser(t, pool, f.orgID, "instructor", "i")
	f.groupA = mentorSeedGroup(t, pool, f.orgID, f.instructor, nil, &f.mentorA, "group-a")
	f.groupB = mentorSeedGroup(t, pool, f.orgID, f.instructor, nil, &f.mentorB, "group-b")
	f.childOfA = mentorSeedGroup(t, pool, f.orgID, f.instructor, &f.groupA, nil, "child-of-a")
	return f
}

func (f mentorFixture) status(h http.Handler, userID, path string) int {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: userID, OrgID: f.orgID}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestMentorAssessmentScope_OnlyAssignedToOwnGroups(t *testing.T) {
	f := newMentorFixture(t)
	ctx := context.Background()
	var inB, inChildOfA string
	for _, a := range []struct {
		dst   *string
		slug  string
		group string
	}{{&inB, "quiz-b", f.groupB}, {&inChildOfA, "quiz-child", f.childOfA}} {
		if err := f.pool.QueryRow(ctx,
			`INSERT INTO assessments (org_id, title, slug, created_by) VALUES ($1, $2, $2, $3) RETURNING id`,
			f.orgID, a.slug, f.instructor).Scan(a.dst); err != nil {
			t.Fatalf("seed assessment: %v", err)
		}
		if _, err := f.pool.Exec(ctx,
			`INSERT INTO content_assignments (content_type, content_id, assignee_type, assignee_id, assigned_by)
			 VALUES ('assessment', $1, $2, $3, $4)`,
			*a.dst, groups.AssigneeGroup, a.group, f.instructor); err != nil {
			t.Fatalf("seed assignment: %v", err)
		}
	}

	r := chi.NewRouter()
	r.With(mentorAssessmentScope(f.pool, f.groups)).Get("/assessments/{assessmentID}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	cases := []struct {
		name       string
		user, path string
		want       int
	}{
		{"mentor of the assigned group", f.mentorB, "/assessments/" + inB, http.StatusOK},
		{"mentor of another group", f.mentorA, "/assessments/" + inB, http.StatusForbidden},
		{"mentor of the parent covers a child assignment", f.mentorA, "/assessments/" + inChildOfA, http.StatusOK},
		{"group manager unscoped", f.instructor, "/assessments/" + inB, http.StatusOK},
	}
	for _, c := range cases {
		if got := f.status(r, c.user, c.path); got != c.want {
			t.Errorf("%s: status %d, want %d", c.name, got, c.want)
		}
	}
}

func TestMentorAttemptScope_OnlyOwnGroupStudents(t *testing.T) {
	f := newMentorFixture(t)
	ctx := context.Background()
	var asmt string
	if err := f.pool.QueryRow(ctx,
		`INSERT INTO assessments (org_id, title, slug, created_by) VALUES ($1, 'Q', 'q', $2) RETURNING id`,
		f.orgID, f.instructor).Scan(&asmt); err != nil {
		t.Fatalf("seed assessment: %v", err)
	}
	attemptBy := func(tag, groupID string) string {
		uid := mentorSeedUser(t, f.pool, f.orgID, "learner", tag)
		if _, err := f.pool.Exec(ctx, `INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'student')`, groupID, uid); err != nil {
			t.Fatalf("seed student: %v", err)
		}
		var att string
		if err := f.pool.QueryRow(ctx,
			`INSERT INTO assessment_attempts (assessment_id, user_id, org_id, status) VALUES ($1, $2, $3, 'in_progress') RETURNING id`,
			asmt, uid, f.orgID).Scan(&att); err != nil {
			t.Fatalf("seed attempt: %v", err)
		}
		return att
	}
	inChild, inB := attemptBy("sc", f.childOfA), attemptBy("sb", f.groupB)

	r := chi.NewRouter()
	r.With(mentorAttemptScope(f.pool, f.groups)).Get("/attempts/{attemptID}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	if got := f.status(r, f.mentorA, "/attempts/"+inChild); got != http.StatusOK {
		t.Errorf("mentor of the parent, student in a child: status %d, want 200", got)
	}
	if got := f.status(r, f.mentorA, "/attempts/"+inB); got != http.StatusForbidden {
		t.Errorf("mentor reading another group's student: status %d, want 403", got)
	}
}
