package impersonation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestViewAsSessions(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	store := NewStore(pool, privacy.DeletionReason)

	seed := func(name, role, reason string) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, platform_role, status_reason) VALUES ($1, $2, $3, NULLIF($4, '')) RETURNING id`,
			fmt.Sprintf("%s@%s", name, testdomain.Domain), name, role, reason).Scan(&id); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		return id
	}
	owner := seed("va-owner", "super_admin", "")
	staff := seed("va-staff", "platform_admin", "")
	otherOwner := seed("va-owner2", "super_admin", "")
	learner := seed("va-learner", "user", "")
	erased := seed("va-erased", "user", privacy.DeletionReason)

	// Refused targets write nothing.
	for name, tc := range map[string]struct {
		target, reason string
		want           error
	}{
		"staff":        {staff, "ticket 1", ErrStaffTarget},
		"super_admin":  {otherOwner, "ticket 1", ErrStaffTarget},
		"self":         {owner, "ticket 1", ErrSelf},
		"erased":       {erased, "ticket 1", ErrErased},
		"missing":      {"00000000-0000-0000-0000-00000000dead", "ticket 1", ErrNotFound},
		"blank reason": {learner, "   ", ErrReason},
	} {
		if _, err := store.Start(ctx, owner, tc.target, tc.reason); !errors.Is(err, tc.want) {
			t.Errorf("%s: err=%v, want %v", name, err, tc.want)
		}
	}
	if rows := auditassert.Rows(t, pool, owner); len(rows) != 0 {
		t.Fatalf("refused starts wrote audit rows: %v", rows)
	}

	sess, err := store.Start(ctx, owner, learner, "  ticket 42: cannot open activity ")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if sess.Reason != "ticket 42: cannot open activity" {
		t.Errorf("reason not trimmed: %q", sess.Reason)
	}
	if got := sess.ExpiresAt.Sub(sess.StartedAt); got < TTL-time.Second || got > TTL+time.Second {
		t.Errorf("session length %v, want %v", got, TTL)
	}
	if a, err := store.Lookup(ctx, owner, sess.ID, ""); err != nil || a == nil || a.TargetID != learner {
		t.Fatalf("lookup live session: %+v err=%v", a, err)
	}
	// Another staff member's cookie value is useless.
	if a, _ := store.Lookup(ctx, otherOwner, sess.ID, ""); a != nil {
		t.Error("session resolved for an actor who does not own it")
	}

	// The viewed user sees it, with the reason.
	if list, err := store.ListForUser(ctx, learner); err != nil || len(list) != 1 || !list[0].Open || list[0].Reason != sess.Reason {
		t.Errorf("history: %+v err=%v", list, err)
	}

	// Ending twice: the second finds nothing.
	if err := store.End(ctx, owner, sess.ID); err != nil {
		t.Fatalf("end: %v", err)
	}
	if err := store.End(ctx, owner, sess.ID); !errors.Is(err, ErrNoSession) {
		t.Errorf("second end: %v, want ErrNoSession", err)
	}
	if a, _ := store.Lookup(ctx, owner, sess.ID, ""); a != nil {
		t.Error("ended session still resolves")
	}

	// A session whose time ran out stops resolving and is audited as expired.
	s2, err := store.Start(ctx, owner, learner, "second look")
	if err != nil {
		t.Fatalf("start 2: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE impersonation_sessions SET started_at = now() - interval '2 hours', expires_at = now() - interval '90 minutes' WHERE id = $1`, s2.ID); err != nil {
		t.Fatal(err)
	}
	if a, _ := store.Lookup(ctx, owner, s2.ID, ""); a != nil {
		t.Error("expired session still resolves")
	}
	if err := store.End(ctx, owner, s2.ID); err != nil {
		t.Fatalf("end expired: %v", err)
	}

	want := []string{
		"user.view_as_started user:" + learner,
		"user.view_as_ended user:" + learner,
		"user.view_as_started user:" + learner,
		"user.view_as_expired user:" + learner,
	}
	if got := auditassert.Rows(t, pool, owner); !slices.Equal(got, want) {
		t.Errorf("audit rows:\n got %v\nwant %v", got, want)
	}

	// Starting a new view closes the one still open.
	s3, _ := store.Start(ctx, owner, learner, "third")
	if _, err := store.Start(ctx, owner, learner, "fourth"); err != nil {
		t.Fatalf("start 4: %v", err)
	}
	if a, _ := store.Lookup(ctx, owner, s3.ID, ""); a != nil {
		t.Error("previous session left open by a new start")
	}
}
