package calendar

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestExternalInvite_AcceptRequiresMatchingVerifiedSession(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var org, owner, invitee, stranger, unverified string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('cal-inv', 'cal-inv') RETURNING id`).Scan(&org); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	seed := func(local string, verified bool) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, email_verified) VALUES ($1, $2, $3) RETURNING id`,
			local+"@"+testdomain.Domain, local, verified).Scan(&id); err != nil {
			t.Fatalf("seed user %s: %v", local, err)
		}
		return id
	}
	owner = seed("cal-owner", true)
	invitee = seed("cal-invitee", true)
	stranger = seed("cal-stranger", true)
	unverified = seed("cal-unverified", false)
	_ = unverified

	var eventID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO calendar_events (org_id, created_by, event_type, title, starts_at) VALUES ($1, $2, 'custom', 'Sync', now()) RETURNING id`,
		org, owner).Scan(&eventID); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO calendar_event_attendees (event_id, user_id, role) VALUES ($1, $2, 'owner')`, eventID, owner); err != nil {
		t.Fatalf("seed owner attendee: %v", err)
	}

	var sentTo, sentToken string
	svc := &Service{repo: repo, sendInvite: func(to, _, token string) error {
		sentTo, sentToken = to, token
		return nil
	}}

	inv, err := svc.InviteExternal(ctx, org, eventID, owner, "cal-invitee@"+testdomain.Domain, AttendeeRoleViewer)
	if err != nil {
		t.Fatalf("InviteExternal: %v", err)
	}
	if sentTo != "cal-invitee@"+testdomain.Domain || !strings.HasPrefix(sentToken, inv.ID+":") {
		t.Fatalf("email not sent to invitee with token: to=%q", sentTo)
	}

	if _, err := svc.AcceptInvite(ctx, stranger, sentToken); !errors.Is(err, ErrForbidden) {
		t.Fatalf("other account accept: err=%v, want ErrForbidden", err)
	}
	if _, err := svc.AcceptInvite(ctx, unverified, sentToken); !errors.Is(err, ErrForbidden) {
		t.Fatalf("unverified account accept: err=%v, want ErrForbidden", err)
	}
	if _, err := svc.AcceptInvite(ctx, invitee, sentToken); err != nil {
		t.Fatalf("invitee accept: %v", err)
	}
	if _, err := svc.AcceptInvite(ctx, invitee, sentToken); !errors.Is(err, ErrInvalid) {
		t.Fatalf("replay accept: err=%v, want ErrInvalid", err)
	}

	var members int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM org_members WHERE user_id = $1`, invitee).Scan(&members); err != nil || members != 0 {
		t.Fatalf("invitee org memberships = %d err=%v, want 0", members, err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM calendar_event_attendees WHERE event_id=$1 AND user_id=$2`, eventID, invitee).Scan(&n); err != nil || n != 1 {
		t.Fatalf("invitee attendee rows = %d err=%v, want 1", n, err)
	}

	// The accepted invitee belongs to no org of the event's, yet sees it from
	// their own org; an account that was never invited does not.
	var otherOrg string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('cal-inv-other', 'cal-inv-other') RETURNING id`).Scan(&otherOrg); err != nil {
		t.Fatalf("seed other org: %v", err)
	}
	if got, _, _, err := svc.GetEvent(ctx, otherOrg, eventID, invitee); err != nil || got.ID != eventID {
		t.Fatalf("invitee GetEvent from own org = %v, %v", got.ID, err)
	}
	if _, _, _, err := svc.GetEvent(ctx, otherOrg, eventID, stranger); !errors.Is(err, ErrNotFound) {
		t.Fatalf("stranger GetEvent: err=%v, want ErrNotFound", err)
	}
	from, to := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	listed, err := svc.ListRange(ctx, otherOrg, invitee, from, to)
	if err != nil || len(listed) != 1 || listed[0].ID != eventID {
		t.Fatalf("invitee ListRange = %+v, %v", listed, err)
	}
	if listed, err := svc.ListRange(ctx, otherOrg, stranger, from, to); err != nil || len(listed) != 0 {
		t.Fatalf("stranger ListRange = %+v, %v", listed, err)
	}
}
