package paths

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// testNotifications builds a notifications service whose email.send job is registered, since reminders and invites
// can also email.
func testNotifications(pool *pgxpool.Pool) *notifications.Service {
	reg := jobs.NewRegistry()
	reg.Register("email.send", noopJob{})
	return notifications.NewService(pool, reg)
}

func TestNextStatus(t *testing.T) {
	cases := []struct {
		status, action, role, want string
	}{
		{buddyPending, actionAccept, roleInvitee, buddyAccepted},
		{buddyPending, actionDecline, roleInvitee, buddyDeclined},
		{buddyPending, actionCancel, roleInviter, buddyCancelled},
		{buddyDeclined, actionCancel, roleInviter, buddyCancelled},
		{buddyAccepted, actionRevoke, roleInviter, buddyRevoked},
		{buddyAccepted, actionRevoke, roleInvitee, buddyRevoked},
		{buddyPending, actionAccept, roleInviter, ""}, // inviter cannot accept their own invite
		{buddyPending, actionRevoke, roleInviter, ""},
		{buddyAccepted, actionAccept, roleInvitee, ""},
		{buddyRevoked, actionAccept, roleInvitee, ""},
		{buddyCancelled, actionCancel, roleInviter, ""},
	}
	for _, c := range cases {
		got, ok := nextStatus(c.status, c.action, c.role)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("nextStatus(%s,%s,%s) = %q,%v want %q", c.status, c.action, c.role, got, ok, c.want)
		}
	}
}

// A link invite is single-use; once accepted the buddy sees progress, notes only after the owner opts in, and a
// revoke ends all access. A stranger with no accepted pair reads nothing.
func TestBuddyLinkConsentAndRevoke(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	buddies := NewBuddies(pool, testNotifications(pool))
	ctx := context.Background()
	alice := seedRoadmapUser(t, ctx, repo, "buddy-alice")
	bob := seedRoadmapUser(t, ctx, repo, "buddy-bob")
	eve := seedRoadmapUser(t, ctx, repo, "buddy-eve")
	var org string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('buddy-org', 'Buddy Org') RETURNING id`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{alice, bob, eve} {
		if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id) VALUES ($1, $2)`, org, u); err != nil {
			t.Fatal(err)
		}
	}
	p := newList(t, ctx, repo, alice, "buddy-list")
	off := 0
	it, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "one", DayOffset: &off})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SetStartedOn(ctx, alice, p.ID, time.Now().UTC().Format(time.DateOnly)); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at, notes)
		VALUES ($1, $2, 'done', now(), '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"private thought"}]}]}')`,
		alice, it.TopicTag); err != nil {
		t.Fatal(err)
	}

	inv, err := buddies.Invite(ctx, org, alice, p.ID, "")
	if err != nil || inv.Token == "" {
		t.Fatalf("link invite: %v %+v", err, inv)
	}
	if got, err := buddies.Progress(ctx, bob, p.ID, time.Now()); err != nil || len(got) != 0 {
		t.Fatalf("progress before accept: %v %v", got, err)
	}
	if _, err := buddies.AcceptToken(ctx, alice, inv.Token); !errors.Is(err, ErrBuddyInvite) {
		t.Fatalf("inviter redeemed own link: %v", err)
	}
	state, err := buddies.AcceptToken(ctx, bob, inv.Token)
	if err != nil || state.Status != buddyAccepted {
		t.Fatalf("accept: %v %+v", err, state)
	}
	if _, err := buddies.AcceptToken(ctx, eve, inv.Token); !errors.Is(err, ErrBuddyInvite) {
		t.Fatalf("link reused: %v", err)
	}

	got, err := buddies.Progress(ctx, bob, p.ID, time.Now())
	if err != nil || len(got) != 1 || got[0].Done != 1 || got[0].TodayDone != 1 {
		t.Fatalf("progress: %v %+v", err, got)
	}
	if len(got[0].Notes) != 0 {
		t.Fatalf("notes leaked without consent: %+v", got[0].Notes)
	}
	yes := true
	if _, err := buddies.Respond(ctx, alice, p.ID, state.ID, PatchBuddyRequest{SharesNotes: &yes}); err != nil {
		t.Fatal(err)
	}
	got, err = buddies.Progress(ctx, bob, p.ID, time.Now())
	if len(got) != 1 || len(got[0].Notes) != 1 || got[0].Notes[0].Notes != "private thought" {
		t.Fatalf("shared notes: %v %+v", err, got)
	}
	if other, _ := buddies.Progress(ctx, eve, p.ID, time.Now()); len(other) != 0 {
		t.Fatalf("stranger read progress: %+v", other)
	}

	revoke := actionRevoke
	if _, err := buddies.Respond(ctx, bob, p.ID, state.ID, PatchBuddyRequest{Action: &revoke}); err != nil {
		t.Fatal(err)
	}
	if got, _ := buddies.Progress(ctx, bob, p.ID, time.Now()); len(got) != 0 {
		t.Fatalf("progress after revoke: %+v", got)
	}
	accept := actionAccept
	if _, err := buddies.Respond(ctx, bob, p.ID, state.ID, PatchBuddyRequest{Action: &accept}); !errors.Is(err, ErrBuddyTransition) {
		t.Fatalf("accept after revoke: %v", err)
	}
}

// Inviting the same member twice never creates a second live pair, and never reveals whether the email matched.
func TestBuddyInviteDuplicateIsNeutral(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	buddies := NewBuddies(pool, testNotifications(pool))
	ctx := context.Background()
	alice := seedRoadmapUser(t, ctx, repo, "dup-alice")
	bob := seedRoadmapUser(t, ctx, repo, "dup-bob")
	var org string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('dup-org', 'Dup Org') RETURNING id`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{alice, bob} {
		if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id) VALUES ($1, $2)`, org, u); err != nil {
			t.Fatal(err)
		}
	}
	p := newList(t, ctx, repo, alice, "dup-list")
	for i := 0; i < 2; i++ {
		if r, err := buddies.Invite(ctx, org, alice, p.ID, "dup-bob@"+testdomain.Domain); err != nil || r.Status != statusSent {
			t.Fatalf("invite %d: %v %+v", i, err, r)
		}
	}
	var live int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM path_buddies WHERE path_id = $1 AND invitee_id = $2 AND status IN ('pending','accepted')`, p.ID, bob).Scan(&live); err != nil || live != 1 {
		t.Fatalf("live pairs = %d, %v", live, err)
	}
	if r, err := buddies.Invite(ctx, org, alice, p.ID, "nobody@"+testdomain.Domain); err != nil || r.Status != statusSent {
		t.Fatalf("unknown email must look identical: %v %+v", err, r)
	}
}
