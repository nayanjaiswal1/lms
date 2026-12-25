package webhooks

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nayanjaiswal1/kit/pagination"
	"github.com/nayanjaiswal1/kit/secrets"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestWebhookLifecycle(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	vault, err := secrets.New("0123456789abcdef0123456789abcdef", "")
	if err != nil {
		t.Fatal(err)
	}
	var orgID, userID, courseID, sectionID string
	scan := func(dst *string, sql string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	scan(&orgID, `INSERT INTO organizations (slug, name) VALUES ('hooks', 'Hooks') RETURNING id`)
	scan(&userID, `INSERT INTO users (email, name, email_verified) VALUES ('hook@`+testdomain.Domain+`', 'Hook', true) RETURNING id`)
	scan(&courseID, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Hooked', 'hooked') RETURNING id`, orgID, userID)
	scan(&sectionID, `INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 1) RETURNING id`, courseID)
	modules := make([]string, 2)
	for i := range modules {
		scan(&modules[i], `INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'M', 'notes', $3) RETURNING id`,
			courseID, sectionID, i+1)
	}

	var got *http.Request
	var body []byte
	fail := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		body, _ = io.ReadAll(r.Body)
		if fail {
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer srv.Close()

	svc := NewService(pool, vault)
	e, err := svc.Create(ctx, orgID, userID, Input{URL: "https://example.com/hook", Events: []string{"course.completed"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE webhook_endpoints SET url = $2 WHERE id = $1`, e.ID, srv.URL); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, userID, courseID); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	deliveries := func() []Delivery {
		t.Helper()
		page, err := svc.Deliveries(ctx, orgID, e.ID, pagination.Params{Limit: 10})
		if err != nil {
			t.Fatalf("deliveries: %v", err)
		}
		return page.Items
	}
	for i, m := range modules {
		if n := len(deliveries()); n != 0 {
			t.Fatalf("before finishing module %d: %d deliveries, want 0", i+1, n)
		}
		if _, err := pool.Exec(ctx,
			`INSERT INTO module_progress (user_id, module_id, course_id, status, completed_at) VALUES ($1, $2, $3, 'completed', now())`,
			userID, m, courseID); err != nil {
			t.Fatalf("progress: %v", err)
		}
	}

	d := NewDeliverer(pool, vault)
	d.client = srv.Client()
	if err := d.Handle(ctx, jobs.Job{}); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	list := deliveries()
	if len(list) != 1 || list[0].Status != "pending" || list[0].Attempts != 1 || list[0].NextAttemptAt == nil || !list[0].NextAttemptAt.After(time.Now()) {
		t.Fatalf("after a failed send: %+v, want one pending retry in the future", list)
	}

	fail = false
	if _, err := pool.Exec(ctx, `UPDATE webhook_deliveries SET status = 'failed'`); err != nil {
		t.Fatal(err)
	}
	if err := svc.Replay(ctx, "00000000-0000-0000-0000-000000000001", list[0].ID); err == nil {
		t.Fatal("another org replayed the delivery")
	}
	if err := svc.Replay(ctx, orgID, list[0].ID); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if err := d.Handle(ctx, jobs.Job{}); err != nil {
		t.Fatalf("deliver replay: %v", err)
	}
	after := deliveries()
	if len(after) != 1 || after[0].Status != "succeeded" || got.Header.Get("Webhook-Id") != list[0].EventID {
		t.Fatalf("replay = %+v with id %q, want success with the same event id %s", after, got.Header.Get("Webhook-Id"), list[0].EventID)
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(e.Secret, secretPrefix))
	if err != nil {
		t.Fatal(err)
	}
	ts, err := strconv.ParseInt(got.Header.Get("Webhook-Timestamp"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if want := Sign(key, list[0].EventID, time.Unix(ts, 0), body); got.Header.Get("Webhook-Signature") != want {
		t.Fatalf("signature = %q, want %q", got.Header.Get("Webhook-Signature"), want)
	}
}

func TestInputValidate(t *testing.T) {
	for _, u := range []string{"http://example.com/x", "https://user:pw@example.com", "ftp://example.com", "example.com"} {
		in := Input{URL: u, Events: []string{"payment.completed"}}
		if in.Validate()["url"] == "" {
			t.Errorf("url %q was accepted", u)
		}
	}
	in := Input{URL: "https://example.com", Events: []string{"nope"}}
	if in.Validate()["events"] == "" {
		t.Error("unknown event was accepted")
	}
}

func TestNextAttemptGivesUp(t *testing.T) {
	if _, ok := nextAttempt(len(backoff)); !ok {
		t.Error("gave up one attempt early")
	}
	if _, ok := nextAttempt(len(backoff) + 1); ok {
		t.Error("never gives up")
	}
}
