package courses

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestCheckModuleAccess_Sequential(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	svc := NewService(repo, nil, nil, nil, nil)

	orgID, _, courseID := seedCourseFixture(t, ctx, pool)
	var learnerID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('learner@`+testdomain.Domain+`', 'Learner') RETURNING id`,
	).Scan(&learnerID); err != nil {
		t.Fatalf("seed learner: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, learnerID, courseID); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	section, err := repo.CreateSection(ctx, CourseSection{CourseID: courseID, Title: "Day 1"})
	if err != nil {
		t.Fatalf("CreateSection: %v", err)
	}
	var mods [2]CourseModule
	for i := range mods {
		mods[i], err = repo.CreateModule(ctx, CourseModule{CourseID: courseID, SectionID: section.ID, Title: "m", Type: ModuleTypeNotes})
		if err != nil {
			t.Fatalf("CreateModule: %v", err)
		}
	}

	// Flag off: nothing locked.
	if _, err := svc.CheckModuleAccess(ctx, orgID, learnerID, mods[1].ID); err != nil {
		t.Fatalf("flag off: %v", err)
	}

	if _, err := pool.Exec(ctx, `UPDATE courses SET enforce_sequential = true WHERE id = $1`, courseID); err != nil {
		t.Fatalf("enable flag: %v", err)
	}
	var locked ModuleLockedError
	if _, err := svc.CheckModuleAccess(ctx, orgID, learnerID, mods[1].ID); !errors.As(err, &locked) || locked.BlockingModuleID != mods[0].ID {
		t.Fatalf("want locked by %s, got %v", mods[0].ID, err)
	}
	if _, err := svc.CheckModuleAccess(ctx, orgID, learnerID, mods[0].ID); err != nil {
		t.Fatalf("first module must be open: %v", err)
	}

	tree, err := svc.GetCourseTree(ctx, orgID, learnerID, courseID)
	if err != nil {
		t.Fatalf("GetCourseTree: %v", err)
	}
	var got []CourseModule
	for _, s := range tree.Sections {
		got = append(got, s.Modules...)
	}
	if len(got) < 2 || got[0].Locked || !got[1].Locked {
		t.Fatalf("tree lock flags wrong: %+v", got)
	}

	if _, _, err := svc.CompleteModule(ctx, learnerID, orgID, mods[0].ID, courseID); err != nil {
		t.Fatalf("CompleteModule: %v", err)
	}
	if _, err := svc.CheckModuleAccess(ctx, orgID, learnerID, mods[1].ID); err != nil {
		t.Fatalf("after completion: %v", err)
	}
}
