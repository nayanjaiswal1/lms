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
		{buddyPending, actionAccept, roleInviter, buddyAccepted},
		{buddyPending, actionDecline, roleInviter, buddyDeclined},
		{buddyPending, actionCancel, roleInvitee, buddyCancelled},
		{buddyPending, actionAccept, roleInvitee, ""}, // only the link owner answers a request
		{buddyAccepted, actionRevoke, roleInviter, buddyRevoked},
		{buddyAccepted, actionRevoke, roleInvitee, buddyRevoked},
		{buddyPending, actionCancel, roleInviter, ""}, // the owner declines, the requester withdraws
		{buddyPending, actionRevoke, roleInviter, ""},
		{buddyRevoked, actionRevoke, roleInvitee, ""},
		{buddyCancelled, actionCancel, roleInvitee, ""},
	}
	for _, c := range cases {
		got, ok := nextStatus(c.status, c.action, c.role)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("nextStatus(%s,%s,%s) = %q,%v want %q", c.status, c.action, c.role, got, ok, c.want)
		}
	}
}

// The join link is reusable and only sends a request: nothing is readable until the owner accepts, notes only after
// opting in, a decline or revoke ends access, and switching the link off stops new requests. A stranger reads nothing.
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
	if _, err := pool.Exec(ctx, `INSERT INTO path_item_acks (user_id, path_id, topic_tag) VALUES ($1, $2, $3)`, alice, p.ID, it.TopicTag); err != nil {
		t.Fatal(err)
	}

	link, err := buddies.SetLink(ctx, org, alice, p.ID, true)
	if err != nil || link.Token == "" {
		t.Fatalf("enable link: %v %+v", err, link)
	}
	if again, err := buddies.SetLink(ctx, org, alice, p.ID, true); err != nil || again.Token != link.Token {
		t.Fatalf("link changed on second enable: %v %+v", err, again)
	}
	if _, err := buddies.Join(ctx, alice, link.Token); !errors.Is(err, ErrBuddyInvite) {
		t.Fatalf("owner joined own link: %v", err)
	}
	state, err := buddies.Join(ctx, bob, link.Token)
	if err != nil || state.Status != buddyPending {
		t.Fatalf("join request: %v %+v", err, state)
	}
	if got, err := buddies.Progress(ctx, bob, p.ID, time.Now()); err != nil || len(got) != 0 {
		t.Fatalf("progress before accept: %v %v", got, err)
	}
	accept := actionAccept
	if _, err := buddies.Respond(ctx, bob, p.ID, state.ID, PatchBuddyRequest{Action: &accept}); !errors.Is(err, ErrBuddyTransition) {
		t.Fatalf("requester accepted own request: %v", err)
	}
	if state, err = buddies.Respond(ctx, alice, p.ID, state.ID, PatchBuddyRequest{Action: &accept}); err != nil || state.Status != buddyAccepted {
		t.Fatalf("accept: %v %+v", err, state)
	}
	var tracked bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_paths WHERE user_id = $1 AND path_id = $2)`, bob, p.ID).Scan(&tracked); err != nil || !tracked {
		t.Fatalf("accepted buddy not tracking the path: %v %v", tracked, err)
	}
	eveReq, err := buddies.Join(ctx, eve, link.Token)
	if err != nil {
		t.Fatalf("link not reusable: %v", err)
	}
	decline := actionDecline
	if _, err := buddies.Respond(ctx, alice, p.ID, eveReq.ID, PatchBuddyRequest{Action: &decline}); err != nil {
		t.Fatal(err)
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
	if _, err := buddies.SetLink(ctx, org, alice, p.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := buddies.Join(ctx, eve, link.Token); !errors.Is(err, ErrBuddyInvite) {
		t.Fatalf("join through a switched-off link: %v", err)
	}
}
