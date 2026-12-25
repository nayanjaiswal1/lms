package discussions

import (
	"context"
	"errors"
	"testing"

	"github.com/nayanjaiswal1/kit/pagination"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestDiscussionRules(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	id := func(sql string, args ...any) string {
		t.Helper()
		var v string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
			t.Fatalf("seed: %v", err)
		}
		return v
	}
	org := id(`INSERT INTO organizations (slug, name) VALUES ('forum', 'F') RETURNING id`)
	user := func(name string) Viewer {
		u := id(`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, name+"@"+testdomain.Domain, name)
		id(`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner') RETURNING user_id`, org, u)
		return Viewer{OrgID: org, UserID: u}
	}
	asker, helper, outsider, mod := user("asker"), user("helper"), user("outsider"), user("mod")
	mod.Moderator = true
	course := id(`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Forum course', 'forum-course') RETURNING id`, org, mod.UserID)
	for _, v := range []Viewer{asker, helper} {
		id(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2) RETURNING id`, v.UserID, course)
	}
	svc := NewService(pool, notifications.NewService(pool, jobs.NewRegistry(), notifications.Delivery{}))
	in := ThreadInput{Title: "How does it work?", Body: "Please explain.", Tags: []string{}}

	if _, err := svc.Create(ctx, outsider, course, in); !errors.Is(err, ErrForbidden) {
		t.Fatalf("a learner who is not enrolled posted: %v", err)
	}
	if _, err := svc.List(ctx, Viewer{OrgID: "00000000-0000-0000-0000-000000000001", UserID: asker.UserID, Moderator: true}, course, ListFilter{}, pagination.Params{Limit: 5}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another org listed threads: %v", err)
	}
	thread, err := svc.Create(ctx, asker, course, in)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := svc.Reply(ctx, helper, thread, "Like this.")
	if err != nil {
		t.Fatal(err)
	}
	count := func(v Viewer) (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id = $1`, v.UserID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if a, h := count(asker), count(helper); a != 1 || h != 0 {
		t.Fatalf("notifications asker=%d helper=%d, want 1 and 0", a, h)
	}

	for range 2 {
		if _, err := svc.Vote(ctx, asker, thread, reply, 1); err != nil {
			t.Fatal(err)
		}
	}
	page, err := svc.Replies(ctx, asker, thread, pagination.Params{Limit: 5})
	if err != nil || len(page.Items) != 1 || page.Items[0].Score != 1 || page.Items[0].MyVote != 1 {
		t.Fatalf("a repeated vote must count once: %+v, %v", page.Items, err)
	}
	if err := svc.Accept(ctx, helper, thread, &reply); !errors.Is(err, ErrForbidden) {
		t.Fatalf("someone other than the asker accepted an answer: %v", err)
	}
	if err := svc.Accept(ctx, asker, thread, &reply); err != nil {
		t.Fatal(err)
	}
	locked := true
	if err := svc.SetFlags(ctx, asker, thread, Flags{Locked: &locked}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("a learner locked a thread: %v", err)
	}
	if err := svc.SetFlags(ctx, mod, thread, Flags{Locked: &locked}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Reply(ctx, helper, thread, "Late."); !errors.Is(err, ErrLocked) {
		t.Fatalf("a locked thread took a reply: %v", err)
	}
	if err := svc.Delete(ctx, asker, thread, reply); !errors.Is(err, ErrForbidden) {
		t.Fatalf("a learner deleted someone else's reply: %v", err)
	}
	if err := svc.Delete(ctx, mod, thread, reply); err != nil {
		t.Fatal(err)
	}
	var audited int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE org_id = $1 AND action IN ('discussion.locked', 'discussion.deleted')`, org).Scan(&audited); err != nil || audited != 2 {
		t.Fatalf("audited = %d, %v, want 2", audited, err)
	}
	got, err := svc.Get(ctx, asker, thread)
	if err != nil || got.AcceptedReplyID != nil || got.Replies != 0 {
		t.Fatalf("after deleting the accepted reply: %+v, %v", got, err)
	}
}
