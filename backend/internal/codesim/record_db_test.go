package codesim

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/pagination"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

const solution = `def two_sum(nums, target):
    seen = {}
    for i, n in enumerate(nums):
        if target - n in seen:
            return [seen[target - n], i]
        seen[n] = i
    return []
`

type practiceFixture struct {
	pool      *pgxpool.Pool
	orgID     string
	problemID string
}

func newPracticeFixture(t *testing.T, pool *pgxpool.Pool, slug string) practiceFixture {
	t.Helper()
	ctx := context.Background()
	f := practiceFixture{pool: pool}
	var ownerID, courseID, sectionID, moduleID string
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ($1, $1) RETURNING id`, slug).Scan(&f.orgID))
	ownerID = f.user(t, slug+"-owner")
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Course', $3) RETURNING id`, f.orgID, ownerID, slug).Scan(&courseID))
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO course_sections (course_id, title) VALUES ($1, 'S') RETURNING id`, courseID).Scan(&sectionID))
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO course_modules (course_id, section_id, title, type) VALUES ($1, $2, 'M', 'coding') RETURNING id`, courseID, sectionID).Scan(&moduleID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO coding_problems (module_id, position, title, difficulty, content) VALUES ($1, 0, 'Two Sum', 'easy', '{}') RETURNING id`, moduleID).Scan(&f.problemID))
	return f
}

func (f practiceFixture) user(t *testing.T, name string) string {
	t.Helper()
	var id string
	require.NoError(t, f.pool.QueryRow(context.Background(), `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("%s@%s", name, testdomain.Domain), name).Scan(&id))
	return id
}

func (f practiceFixture) submit(t *testing.T, userID, code string) {
	t.Helper()
	ctx := context.Background()
	var id string
	require.NoError(t, f.pool.QueryRow(ctx,
		`INSERT INTO coding_problem_submissions (org_id, user_id, problem_id, language, source_code, status, tests_passed, tests_total, runtime_ms)
		 VALUES ($1, $2, $3, 'python', $4, 'accepted', 1, 1, 1) RETURNING id`, f.orgID, userID, f.problemID, code).Scan(&id))
	require.NoError(t, Record(ctx, f.pool, Submission{OrgID: f.orgID, QuestionID: f.problemID, UserID: userID,
		Source: SourcePractice, SubmissionID: id, Language: "python", Code: code}, 0.9))
}

func TestRecordFlagsCopiesWithinOrgOnly(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	a := newPracticeFixture(t, pool, "sim-a")
	b := newPracticeFixture(t, pool, "sim-b")
	alice, bob, carol := a.user(t, "alice"), a.user(t, "bob"), b.user(t, "carol")

	a.submit(t, alice, solution)
	a.submit(t, alice, "# again\n"+solution)
	b.submit(t, carol, solution)
	page, err := svc.List(ctx, a.orgID, StatusOpen, pagination.Params{Limit: 20})
	require.NoError(t, err)
	require.Empty(t, page.Items, "own resubmissions and other orgs are never compared")

	a.submit(t, bob, "# mine\n"+solution)
	page, err = svc.List(ctx, a.orgID, StatusOpen, pagination.Params{Limit: 20})
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	flag := page.Items[0]
	require.Equal(t, bob, flag.UserID)
	require.Equal(t, 2, flag.Matches)
	require.Equal(t, "practice", flag.Source)

	d, err := svc.Get(ctx, a.orgID, flag.ID)
	require.NoError(t, err)
	require.Len(t, d.Matched, 2)
	require.Equal(t, alice, d.Matched[0].UserID)
	_, err = svc.Get(ctx, b.orgID, flag.ID)
	require.ErrorIs(t, err, ErrFlagNotFound, "flags are tenant-scoped")

	require.NoError(t, svc.Review(ctx, a.orgID, alice, flag.ID, StatusDismissed))
	page, err = svc.List(ctx, a.orgID, StatusOpen, pagination.Params{Limit: 20})
	require.NoError(t, err)
	require.Empty(t, page.Items)
	var audits int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE action = 'similarity_flag.review' AND target_id = $1`, flag.ID).Scan(&audits))
	require.Equal(t, 1, audits)
	require.ErrorIs(t, svc.Review(ctx, b.orgID, carol, flag.ID, StatusConfirmed), ErrFlagNotFound)
}
