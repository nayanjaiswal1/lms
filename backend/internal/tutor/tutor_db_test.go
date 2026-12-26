package tutor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/cohort"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/sessions"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestPrivateTeacher(t *testing.T) {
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
	org := id(`INSERT INTO organizations (slug, name, org_type) VALUES ('tutor', 'T', 'tutor') RETURNING id`)
	school := id(`INSERT INTO organizations (slug, name, org_type) VALUES ('school', 'S', 'school') RETURNING id`)
	user := func(name, in, role string) string {
		u := id(`INSERT INTO users (email, name) VALUES ($1 || '@`+testdomain.Domain+`', $1) RETURNING id`, name)
		id(`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, $3) RETURNING user_id`, in, u, role)
		return u
	}
	teacher, amy, bob := user("teacher", org, "owner"), user("amy", org, "learner"), user("bob", org, "learner")
	head := user("head", school, "owner")

	sess := sessions.NewService(sessions.NewRepo(pool), nil, nil, &config.Config{PaymentsCurrency: "INR"})
	svc := NewService(pool, sess)
	if _, err := svc.EnsureClass(ctx, school); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a school got a private class: %v", err)
	}
	class, err := svc.EnsureClass(ctx, org)
	must(err)
	if again, err := svc.EnsureClass(ctx, org); err != nil || again != class {
		t.Fatalf("second call = %s, %v", again, err)
	}
	for who, want := range map[string]bool{teacher: true, amy: false} {
		if got, err := sess.Repo().IsMentorInOrg(ctx, org, who); err != nil || got != want {
			t.Fatalf("hosts classes = %v, %v, want %v", got, err, want)
		}
	}
	if got, err := sess.Repo().IsMentorInOrg(ctx, school, head); err != nil || got {
		t.Fatalf("a school owner hosts classes: %v, %v", got, err)
	}

	hw := cohort.NewService(pool, notifications.NewService(pool, jobs.NewRegistry(), notifications.Delivery{}))
	in := cohort.HomeworkInput{Title: "Speak", Kind: cohort.KindAssignment, MaxPoints: 10, DueAt: time.Now().Add(time.Hour), MinPeerReviews: 1, StudentIDs: []string{amy}}
	onlyAmy, err := hw.SaveHomework(ctx, org, class, teacher, "", in)
	must(err)
	if err := hw.Submit(ctx, class, onlyAmy, bob, "me too", ""); !errors.Is(err, cohort.ErrNotStudent) {
		t.Fatalf("bob answered amy's homework: %v", err)
	}
	if _, err := hw.Detail(ctx, class, onlyAmy, bob, false); !errors.Is(err, cohort.ErrNotFound) {
		t.Fatalf("bob read amy's homework: %v", err)
	}
	must(hw.MarkOpened(ctx, onlyAmy, amy))
	must(hw.Submit(ctx, class, onlyAmy, amy, "done", ""))
	var bad cohort.FieldError
	in.StudentIDs = []string{head}
	if _, err := hw.SaveHomework(ctx, org, class, teacher, "", in); !errors.As(err, &bad) {
		t.Fatalf("homework for an outsider: %v", err)
	}
	in.StudentIDs, in.Kind = nil, cohort.KindMaterial
	link, err := hw.SaveHomework(ctx, org, class, teacher, "", in)
	must(err)
	if err := hw.Submit(ctx, class, link, bob, "x", ""); !errors.Is(err, cohort.ErrNotStudent) {
		t.Fatalf("handed in work for a shared link: %v", err)
	}
	if seen, err := hw.ListHomework(ctx, class, bob, false); err != nil || len(seen) != 1 || seen[0].ID != link {
		t.Fatalf("bob sees %+v, %v", seen, err)
	}
	if n := id(`SELECT count(*)::text FROM notifications WHERE user_id = $1`, bob); n != "1" {
		t.Fatalf("bob got %s messages, want only the shared link", n)
	}

	var class1 string
	for status, ago := range map[string]string{"completed": "3 days", "scheduled": "2 days", "cancelled": "1 day", "no_show": "4 days"} {
		class1 = id(`INSERT INTO mentor_sessions (org_id, mentor_id, student_id, title, starts_at, ends_at, booked_by, status)
		    VALUES ($1, $2, $3, 'Class', now() - $4::interval, now() - $4::interval + interval '1 hour', $2, $5) RETURNING id`, org, teacher, amy, ago, status)
	}

	for _, who := range []string{teacher, amy} {
		if d, err := sess.GetDetail(ctx, org, class1, who); err != nil || d.Notes != nil {
			t.Fatalf("a class without notes = %+v, %v", d.Notes, err)
		}
	}

	balance, err := sess.RecordPayment(ctx, org, amy, 8, 400000, "UPI", teacher)
	if err != nil || balance != 8 {
		t.Fatalf("payment = %d, %v", balance, err)
	}
	for name, try := range map[string][2]int{"no classes": {0, 100}, "no money": {1, 0}, "mixed": {1, -100}, "more than paid": {-1, -400001}, "more than left": {-9, -100}} {
		if _, err := sess.RecordPayment(ctx, org, amy, try[0], try[1], "", teacher); !errors.Is(err, sessions.ErrInvalid) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := sess.RecordPayment(ctx, org, head, 1, 100, "", teacher); !errors.Is(err, sessions.ErrInvalid) {
		t.Fatalf("payment for an outsider: %v", err)
	}

	students, total, err := svc.Students(ctx, org, "", 1)
	must(err)
	if total != 2 || len(students) != 2 {
		t.Fatalf("students = %+v", students)
	}
	a := students[0]
	if a.ClassesDone != 2 || a.ClassesMissed != 1 || a.Credits != 8 || a.HomeworkGiven != 1 || a.HomeworkDone != 1 || a.HomeworkToCheck != 1 || a.NextClassAt != nil {
		t.Fatalf("amy = %+v", a)
	}
	if b := students[1]; b.HomeworkGiven != 0 || b.ClassesDone != 0 {
		t.Fatalf("bob = %+v", b)
	}
	d, err := svc.Student(ctx, org, amy)
	if err != nil || len(d.Classes) != 4 || len(d.Homework) != 2 || len(d.Ledger) != 1 || *d.Ledger[0].AmountCents != 400000 {
		t.Fatalf("amy's page = %+v, %v", d, err)
	}
	if _, err := svc.Student(ctx, org, head); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another organization's person: %v", err)
	}

	id(`UPDATE org_members SET status = 'removed' WHERE org_id = $1 AND user_id = $2 RETURNING user_id`, org, bob)
	_, err = svc.EnsureClass(ctx, org)
	must(err)
	if n := id(`SELECT count(*)::text FROM group_members WHERE group_id = $1`, class); n != "1" {
		t.Fatalf("class still has %s members", n)
	}
}
