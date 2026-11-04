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
		{buddyPending, actionCancel, roleInviter, buddyCancelled},
		{buddyAccepted, actionRevoke, roleInviter, buddyRevoked},
		{buddyAccepted, actionRevoke, roleInvitee, buddyRevoked},
		{buddyPending, actionCancel, roleInvitee, ""}, // only the inviter cancels
		{buddyPending, actionRevoke, roleInviter, ""},
		{buddyRevoked, actionRevoke, roleInvitee, ""},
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

	inv, err := buddies.Invite(ctx, org, alice, p.ID)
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
	if err != nil || len(got) != 1 || got[0].Done != 1 || got[0].TodayDone != 1 || len(got[0].RecentDone) != 1 || got[0].RecentDone[0].Title != "one" || got[0].NextUp != "" {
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
	cancel := actionCancel
	if _, err := buddies.Respond(ctx, bob, p.ID, state.ID, PatchBuddyRequest{Action: &cancel}); !errors.Is(err, ErrBuddyTransition) {
		t.Fatalf("cancel after revoke: %v", err)
	}
}

// A path takes several buddies: open invites stack (each its own link) up to the cap, then the next one is refused.
func TestBuddyInvitesStackUpToLimit(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	buddies := NewBuddies(pool, testNotifications(pool))
	ctx := context.Background()
	alice := seedRoadmapUser(t, ctx, repo, "cap-alice")
	var org string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('cap-org', 'Cap Org') RETURNING id`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id) VALUES ($1, $2)`, org, alice); err != nil {
		t.Fatal(err)
	}
	p := newList(t, ctx, repo, alice, "cap-list")
	tokens := map[string]bool{}
	for i := 0; i < maxBuddiesPerPath; i++ {
		inv, err := buddies.Invite(ctx, org, alice, p.ID)
		if err != nil || tokens[inv.Token] {
			t.Fatalf("invite %d: %v %+v", i, err, inv)
		}
		tokens[inv.Token] = true
	}
	if _, err := buddies.Invite(ctx, org, alice, p.ID); !errors.Is(err, ErrBuddyLimit) {
		t.Fatalf("invite over the cap: %v", err)
	}
}
