package emaillog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

const testSecret = "whsec-test"

type fixture struct {
	pool  *pgxpool.Pool
	log   *Log
	hook  *WebhookHandler
	actor string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := testdb.New(t)
	f := &fixture{pool: pool, log: New(pool)}
	f.hook = NewWebhookHandler(f.log, testSecret)
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name, platform_role) VALUES ($1, 'Owner', 'super_admin') RETURNING id`,
		"owner@"+testdomain.Domain).Scan(&f.actor); err != nil {
		t.Fatal(err)
	}
	return f
}

// sent seeds a log row the way the worker leaves it after a successful send.
func (f *fixture) sent(t *testing.T, jobID, to, msgID string) string {
	t.Helper()
	id, err := f.log.Begin(context.Background(), Entry{JobID: jobID, To: to, Category: CategoryTransactional, TemplateKey: "notification"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.log.MarkSent(context.Background(), id, providerBrevo, msgID); err != nil {
		t.Fatal(err)
	}
	return id
}

func (f *fixture) status(t *testing.T, id string) string {
	t.Helper()
	var s string
	if err := f.pool.QueryRow(context.Background(), `SELECT status FROM email_log WHERE id = $1`, id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func (f *fixture) suppressions(t *testing.T, email string) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM email_suppressions WHERE email = $1`, email).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f *fixture) post(auth, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/email/brevo", strings.NewReader(body))
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	f.hook.brevo(rec, req)
	return rec
}

// A forged or missing credential is rejected before anything is recorded, and
// an unconfigured secret never leaves the endpoint open.
func TestWebhookAuth(t *testing.T) {
	f := newFixture(t)
	body := `{"event":"hard_bounce","email":"a@example.com","message-id":"<m1>","ts_event":1}`
	for _, auth := range []string{"", "Bearer wrong", "wrong"} {
		if rec := f.post(auth, body); rec.Code != http.StatusUnauthorized {
			t.Errorf("auth %q = %d, want 401", auth, rec.Code)
		}
	}
	if n := f.suppressions(t, "a@example.com"); n != 0 {
		t.Fatalf("forged call suppressed the address (%d rows)", n)
	}
	open := &WebhookHandler{log: f.log}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	open.brevo(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("no secret configured = %d, want 503", rec.Code)
	}
}

// A hard bounce bounces the log row and suppresses the address globally; the
// same delivery again is a 200 no-op.
func TestHardBounceSuppressesAndIsIdempotent(t *testing.T) {
	f := newFixture(t)
	id := f.sent(t, "job-1", "Bounce@Example.com", "<m1>")
	body := `{"event":"hard_bounce","email":"bounce@example.com","message-id":"<m1>","ts_event":100,"reason":"mailbox does not exist"}`
	for i := range 2 {
		if rec := f.post("Bearer "+testSecret, body); rec.Code != http.StatusOK {
			t.Fatalf("delivery %d = %d (%s)", i, rec.Code, rec.Body.String())
		}
	}
	if got := f.status(t, id); got != StatusBounced {
		t.Fatalf("status = %s, want bounced", got)
	}
	if n := f.suppressions(t, "bounce@example.com"); n != 1 {
		t.Fatalf("suppressions = %d, want 1", n)
	}
	var events int
	_ = f.pool.QueryRow(context.Background(), `SELECT count(*) FROM email_events`).Scan(&events)
	if events != 1 {
		t.Fatalf("events = %d, want the replay ignored", events)
	}
}

// Webhooks arrive out of order and twice; status only moves forward.
func TestStatusNeverRegresses(t *testing.T) {
	f := newFixture(t)
	id := f.sent(t, "job-2", "late@example.com", "<m2>")
	apply := func(eventID, typ string) {
		t.Helper()
		if _, err := f.log.ApplyEvent(context.Background(), Event{Provider: providerBrevo, EventID: eventID, Type: typ, Email: "late@example.com", MessageID: "<m2>"}); err != nil {
			t.Fatal(err)
		}
	}
	apply("e1", EventHardBounce)
	apply("e2", EventDelivered) // arrives after the bounce
	if got := f.status(t, id); got != StatusBounced {
		t.Fatalf("after late delivered: %s, want bounced", got)
	}
	apply("e3", EventComplaint)
	if got := f.status(t, id); got != StatusComplained {
		t.Fatalf("complaint after bounce: %s, want complained", got)
	}
	apply("e4", EventDelivered)
	if got := f.status(t, id); got != StatusComplained {
		t.Fatalf("after another delivered: %s, want complained", got)
	}
}

// Soft bounces only suppress on the third.
func TestSoftBouncesSuppressOnThird(t *testing.T) {
	f := newFixture(t)
	for i, e := range []string{"s1", "s2", "s3"} {
		if _, err := f.log.ApplyEvent(context.Background(), Event{Provider: providerBrevo, EventID: e, Type: EventSoftBounce, Email: "full@example.com"}); err != nil {
			t.Fatal(err)
		}
		want := 0
		if i == 2 {
			want = 1
		}
		if n := f.suppressions(t, "full@example.com"); n != want {
			t.Fatalf("after soft bounce %d: suppressions = %d, want %d", i+1, n, want)
		}
	}
}

// An unsubscribe blocks marketing mail but never a password reset; a bounce blocks both.
func TestSuppressionScopeByCategory(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	for _, row := range [][2]string{{"unsub@example.com", ReasonUnsub}, {"dead@example.com", ReasonHardBounce}} {
		if _, err := f.pool.Exec(ctx, `INSERT INTO email_suppressions (email, reason) VALUES ($1, $2)`, row[0], row[1]); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		to, category string
		blocked      bool
	}{
		{"unsub@example.com", CategoryMarketing, true},
		{"UNSUB@example.com", CategoryBroadcast, true},
		{"unsub@example.com", CategoryTransactional, false},
		{"dead@example.com", CategoryTransactional, true},
		{"fine@example.com", CategoryMarketing, false},
	} {
		got, err := f.log.SuppressionReason(ctx, nil, tc.to, tc.category)
		if err != nil || (got != "") != tc.blocked {
			t.Errorf("%s/%s: reason %q err %v, want blocked=%v", tc.to, tc.category, got, err, tc.blocked)
		}
	}
}

// Only a failed email can be resent, and the resend is audited and re-queues its job.
func TestResendOnlyFailed(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	var jobID string
	if err := f.pool.QueryRow(ctx, `INSERT INTO jobs (handler, status) VALUES ('email.send', 'dead') RETURNING id`).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	id, err := f.log.Begin(ctx, Entry{JobID: jobID, To: "r@example.com", Category: CategoryTransactional, TemplateKey: "auth_verify"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.log.Resend(ctx, f.actor, id); err == nil {
		t.Fatal("a queued email must not be resendable")
	}
	if err := f.log.MarkFailed(ctx, id, "550 mailbox unavailable"); err != nil {
		t.Fatal(err)
	}
	if err := f.log.Resend(ctx, f.actor, id); err != nil {
		t.Fatalf("resend failed email: %v", err)
	}
	var st string
	_ = f.pool.QueryRow(ctx, `SELECT status FROM jobs WHERE id = $1`, jobID).Scan(&st)
	if st != "queued" {
		t.Fatalf("job status = %s, want queued", st)
	}
	if got := auditassert.Rows(t, f.pool, f.actor); len(got) != 1 || got[0] != "email.resent email_log:"+id {
		t.Fatalf("audit rows = %v", got)
	}
}
