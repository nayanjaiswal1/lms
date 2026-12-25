package platformpayments

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/pagination"
)

type fakeRefunder struct {
	pool  *pgxpool.Pool
	calls int
	err   error
}

func (f *fakeRefunder) Refund(ctx context.Context, orgID, purchaseID string) error {
	f.calls++
	if f.err != nil {
		return f.err
	}
	_, err := f.pool.Exec(ctx,
		`UPDATE purchases SET status = 'refunded', refunded_at = now() WHERE id = $1 AND org_id = $2`, purchaseID, orgID)
	return err
}

type fakeReplayer struct{ err error }

func (f fakeReplayer) ReplayEvent(context.Context, string) (string, error) { return "", f.err }

type fixture struct {
	pool          *pgxpool.Pool
	svc           *Service
	courses       *fakeRefunder
	packs         *fakeRefunder
	org, user     string
	actor         string
	userEmail     string
	notReplayable error
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := testdb.New(t)
	f := &fixture{pool: pool, courses: &fakeRefunder{pool: pool}, packs: &fakeRefunder{pool: pool}, notReplayable: errors.New("nothing to replay")}
	f.userEmail = "buyer@" + testdomain.Domain
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('pp-org', 'PP Org') RETURNING id`).Scan(&f.org))
	must(pool.QueryRow(ctx, `INSERT INTO users (email, name, email_verified) VALUES ($1, 'Buyer', true) RETURNING id`, f.userEmail).Scan(&f.user))
	must(pool.QueryRow(ctx, `INSERT INTO users (email, name, platform_role, email_verified) VALUES ($1, 'Owner', 'super_admin', true) RETURNING id`,
		"owner@"+testdomain.Domain).Scan(&f.actor))
	f.svc = New(pool, f.courses, f.packs, fakeReplayer{err: f.notReplayable}, func(err error) bool { return err == f.notReplayable })
	return f
}

func (f *fixture) purchase(t *testing.T, ref, status string, cents int, purchasedAt time.Time, refundedAt *time.Time) string {
	t.Helper()
	var id string
	if err := f.pool.QueryRow(context.Background(),
		`INSERT INTO purchases (org_id, user_id, amount_cents, currency, provider, provider_ref, payment_ref, status, purchased_at, refunded_at)
		 VALUES ($1, $2, $3, 'INR', 'razorpay', $4, 'pay_'||$4, $5, $6, $7) RETURNING id`,
		f.org, f.user, cents, ref, status, purchasedAt, refundedAt).Scan(&id); err != nil {
		t.Fatalf("seed purchase: %v", err)
	}
	return id
}

func TestListPurchasesSearch(t *testing.T) {
	f := newFixture(t)
	id := f.purchase(t, "order_1", "completed", 49900, time.Now(), nil)
	f.purchase(t, "order_2", "pending", 100, time.Now(), nil)
	p := pagination.Params{Limit: 50}
	for _, tc := range []struct {
		search string
		want   int
	}{
		{f.userEmail, 2}, {"BUYER@" + testdomain.Domain, 2}, {id, 1}, {f.user, 2},
		{"order_1", 1}, {"pay_order_2", 1}, {"order", 0}, {"nobody@example.com", 0},
	} {
		page, err := f.svc.ListPurchases(context.Background(), p, PurchaseFilter{Search: tc.search})
		if err != nil || len(page.Items) != tc.want {
			t.Errorf("search %q: %d rows (err %v), want %d", tc.search, len(page.Items), err, tc.want)
		}
	}
	page, err := f.svc.ListPurchases(context.Background(), p, PurchaseFilter{Status: "completed"})
	if err != nil || len(page.Items) != 1 || page.Items[0].AmountCents != 49900 {
		t.Fatalf("status filter: %+v err=%v (amount must come back untouched in paise)", page.Items, err)
	}
}

func TestRefund(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.purchase(t, "order_r", "completed", 49900, time.Now(), nil)

	res, err := f.svc.Refund(ctx, f.actor, id, "duplicate charge")
	if err != nil || res.Status != "refunded" || res.AlreadyRefunded {
		t.Fatalf("refund: %+v err=%v", res, err)
	}
	again, err := f.svc.Refund(ctx, f.actor, id, "")
	if err != nil || !again.AlreadyRefunded || f.courses.calls != 1 {
		t.Fatalf("repeat: %+v err=%v gateway calls=%d, want an already-refunded no-op with 1 call", again, err, f.courses.calls)
	}
	want := []string{"payment.refund_requested purchase:" + id, "payment.refunded purchase:" + id}
	if got := auditassert.Rows(t, f.pool, f.actor); !reflect.DeepEqual(got, want) {
		t.Errorf("audit = %v, want %v", got, want)
	}

	pending := f.purchase(t, "order_p", "pending", 100, time.Now(), nil)
	if _, err := f.svc.Refund(ctx, f.actor, pending, ""); !errors.Is(err, ErrNotRefundable) {
		t.Errorf("pending: err=%v, want ErrNotRefundable", err)
	}
	if _, err := f.svc.Refund(ctx, f.actor, "00000000-0000-0000-0000-00000000dead", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown: err=%v, want ErrNotFound", err)
	}

	f.courses.err = fmt.Errorf("gateway down")
	retry := f.purchase(t, "order_g", "completed", 100, time.Now(), nil)
	if _, err := f.svc.Refund(ctx, f.actor, retry, ""); err == nil {
		t.Error("gateway failure: want an error")
	}
}

func TestRevenue(t *testing.T) {
	f := newFixture(t)
	day := func(d int) time.Time {
		return time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -d).Add(10 * time.Hour)
	}
	f.purchase(t, "a", "completed", 49900, day(3), nil)
	f.purchase(t, "b", "completed", 10000, day(3), nil)
	r := day(1)
	f.purchase(t, "c", "refunded", 30000, day(3), &r)
	f.purchase(t, "d", "pending", 99999, day(3), nil)
	f.purchase(t, "e", "failed", 99999, day(3), nil)

	points, err := f.svc.Revenue(context.Background(), ByDay, 7)
	if err != nil || len(points) != 2 {
		t.Fatalf("points = %+v err=%v, want 2 buckets", points, err)
	}

	if p := points[0]; p.GrossCents != 0 || p.RefundCents != 30000 || p.NetCents != -30000 || p.RefundsCount != 1 {
		t.Errorf("refund day = %+v", p)
	}
	if p := points[1]; p.GrossCents != 89900 || p.RefundCents != 0 || p.NetCents != 89900 || p.Sales != 3 || p.Currency != "INR" {
		t.Errorf("sale day = %+v", p)
	}
}

func TestRevenue_CreditNotesCountOnceWhenIssued(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	day := func(d int) time.Time {
		return time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -d).Add(10 * time.Hour)
	}
	full := day(1)
	for _, p := range []struct {
		id    string
		notes map[int]int
	}{
		{f.purchase(t, "partial", "completed", 1000, day(3), nil), map[int]int{2: 300}},
		{f.purchase(t, "in-two-steps", "refunded", 1000, day(3), &full), map[int]int{2: 400, 1: 600}},
	} {
		var invoice string
		if err := f.pool.QueryRow(ctx, `INSERT INTO invoices (org_id, purchase_id, kind, number, total_cents, tax_cents, currency, details)
			VALUES ($1, $2::uuid, 'invoice', 'I-' || $2, 1000, 0, 'INR', '{}') RETURNING id`, f.org, p.id).Scan(&invoice); err != nil {
			t.Fatal(err)
		}
		for ago, cents := range p.notes {
			if _, err := f.pool.Exec(ctx, `INSERT INTO invoices (org_id, purchase_id, invoice_id, kind, number, total_cents, tax_cents, currency, details, issued_at)
				VALUES ($1, $2, $3, 'credit_note', $4, $5, 0, 'INR', '{}', $6)`, f.org, p.id, invoice, fmt.Sprintf("C-%s-%d", p.id, ago), cents, day(ago)); err != nil {
				t.Fatal(err)
			}
		}
	}
	points, err := f.svc.Revenue(ctx, ByDay, 7)
	if err != nil || len(points) != 3 {
		t.Fatalf("points = %+v err=%v, want 3 days", points, err)
	}
	if points[0].RefundCents != 600 || points[1].RefundCents != 700 || points[2].NetCents != 2000 {
		t.Errorf("each refund must count once, on its own day: %+v", points)
	}
}

func TestListEvents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	for _, e := range []struct {
		id, errMsg, processed string
		count                 int
	}{
		{"ok", "", "now()", 1}, {"bad", "amount/currency mismatch", "now()", 1},
		{"stuck", "", "NULL", 1}, {"twice", "", "now()", 2},
	} {
		var errArg any
		if e.errMsg != "" {
			errArg = e.errMsg
		}
		if _, err := f.pool.Exec(ctx, fmt.Sprintf(
			`INSERT INTO payment_events (provider, event_id, event_type, payload, received_at, processed_at, error, delivery_count)
			 VALUES ('razorpay', $1, 'payment.captured', '{}', now() - interval '1 hour', %s, $2, $3)`, e.processed),
			e.id, errArg, e.count); err != nil {
			t.Fatal(err)
		}
	}
	p := pagination.Params{Limit: 50}
	for filter, want := range map[string]int{EventsFailed: 2, EventsDuplicate: 1, EventsAll: 4} {
		page, err := f.svc.ListEvents(ctx, p, filter)
		if err != nil || len(page.Items) != want {
			t.Errorf("filter %s: %d events (err %v), want %d", filter, len(page.Items), err, want)
		}
	}
}

func TestReplayNotReplayable(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.Replay(context.Background(), f.actor, "00000000-0000-0000-0000-00000000dead"); !errors.Is(err, ErrNotReplayable) {
		t.Fatalf("err = %v, want ErrNotReplayable", err)
	}
	if rows := auditassert.Rows(t, f.pool, f.actor); len(rows) != 0 {
		t.Errorf("a refused replay must not audit: %v", rows)
	}
}
