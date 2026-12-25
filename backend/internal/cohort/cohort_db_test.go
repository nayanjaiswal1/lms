package cohort

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestCohortFlow(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	id := func(sql string, args ...any) string {
		t.Helper()
		var v string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
			t.Fatalf("seed %q: %v", sql, err)
		}
		return v
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	org := id(`INSERT INTO organizations (slug, name) VALUES ('cohort', 'C') RETURNING id`)
	user := func(name string) string {
		u := id(`INSERT INTO users (email, name) VALUES ($1 || '@`+testdomain.Domain+`', $1) RETURNING id`, name)
		id(`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner') RETURNING user_id`, org, u)
		return u
	}
	mentor, amy, bob, cat := user("mentor"), user("amy"), user("bob"), user("cat")
	group := id(`INSERT INTO groups (org_id, name, slug, created_by, max_members) VALUES ($1, 'G', 'g', $2, 2) RETURNING id`, org, mentor)
	for _, u := range []string{amy, bob} {
		id(`INSERT INTO group_members (group_id, user_id, role, added_at) VALUES ($1, $2, 'student', now() - interval '30 days') RETURNING user_id`, group, u)
	}
	id(`INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'mentor') RETURNING user_id`, group, mentor)
	svc := NewService(pool, notifications.NewService(pool, emailJobs(), notifications.Delivery{}))

	in := HomeworkInput{Title: "Essay", Kind: KindProject, MaxPoints: 10, DueAt: time.Now().Add(time.Hour), LatePenaltyPercent: 20, AllowLate: true, PeerReviewRequired: true, MinPeerReviews: 2}
	hw, err := svc.SaveHomework(ctx, org, group, mentor, "", in)
	must(err)
	must(svc.Submit(ctx, group, hw, amy, "answer", ""))
	if err := svc.Submit(ctx, group, hw, cat, "answer", ""); !errors.Is(err, ErrNotStudent) {
		t.Fatalf("an outsider submitted: %v", err)
	}
	if _, err := svc.AllocateReviews(ctx, group, hw); !errors.Is(err, ErrStillOpen) {
		t.Fatalf("allocated before the due date: %v", err)
	}
	svc.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	must(svc.Submit(ctx, group, hw, bob, "late answer", ""))
	for want := 2; want >= 0; want -= 2 {
		res, err := svc.AllocateReviews(ctx, group, hw)
		if err != nil || res.Added != want || res.Short != 2 {
			t.Fatalf("allocate = %+v, %v, want %d added", res, err, want)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE peer_reviews SET reviewer_id = author_id`); err == nil {
		t.Fatal("the database allowed a self review")
	}
	d, err := svc.Detail(ctx, group, hw, amy, false)
	must(err)
	if len(d.ToReview) != 1 || d.ToReview[0].Body != "late answer" {
		t.Fatalf("amy reviews %+v", d.ToReview)
	}
	if err := svc.Review(ctx, group, hw, d.ToReview[0].ID, bob, 5, "mine"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a review was written by someone else: %v", err)
	}
	must(svc.Review(ctx, group, hw, d.ToReview[0].ID, amy, 4, "good"))

	subs, err := svc.Submissions(ctx, group, hw)
	must(err)
	for _, sub := range subs {
		for range 2 {
			must(svc.Grade(ctx, org, group, hw, sub.ID, mentor, 10, ""))
		}
	}
	if err := svc.Submit(ctx, group, hw, amy, "again", ""); !errors.Is(err, ErrGraded) {
		t.Fatalf("changed graded work: %v", err)
	}

	session := id(`INSERT INTO mentor_sessions (org_id, mentor_id, group_id, title, starts_at, ends_at, booked_by)
		VALUES ($1, $2, $3, 'Week 1', now() - interval '10 minutes', now() + interval '50 minutes', $2) RETURNING id`, org, mentor, group)
	svc.now = time.Now
	must(svc.CheckIn(ctx, group, session, amy, false))
	if err := svc.CheckIn(ctx, group, session, mentor, false); !errors.Is(err, ErrNotStudent) {
		t.Fatalf("a mentor checked in: %v", err)
	}
	must(svc.MarkAttendance(ctx, org, group, session, mentor, []Mark{{UserID: bob, Status: ptr(StatusExcused)}}))
	svc.now = func() time.Time { return time.Now().Add(2 * time.Hour) }

	grades, err := svc.Grades(ctx, group, "")
	must(err)
	if len(grades) != 2 || *grades[0].Projects != 100 || *grades[1].Projects != 80 || *grades[0].Attendance != 100 || grades[1].Attendance != nil {
		t.Fatalf("grades = %+v", grades)
	}
	if *grades[1].Final != 80 || !*grades[1].Passed {
		t.Fatalf("bob = %v", *grades[1].Final)
	}

	must(svc.AddItem(ctx, org, session, mentor, amy, "Read chapter 2", "2020-01-01"))
	var bad FieldError
	if err := svc.AddItem(ctx, org, session, mentor, cat, "x", ""); !errors.As(err, &bad) {
		t.Fatalf("an outsider owns an item: %v", err)
	}
	next := id(`INSERT INTO mentor_sessions (org_id, mentor_id, group_id, title, starts_at, ends_at, booked_by)
		VALUES ($1, $2, $3, 'Week 2', now() + interval '7 days', now() + interval '8 days', $2) RETURNING id`, org, mentor, group)
	items, err := svc.SessionItems(ctx, org, next, amy)
	if err != nil || len(items) != 1 || !items[0].Carried || !items[0].Overdue {
		t.Fatalf("carried items = %+v, %v", items, err)
	}
	must(svc.Maintain(ctx))
	must(svc.Maintain(ctx))
	if n := id(`SELECT count(*)::text FROM notifications WHERE user_id = $1 AND title = 'Overdue action item'`, amy); n != "1" {
		t.Fatalf("overdue reminders = %s", n)
	}

	must(svc.SaveForm(ctx, org, group, mentor, AdmissionForm{IsOpen: true, Questions: []FormQuestion{
		{ID: "q", Prompt: "?", Type: questionMCQ, Options: []string{"yes", "no"}, Correct: "yes", Required: true, Points: 1}}}))
	form, err := svc.ApplicantForm(ctx, org, group)
	if err != nil || form.Questions[0].Correct != "" {
		t.Fatalf("the form shows the answer: %+v, %v", form, err)
	}
	motivation := strings.Repeat("motivated ", 6)
	must(svc.Apply(ctx, org, group, cat, motivation, map[string]string{"q": "yes"}))
	if err := svc.Apply(ctx, org, group, cat, motivation, map[string]string{"q": "yes"}); !errors.Is(err, ErrAlreadyApplied) {
		t.Fatalf("applied twice: %v", err)
	}
	apps, total, err := svc.Applications(ctx, group, "", "CAT", 1)
	if err != nil || total != 1 || *apps[0].Score != 100 {
		t.Fatalf("applications = %+v, %v", apps, err)
	}
	must(svc.Decide(ctx, org, group, apps[0].ID, mentor, appAccepted, ""))
	if n := id(`SELECT count(*)::text FROM group_waitlist WHERE group_id = $1 AND user_id = $2`, group, cat); n != "1" {
		t.Fatal("an accepted student must wait when the group is full")
	}
	if err := svc.Decide(ctx, org, group, apps[0].ID, mentor, appRejected, "no"); !errors.Is(err, ErrBadTransition) {
		t.Fatalf("changed a final decision: %v", err)
	}
}

type noopJob struct{}

func (noopJob) Handle(context.Context, jobs.Job) error { return nil }

func emailJobs() *jobs.Registry {
	reg := jobs.NewRegistry()
	reg.Register("email.send", noopJob{})
	return reg
}
