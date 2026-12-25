package meetings

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/secrets"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type fixture struct {
	t                      *testing.T
	pool                   *pgxpool.Pool
	svc                    *Service
	cloud                  *fakeCloud
	orgID, mentor, student string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, pool: testdb.New(t), cloud: newFakeCloud(t)}
	vault, err := secrets.New(strings.Repeat("ab", 32), "")
	if err != nil {
		t.Fatal(err)
	}
	f.svc = NewService(f.pool, vault, &config.Config{
		FrontendURL: "https://app.example", GoogleMeetClientID: "g", GoogleMeetClientSecret: "gs", ZoomClientID: "z", ZoomClientSecret: "zs",
	})
	for i := range f.svc.providers {
		p := &f.svc.providers[i]
		p.oauth.Endpoint.TokenURL = f.cloud.srv.URL + "/token"
		if p.name == ProviderGoogle {
			p.api = googleMeet{base: f.cloud.srv.URL}
		} else {
			p.api = zoom{base: f.cloud.srv.URL}
		}
	}
	f.orgID = f.scan(`INSERT INTO organizations (slug, name) VALUES ('meet-org', 'Meet') RETURNING id::text`)
	f.mentor = f.scan(`INSERT INTO users (email, name) VALUES ('mentor@` + testdomain.Domain + `', 'M') RETURNING id::text`)
	f.student = f.scan(`INSERT INTO users (email, name) VALUES ('student@` + testdomain.Domain + `', 'S') RETURNING id::text`)
	return f
}

func (f *fixture) scan(sql string, args ...any) string {
	f.t.Helper()
	var v string
	if err := f.pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		f.t.Fatalf("%s: %v", sql, err)
	}
	return v
}

func (f *fixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		f.t.Fatalf("%s: %v", sql, err)
	}
}

func (f *fixture) connect(name string) {
	f.t.Helper()
	ctx := context.Background()
	target, err := f.svc.StartConnect(ctx, f.orgID, f.mentor, name)
	if err != nil {
		f.t.Fatal(err)
	}
	u, err := url.Parse(target)
	if err != nil || u.Query().Get("redirect_uri") != "https://app.example/api/meetings/callback" || u.Query().Get("code_challenge") == "" {
		f.t.Fatalf("authorize url = %s, %v", target, err)
	}
	state := u.Query().Get("state")
	if err := f.svc.CompleteConnect(ctx, f.student, state, "code"); !errors.Is(err, ErrStateInvalid) {
		f.t.Fatalf("someone else finished the connection: %v", err)
	}
	if err := f.svc.CompleteConnect(ctx, f.mentor, state, "code"); err != nil {
		f.t.Fatal(err)
	}
	if err := f.svc.CompleteConnect(ctx, f.mentor, state, "code"); !errors.Is(err, ErrStateInvalid) {
		f.t.Fatalf("state worked twice: %v", err)
	}
}

func (f *fixture) book(startsIn time.Duration) string {
	f.t.Helper()
	start := time.Now().Add(startsIn).Truncate(time.Second)
	id := f.scan(`INSERT INTO mentor_sessions (org_id, mentor_id, student_id, title, starts_at, ends_at, booked_by)
		VALUES ($1, $2, $3, 'Review', $4, $5, $3) RETURNING id::text`, f.orgID, f.mentor, f.student, start, start.Add(30*time.Minute))
	f.exec(`INSERT INTO calendar_events (org_id, created_by, event_type, title, starts_at, ends_at, entity_type, entity_id)
		VALUES ($1, $2, 'mentor_session', 'Review', $3, $4, 'mentor_session', $5)`, f.orgID, f.mentor, start, start.Add(30*time.Minute), id)
	if err := pgx.BeginFunc(context.Background(), f.pool, func(tx pgx.Tx) error {
		_, err := f.svc.RequestLinkTx(context.Background(), tx, f.orgID, id)
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
	return id
}

func (f *fixture) run() {
	f.t.Helper()
	if err := NewSyncer(f.svc).Handle(context.Background(), jobs.Job{}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) due() {
	f.exec(`UPDATE mentor_sessions SET link_next_at = now() WHERE link_next_at IS NOT NULL`)
}

func (f *fixture) link(id string) string {
	return f.scan(`SELECT COALESCE(link_status, 'none') || '|' || COALESCE(meeting_url, '') FROM mentor_sessions WHERE id = $1`, id)
}

func TestBookingWithoutAConnectionKeepsManualLinks(t *testing.T) {
	f := newFixture(t)
	if got := f.link(f.book(time.Hour)); got != "none|" {
		t.Fatalf("link = %s", got)
	}
}

func TestLinkIsCreatedMovedAndRemoved(t *testing.T) {
	for _, name := range []string{ProviderGoogle, ProviderZoom} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.connect(name)
			if raw := f.scan(`SELECT encode(access_token_enc, 'escape') || encode(refresh_token_enc, 'escape') FROM org_meeting_connections`); strings.Contains(raw, "access-") || strings.Contains(raw, "refresh-") {
				t.Fatal("tokens are stored in clear text")
			}

			id := f.book(48 * time.Hour)
			f.cloud.status = http.StatusServiceUnavailable
			f.run()
			if got := f.link(id); got != "pending|" {
				t.Fatalf("after an outage: %s", got)
			}
			f.cloud.status = 0
			f.due()
			f.run()
			got := f.link(id)
			if !strings.HasPrefix(got, "ready|https://") {
				t.Fatalf("after recovery: %s", got)
			}
			if cal := f.scan(`SELECT meeting_url FROM calendar_events WHERE entity_id = $1`, id); "ready|"+cal != got {
				t.Fatalf("calendar link = %s", cal)
			}

			f.exec(`UPDATE mentor_sessions SET starts_at = starts_at + interval '1 day', ends_at = ends_at + interval '1 day', link_next_at = now() WHERE id = $1`, id)
			f.run()
			if f.link(id) != got || f.cloud.inserts != 1 || f.cloud.patches != 1 {
				t.Fatalf("after reschedule: %s, %d rooms, %d patches", f.link(id), f.cloud.inserts, f.cloud.patches)
			}

			f.exec(`UPDATE mentor_sessions SET status = 'cancelled', link_next_at = now() WHERE id = $1`, id)
			f.run()
			f.exec(`UPDATE mentor_sessions SET link_next_at = now() WHERE id = $1`, id)
			f.run()
			if left := f.scan(`SELECT count(*)::text FROM mentor_sessions WHERE link_next_at IS NOT NULL OR link_status = 'failed'`); left != "0" {
				t.Fatal("removing twice did not settle")
			}
		})
	}
}

func TestTokensRefreshAndAnExpiredConnectionRecovers(t *testing.T) {
	f := newFixture(t)
	f.connect(ProviderZoom)
	f.exec(`UPDATE org_meeting_connections SET expires_at = now()`)
	first := f.book(24 * time.Hour)
	f.run()
	if got := f.link(first); !strings.HasPrefix(got, "ready|") || f.cloud.refreshes != 2 {
		t.Fatalf("link = %s after %d token calls", got, f.cloud.refreshes)
	}

	f.cloud.token = "revoked-by-provider"
	second := f.book(48 * time.Hour)
	f.run()
	if got := f.link(second); got != "pending|" {
		t.Fatalf("a refused token: %s", got)
	}
	f.cloud.refuse = true
	f.due()
	f.run()
	if got := f.link(second); got != "failed|" {
		t.Fatalf("a revoked connection: %s", got)
	}
	items, err := f.svc.Connections(context.Background(), f.orgID)
	if err != nil || len(items) != 2 || !items[1].Expired || !items[1].IsDefault || items[0].Connected {
		t.Fatalf("connections = %+v, %v", items, err)
	}

	f.cloud.refuse = false
	f.connect(ProviderZoom)
	f.run()
	if got := f.link(second); !strings.HasPrefix(got, "ready|https://") {
		t.Fatalf("after reconnecting: %s", got)
	}
}

func TestLinkGivesUpButAChangeDuringTheCallRunsAgain(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.connect(ProviderGoogle)
	id := f.book(24 * time.Hour)
	f.cloud.pendingRoom = true
	for range maxAttempts {
		f.due()
		f.run()
	}
	if got := f.link(id); got != "failed|" || f.cloud.inserts != 1 {
		t.Fatalf("link = %s, %d rooms", got, f.cloud.inserts)
	}

	f.exec(`UPDATE mentor_sessions SET link_status = 'pending', link_attempts = 0, link_next_at = now()`)
	h := NewSyncer(f.svc)
	job, found, err := h.claim(ctx)
	if err != nil || !found {
		t.Fatalf("claim = %v, %v", found, err)
	}
	f.exec(`UPDATE mentor_sessions SET status = 'cancelled', link_next_at = now()`)
	if err := h.finish(ctx, job, Remote{ID: "x", URL: "https://meet.example/x"}, nil); err != nil {
		t.Fatal(err)
	}
	if due := f.scan(`SELECT (link_next_at <= now() AND meeting_url IS NULL)::text FROM mentor_sessions`); due != "true" {
		t.Fatal("a cancel during the call was lost")
	}
}
