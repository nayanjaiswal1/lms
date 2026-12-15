package feedback

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestLessonHelpfulOnlyEnrolledAndOneVote(t *testing.T) {
	pool := testdb.New(t)
	svc := NewService(NewRepo(pool), nil)
	ctx := context.Background()

	var orgID, learner, outsider, courseID, sectionID, moduleID string
	seed := func(dst *string, q string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, q, args...).Scan(dst); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	seed(&orgID, `INSERT INTO organizations (slug, name) VALUES ('fb-helpful', 'H') RETURNING id`)
	seed(&learner, `INSERT INTO users (email, name) VALUES ('fb-learner@`+testdomain.Domain+`', 'L') RETURNING id`)
	seed(&outsider, `INSERT INTO users (email, name) VALUES ('fb-outsider@`+testdomain.Domain+`', 'O') RETURNING id`)
	seed(&courseID, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Course', 'fb-helpful-course') RETURNING id`, orgID, learner)
	seed(&sectionID, `INSERT INTO course_sections (course_id, title) VALUES ($1, 'S') RETURNING id`, courseID)
	seed(&moduleID, `INSERT INTO course_modules (course_id, section_id, title, type) VALUES ($1, $2, 'Intro', 'notes') RETURNING id`, courseID, sectionID)
	if _, err := pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, learner, courseID); err != nil {
		t.Fatalf("enroll: %v", err)
	}

	yes, no := true, false
	vote := SubmitRequest{SubjectType: SubjectTypeModule, SubjectID: moduleID, Kind: KindHelpful, Helpful: &yes}
	if _, err := svc.Submit(ctx, &orgID, outsider, vote); !errors.Is(err, ErrForbidden) {
		t.Fatalf("outsider vote: err=%v, want ErrForbidden", err)
	}
	if _, err := svc.Submit(ctx, &orgID, learner, vote); err != nil {
		t.Fatalf("first vote: %v", err)
	}
	vote.Helpful = &no
	got, err := svc.Submit(ctx, &orgID, learner, vote)
	if err != nil || got.Helpful == nil || *got.Helpful {
		t.Fatalf("changed vote = %+v err=%v, want helpful=false", got, err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM feedback WHERE subject_id = $1`, moduleID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows = %d err=%v, want 1", n, err)
	}
}
