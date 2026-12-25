package sessions

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nayanjaiswal1/kit/secrets"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/meetings"
)

func TestMeetingLinkFollowsTheBooking(t *testing.T) {
	ctx := context.Background()
	f := newBookingFixture(t, false)
	student := f.addMember(t, f.orgID, "student", "learner")
	vault, err := secrets.New(strings.Repeat("ab", 32), "")
	if err != nil {
		t.Fatal(err)
	}
	f.svc.SetMeetings(meetings.NewService(f.repo.pool, vault, &config.Config{ZoomClientID: "z", ZoomClientSecret: "zs"}))
	other := newOrg(t, f.repo, "connected-org")
	connect := func(orgID string) {
		if _, err := f.repo.pool.Exec(ctx,
			`INSERT INTO org_meeting_connections (org_id, provider, access_token_enc, refresh_token_enc, expires_at, is_default)
			 VALUES ($1, 'zoom', 'a', 'r', now(), true)`, orgID); err != nil {
			t.Fatal(err)
		}
	}
	queued := func(id string) (due bool, status string) {
		if err := f.repo.pool.QueryRow(ctx,
			`SELECT link_next_at IS NOT NULL, COALESCE(link_status, '') FROM mentor_sessions WHERE id = $1`, id).Scan(&due, &status); err != nil {
			t.Fatal(err)
		}
		return due, status
	}
	settle := func(id, status string) {
		if _, err := f.repo.pool.Exec(ctx, `UPDATE mentor_sessions SET link_next_at = NULL, link_status = $2 WHERE id = $1`, id, status); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now().Add(48 * time.Hour).Truncate(time.Second)

	connect(other)
	plain, err := f.book(student, start)
	if err != nil {
		t.Fatal(err)
	}
	if due, status := queued(plain.ID); due || status != "" || plain.LinkStatus != nil {
		t.Fatalf("another org's connection was used: %v %q", due, status)
	}
	if _, err := f.svc.Reschedule(ctx, f.orgID, plain.ID, student, start.Add(time.Hour), start.Add(90*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if due, _ := queued(plain.ID); due {
		t.Fatal("a session with manual links was queued")
	}

	connect(f.orgID)
	manual, err := f.svc.Book(ctx, BookRequest{
		OrgID: f.orgID, CallerID: student, MentorID: f.mentorID, StudentID: student, MeetingURL: "https://example.com/room",
		StartsAt: start.Add(3 * time.Hour), EndsAt: start.Add(4 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if due, _ := queued(manual.ID); due {
		t.Fatal("a manual link was replaced")
	}

	auto, err := f.book(student, start.Add(5*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if due, status := queued(auto.ID); !due || status != "pending" || auto.LinkStatus == nil || *auto.LinkStatus != "pending" {
		t.Fatalf("booking = %v %q %v", due, status, auto.LinkStatus)
	}

	settle(auto.ID, "failed")
	if err := f.svc.RetryLink(ctx, f.orgID, auto.ID, student); !errors.Is(err, ErrForbidden) {
		t.Fatalf("student retry: %v", err)
	}
	if err := f.svc.RetryLink(ctx, f.orgID, auto.ID, f.mentorID); err != nil {
		t.Fatal(err)
	}
	if due, status := queued(auto.ID); !due || status != "pending" {
		t.Fatalf("retry = %v %q", due, status)
	}

	settle(auto.ID, "ready")
	if _, err := f.svc.Reschedule(ctx, f.orgID, auto.ID, student, start.Add(7*time.Hour), start.Add(8*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if due, status := queued(auto.ID); !due || status != "ready" {
		t.Fatalf("reschedule = %v %q", due, status)
	}
	settle(auto.ID, "ready")
	if _, err := f.svc.Cancel(ctx, f.orgID, auto.ID, student, ""); err != nil {
		t.Fatal(err)
	}
	if due, _ := queued(auto.ID); !due {
		t.Fatal("cancel did not queue the removal")
	}
}
