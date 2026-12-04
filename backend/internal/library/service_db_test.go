package library

import (
	"context"
	"github.com/mindforge/backend/internal/testdomain"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/testdb"
)

type libraryFixture struct {
	orgID, userID, courseID, sectionID, labID string
}

func seedLibraryFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool) libraryFixture {
	t.Helper()
	var f libraryFixture

	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ('acme-library', 'Acme Library') RETURNING id`,
	).Scan(&f.orgID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('builder@`+testdomain.Domain+`', 'Builder') RETURNING id`,
	).Scan(&f.userID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1,$2,'Course','course') RETURNING id`,
		f.orgID, f.userID,
	).Scan(&f.courseID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO course_sections (course_id, title, position) VALUES ($1,'Section',0) RETURNING id`,
		f.courseID,
	).Scan(&f.sectionID))

	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_definitions (org_id, title, lab_type, environment, is_published, created_by, library_visibility, scope)
		 VALUES ($1,'Debug Django','terminal','mindforge/lab-terminal:1',true,$2,'org','standalone') RETURNING id`,
		f.orgID, f.userID,
	).Scan(&f.labID))
	var versionID string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_task_versions (lab_id, version, tasks, published_by) VALUES ($1,1,'[]'::jsonb,$2) RETURNING id`,
		f.labID, f.userID,
	).Scan(&versionID))
	_, err := pool.Exec(ctx, `UPDATE lab_definitions SET published_version_id=$2 WHERE id=$1`, f.labID, versionID)
	require.NoError(t, err)

	return f
}

type allowImages struct{ denied []string }

func (p allowImages) CheckImageAllowed(_ context.Context, _, image string) error {
	if slices.Contains(p.denied, image) {
		return labs.ErrImageNotAllowed
	}
	return nil
}

func newTestService(pool *pgxpool.Pool) *Service {
	svc := NewService(pool, NewRepo(pool), courses.NewRepo(pool), labs.NewRepo(pool), nil, assessment.NewRepo(pool))
	svc.images = allowImages{}
	return svc
}

func TestAttach_InsertsLabModuleAndShiftsPositions(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	f := seedLibraryFixture(t, ctx, pool)
	svc := newTestService(pool)

	coursesRepo := courses.NewRepo(pool)

	first, err := coursesRepo.CreateModule(ctx, courses.CourseModule{
		CourseID: f.courseID, SectionID: f.sectionID, Title: "First", Type: courses.ModuleTypeVideo,
	})
	require.NoError(t, err)
	second, err := coursesRepo.CreateModule(ctx, courses.CourseModule{
		CourseID: f.courseID, SectionID: f.sectionID, Title: "Second", Type: courses.ModuleTypeVideo,
	})
	require.NoError(t, err)
	require.Equal(t, 0, first.Position)
	require.Equal(t, 1, second.Position)

	insertAt := 1
	inserted, err := svc.Attach(ctx, f.orgID, f.userID, AttachReq{
		SectionID:  f.sectionID,
		Position:   &insertAt,
		Kind:       KindLab,
		ItemID:     f.labID,
		IsRequired: true,
	})
	require.NoError(t, err)
	require.Equal(t, 1, inserted.Position)
	require.Equal(t, courses.ModuleTypeLab, inserted.Type)
	require.NotNil(t, inserted.LabID)
	require.Equal(t, f.labID, *inserted.LabID)
	require.True(t, inserted.LabIsRequired)

	reloadedFirst, err := coursesRepo.GetModule(ctx, f.orgID, first.ID)
	require.NoError(t, err)
	require.Equal(t, 0, reloadedFirst.Position)
	reloadedSecond, err := coursesRepo.GetModule(ctx, f.orgID, second.ID)
	require.NoError(t, err)
	require.Equal(t, 2, reloadedSecond.Position)
}

func TestAttach_AppendsWhenPositionOmitted(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	f := seedLibraryFixture(t, ctx, pool)
	svc := newTestService(pool)

	coursesRepo := courses.NewRepo(pool)
	_, err := coursesRepo.CreateModule(ctx, courses.CourseModule{
		CourseID: f.courseID, SectionID: f.sectionID, Title: "Only", Type: courses.ModuleTypeVideo,
	})
	require.NoError(t, err)

	inserted, err := svc.Attach(ctx, f.orgID, f.userID, AttachReq{
		SectionID: f.sectionID, Kind: KindLab, ItemID: f.labID,
	})
	require.NoError(t, err)
	require.Equal(t, 1, inserted.Position)
}

func TestAttach_CrossOrgSectionRejected(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	f := seedLibraryFixture(t, ctx, pool)
	svc := newTestService(pool)

	var otherOrgID string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ('other-library-org', 'Other Org') RETURNING id`,
	).Scan(&otherOrgID))

	_, err := svc.Attach(ctx, otherOrgID, f.userID, AttachReq{
		SectionID: f.sectionID, Kind: KindLab, ItemID: f.labID,
	})
	require.ErrorIs(t, err, courses.ErrNotFound)
}

func TestAttach_CrossOrgLabRejected(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	f := seedLibraryFixture(t, ctx, pool)
	svc := newTestService(pool)

	var otherOrgID, otherUserID, otherLabID string
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO organizations (slug, name) VALUES ('other-lab-org', 'Other Lab Org') RETURNING id`,
	).Scan(&otherOrgID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('other@`+testdomain.Domain+`', 'Other') RETURNING id`,
	).Scan(&otherUserID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO lab_definitions (org_id, title, lab_type, environment, is_published, created_by, library_visibility, scope)
		 VALUES ($1,'Private Lab','terminal','mindforge/lab-terminal:1',true,$2,'org','standalone') RETURNING id`,
		otherOrgID, otherUserID,
	).Scan(&otherLabID))

	_, err := svc.Attach(ctx, f.orgID, f.userID, AttachReq{
		SectionID: f.sectionID, Kind: KindLab, ItemID: otherLabID,
	})
	require.ErrorIs(t, err, ErrNotFound)
}

func TestAttach_RejectsLabImageTheOrgDisallows(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	f := seedLibraryFixture(t, ctx, pool)
	svc := newTestService(pool)
	svc.images = allowImages{denied: []string{"mindforge/lab-terminal:1"}}

	_, err := svc.Attach(ctx, f.orgID, f.userID, AttachReq{SectionID: f.sectionID, Kind: KindLab, ItemID: f.labID})
	require.ErrorIs(t, err, labs.ErrImageNotAllowed)
}
