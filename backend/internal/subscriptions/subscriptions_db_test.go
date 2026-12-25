package subscriptions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/mentoring"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/platformorgs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

const (
	plus = "individual_plus"
	pro  = "individual_pro"
	free = "individual_free"

	plusMonth = "month_19900_inr"
	proMonth  = "month_49900_inr"
	proYear   = "year_478800_inr"
	growth    = "month_99900_inr"
)

type fakeGateway struct {
	*payments.StubProvider
	state payments.SubscriptionEvent
	err   error
	calls []string
}

func (g *fakeGateway) Subscription(_ context.Context, ref string) (payments.SubscriptionEvent, error) {
	ev := g.state
	ev.Ref, ev.At = ref, time.Now()
	return ev, g.err
}

func (g *fakeGateway) CancelSubscription(_ context.Context, ref string, atPeriodEnd bool) error {
	g.calls = append(g.calls, "cancel "+ref)
	return g.err
}

func (g *fakeGateway) ChangeSubscription(_ context.Context, _, priceRef, _ string, _ payments.ChangeTiming) error {
	g.calls = append(g.calls, "change "+priceRef)
	return g.err
}

type world struct {
	t         *testing.T
	pool      *pgxpool.Pool
	svc       *Service
	webhooks  *mentoring.Service
	gateway   *fakeGateway
	org, user string
	now       time.Time
	events    int
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, pool: testdb.New(t), gateway: &fakeGateway{StubProvider: payments.NewStubProvider()}, now: time.Now().UTC().Truncate(time.Second)}
	w.org = w.str(`INSERT INTO organizations (slug, name) VALUES ('sub-org', 'Org') RETURNING id::text`)
	w.user = w.newUser("buyer")
	providers := payments.NewRegistry("", w.gateway)
	providers.SetRouting(payments.RouteFrom(w.pool))
	w.svc = NewService(w.pool, providers, "INR", "https://x.test", "")
	w.webhooks = mentoring.NewService(mentoring.NewRepo(w.pool), nil, providers, nil, nil, nil, &config.Config{})
	w.webhooks.SetSubscriptions(w.svc)
	for tier, refs := range map[string][]string{plus: {plusMonth}, pro: {proMonth, proYear}, "org_growth": {growth}} {
		for _, ref := range refs {
			_, err := w.svc.AddPrice(context.Background(), w.user, PriceInput{TierID: tier, Provider: "stub", Ref: ref})
			w.must(err)
		}
	}
	_, err := w.svc.SaveSettings(context.Background(), w.user, Settings{Enabled: true, GraceDays: 7})
	w.must(err)
	return w
}

func (w *world) must(err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) str(sql string, args ...any) (out string) {
	w.t.Helper()
	w.must(w.pool.QueryRow(context.Background(), sql, args...).Scan(&out))
	return out
}

func (w *world) newUser(name string) string {
	w.t.Helper()
	return w.str(`INSERT INTO users (email, name) VALUES ($1 || '@`+testdomain.Domain+`', $1) RETURNING id::text`, name)
}

func (w *world) checkout(user, tier string) string {
	w.t.Helper()
	_, err := w.svc.Checkout(context.Background(), Account{Kind: accountUser, ID: user}, Actor{UserID: user, OrgID: w.org}, Choice{TierID: tier, Interval: "month", Currency: "INR"})
	w.must(err)
	return w.str(`SELECT provider_ref FROM subscriptions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, user)
}

func (w *world) deliver(eventID string, ev payments.SubscriptionEvent) error {
	w.t.Helper()
	body, err := json.Marshal(map[string]any{"event_id": eventID, "subscription": ev})
	w.must(err)
	return w.webhooks.HandleWebhook(context.Background(), "stub", body, http.Header{})
}

func (w *world) event(ev payments.SubscriptionEvent) {
	w.t.Helper()
	w.events++
	w.must(w.deliver(w.str(`SELECT 'evt_' || $1::int`, w.events), ev))
}

func (w *world) paid(ref, invoice string, at time.Time, start time.Time) payments.SubscriptionEvent {
	end := start.AddDate(0, 1, 0)
	return payments.SubscriptionEvent{
		Ref: ref, At: at, Status: payments.SubActive,
		Snapshot: &payments.SubscriptionSnapshot{PeriodStart: &start, PeriodEnd: &end},
		Invoice:  &payments.SubscriptionInvoice{Ref: invoice, PaymentRef: "pay_" + invoice, AmountCents: 49900, Currency: "INR"},
	}
}

func (w *world) expect(ref, status, tier string) {
	w.t.Helper()
	got := w.str(`SELECT s.status || ' ' || COALESCE(u.tier_id, o.tier_id) FROM subscriptions s LEFT JOIN users u ON u.id = s.user_id LEFT JOIN organizations o ON o.id = s.org_id WHERE s.provider_ref = $1`, ref)
	if got != status+" "+tier {
		w.t.Fatalf("subscription %s = %q, want %q", ref, got, status+" "+tier)
	}
}

func (w *world) count(want int, sql string, args ...any) {
	w.t.Helper()
	var n int
	w.must(w.pool.QueryRow(context.Background(), sql, args...).Scan(&n))
	if n != want {
		w.t.Fatalf("%s = %d, want %d", sql, n, want)
	}
}

func TestDuplicateAndOutOfOrderEventsKeepTheNewestState(t *testing.T) {
	w := newWorld(t)
	ref := w.checkout(w.user, pro)
	w.expect(ref, "incomplete", free)
	paid := w.paid(ref, "in_1", w.now, w.now)
	w.must(w.deliver("evt_same", paid))
	w.must(w.deliver("evt_same", paid))
	w.expect(ref, "active", pro)
	w.count(1, `SELECT count(*) FROM subscription_payments`)
	w.count(1, `SELECT count(*) FROM account_tier_changes WHERE account_id = $1`, w.user)
	w.count(1, `SELECT count(*) FROM jobs WHERE handler = 'email.send' AND payload ->> 'to' LIKE 'buyer@%'`)

	w.event(payments.SubscriptionEvent{Ref: ref, At: w.now.Add(-time.Minute), Status: payments.SubPastDue})
	w.event(payments.SubscriptionEvent{Ref: ref, At: w.now, Status: payments.SubTrialing})
	w.expect(ref, "active", pro)

	w.event(payments.SubscriptionEvent{Ref: ref, At: w.now.Add(time.Minute), Status: payments.SubCanceled})
	w.expect(ref, "canceled", free)
	w.event(w.paid(ref, "in_2", w.now.Add(time.Hour), w.now))
	w.expect(ref, "canceled", free)
	w.count(1, `SELECT count(*) FROM payment_events WHERE error LIKE '%refund required%'`)
}

func TestPastDueKeepsAccessForTheGracePeriodThenLosesIt(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	ref := w.checkout(w.user, pro)
	w.event(w.paid(ref, "in_1", w.now, w.now))
	w.event(payments.SubscriptionEvent{Ref: ref, At: w.now.Add(time.Hour), Status: payments.SubPastDue})
	w.expect(ref, "past_due", pro)
	w.count(1, `SELECT count(*) FROM jobs WHERE payload #>> '{template_data,subject}' LIKE '%did not go through'`)

	w.must(w.svc.Sweep(ctx, w.now.Add(6*24*time.Hour)))
	w.expect(ref, "past_due", pro)

	late := w.now.Add(8 * 24 * time.Hour)
	w.gateway.err = errors.New("gateway down")
	if err := w.svc.Sweep(ctx, late); err == nil {
		t.Fatal("a sweep that could not ask the gateway must report it")
	}
	w.expect(ref, "past_due", pro)

	w.gateway.err = nil
	w.must(w.svc.Sweep(ctx, late))
	w.expect(ref, "expired", free)
	w.count(1, `SELECT count(*) FROM jobs WHERE handler = 'subscriptions.cancel' AND payload ->> 'ref' = $1`, ref)
}

func TestSweepAsksTheGatewayBeforeEndingAccess(t *testing.T) {
	w := newWorld(t)
	ref := w.checkout(w.user, pro)
	w.event(w.paid(ref, "in_1", w.now, w.now))
	w.event(payments.SubscriptionEvent{Ref: ref, At: w.now, Status: payments.SubActive})
	w.str(`UPDATE subscriptions SET status = 'past_due', past_due_since = now() - interval '9 days', last_event_at = now() - interval '9 days' RETURNING id::text`)
	w.gateway.state = payments.SubscriptionEvent{Status: payments.SubActive}
	w.must(w.svc.Sweep(context.Background(), time.Now()))
	w.expect(ref, "active", pro)
}

func TestSweepConfirmsACheckoutWhoseWebhookWasLost(t *testing.T) {
	w := newWorld(t)
	ref := w.checkout(w.user, pro)
	w.must(w.svc.Sweep(context.Background(), w.now.Add(time.Hour)))
	w.expect(ref, "incomplete", free)
	w.gateway.state = payments.SubscriptionEvent{Status: payments.SubActive}
	w.must(w.svc.Sweep(context.Background(), w.now.Add(time.Hour)))
	w.expect(ref, "active", pro)

	abandoned := w.checkout(w.newUser("walked-away"), pro)
	w.gateway.state = payments.SubscriptionEvent{}
	w.must(w.svc.Sweep(context.Background(), w.now.Add(5*24*time.Hour)))
	w.expect(abandoned, "expired", free)
}

func TestSecondSubscriptionIsCancelledAndTheIndexAllowsOneLiveRow(t *testing.T) {
	w := newWorld(t)
	first, second := w.checkout(w.user, pro), w.checkout(w.user, plus)
	w.event(w.paid(first, "in_1", w.now, w.now))
	w.event(w.paid(second, "in_2", w.now.Add(time.Second), w.now))
	w.expect(first, "active", pro)
	w.expect(second, "canceled", pro)
	w.count(1, `SELECT count(*) FROM jobs WHERE handler = 'subscriptions.cancel' AND payload ->> 'ref' = $1`, second)
	w.count(1, `SELECT count(*) FROM payment_events WHERE error LIKE 'the account already has a subscription%'`)
	if _, err := w.pool.Exec(context.Background(), `UPDATE subscriptions SET status = 'active', ended_at = NULL WHERE provider_ref = $1`, second); err == nil {
		t.Fatal("two live subscriptions for one user were accepted")
	}
	if _, err := w.svc.Checkout(context.Background(), Account{Kind: accountUser, ID: w.user}, Actor{UserID: w.user, OrgID: w.org}, Choice{TierID: pro, Interval: "month", Currency: "INR"}); !errors.Is(err, ErrAlreadySubscribed) {
		t.Fatalf("checkout with a live subscription: %v", err)
	}
}

func TestSubscriptionsStayInsideTheirAccount(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	other := w.newUser("other")
	otherOrg := w.str(`INSERT INTO organizations (slug, name) VALUES ('other-org', 'Other') RETURNING id::text`)
	ref := w.checkout(w.user, pro)
	w.event(w.paid(ref, "in_1", w.now, w.now))
	_, err := w.svc.Checkout(ctx, Account{Kind: accountOrg, ID: w.org}, Actor{UserID: w.user, OrgID: w.org}, Choice{TierID: "org_growth", Interval: "month", Currency: "INR"})
	w.must(err)
	orgRef := w.str(`SELECT provider_ref FROM subscriptions WHERE org_id = $1`, w.org)
	w.event(w.paid(orgRef, "in_2", w.now, w.now))
	w.expect(orgRef, "active", "org_growth")

	for _, a := range []Account{{accountUser, other}, {accountOrg, otherOrg}, {accountOrg, w.user}, {accountUser, w.org}} {
		if err := w.svc.Cancel(ctx, a, Actor{UserID: other, OrgID: otherOrg}, true); !errors.Is(err, ErrNoSubscription) {
			t.Fatalf("cancel as %+v: %v", a, err)
		}
	}
	w.expect(ref, "active", pro)
	w.expect(orgRef, "active", "org_growth")
	if tier := w.str(`SELECT tier_id FROM users WHERE id = $1`, other); tier != free {
		t.Fatalf("other user moved to %s", tier)
	}
}

func TestOneTrialPerAccount(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.must(w.svc.SetTrialDays(ctx, w.user, pro, 14))
	a := Account{Kind: accountUser, ID: w.user}
	first, second := w.checkout(w.user, pro), w.checkout(w.user, pro)
	end := w.now.AddDate(0, 0, 2)
	trial := func(ref string, at time.Time) payments.SubscriptionEvent {
		return payments.SubscriptionEvent{Ref: ref, At: at, Status: payments.SubTrialing, Snapshot: &payments.SubscriptionSnapshot{TrialEnd: &end, PeriodEnd: &end}}
	}
	w.event(trial(first, w.now))
	w.expect(first, "trialing", pro)
	w.must(w.svc.Sweep(ctx, w.now))
	w.must(w.svc.Sweep(ctx, w.now))
	w.count(1, `SELECT count(*) FROM jobs WHERE idempotency_key LIKE '%:trial_ending:%'`)
	w.must(w.svc.Cancel(ctx, a, Actor{UserID: w.user, OrgID: w.org}, true))
	w.expect(first, "canceled", free)

	w.event(trial(second, w.now.Add(time.Second)))
	w.expect(second, "canceled", free)
	view, err := w.svc.Overview(ctx, a, w.user, true)
	w.must(err)
	for _, o := range view.Offers {
		if o.TrialDays != 0 {
			t.Fatalf("a second trial is offered: %+v", o)
		}
	}
}

func TestDowngradeWaitsForRenewalAndKeepsAnAdminPlan(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a, actor := Account{Kind: accountUser, ID: w.user}, Actor{UserID: w.user, OrgID: w.org}
	ref := w.checkout(w.user, pro)
	w.event(w.paid(ref, "in_1", w.now, w.now))
	w.must(w.svc.Change(ctx, a, actor, Choice{TierID: plus, Interval: "month"}))
	if err := w.svc.Change(ctx, a, actor, Choice{TierID: pro, Interval: "year"}); !errors.Is(err, ErrCannotChange) {
		t.Fatalf("a second change while one is pending: %v", err)
	}

	atGateway := w.paid(ref, "in_1", time.Now().Add(time.Minute), w.now)
	atGateway.Snapshot.PriceRef = plusMonth
	w.event(atGateway)
	w.expect(ref, "active", pro)

	renewed := w.paid(ref, "in_2", time.Now().Add(2*time.Minute), w.now.AddDate(0, 1, 0))
	renewed.Snapshot.PriceRef = plusMonth
	w.event(renewed)
	w.expect(ref, "active", plus)
	w.count(1, `SELECT count(*) FROM subscriptions WHERE pending_price_id IS NULL`)

	w.str(`UPDATE users SET tier_id = 'individual_pro' WHERE id = $1 RETURNING id::text`, w.user)
	w.must(w.svc.Cancel(ctx, a, actor, true))
	w.expect(ref, "canceled", pro)
}

func TestArchivingAnOrganizationStopsItsBilling(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	orgs := platformorgs.New(w.pool, nil, nil)
	checkout := func(org string) string {
		_, err := w.svc.Checkout(ctx, Account{Kind: accountOrg, ID: org}, Actor{UserID: w.user, OrgID: org}, Choice{TierID: "org_growth", Interval: "month", Currency: "INR"})
		w.must(err)
		return w.str(`SELECT provider_ref FROM subscriptions WHERE org_id = $1`, org)
	}
	cancels := `SELECT count(*) FROM jobs WHERE handler = 'subscriptions.cancel' AND payload ->> 'ref' = $1`
	before := w.str(`SELECT tier_id FROM organizations WHERE id = $1`, w.org)
	personal, ref := w.checkout(w.user, pro), checkout(w.org)
	w.event(w.paid(personal, "in_user", w.now, w.now))
	w.event(w.paid(ref, "in_org", w.now, w.now))

	w.must(orgs.Suspend(ctx, w.user, w.org, ""))
	w.expect(ref, "active", "org_growth")
	w.count(0, cancels, ref)

	_, err := orgs.ScheduleDeletion(ctx, w.user, w.org, "")
	w.must(err)
	w.expect(ref, "canceled", before)
	w.count(1, cancels, ref)
	w.expect(personal, "active", pro)
	w.count(0, cancels, personal)

	unpaid := w.str(`INSERT INTO organizations (slug, name) VALUES ('sub-unpaid', 'Unpaid') RETURNING id::text`)
	late := w.paid(checkout(unpaid), "in_late", time.Now().Add(time.Minute), w.now)
	late.LocalID = w.str(`UPDATE subscriptions SET provider_ref = NULL WHERE org_id = $1 RETURNING id::text`, unpaid)
	_, err = orgs.ScheduleDeletion(ctx, w.user, unpaid, "")
	w.must(err)
	w.event(late)
	w.expect(late.Ref, "canceled", before)
	w.count(1, cancels, late.Ref)
	w.count(1, `SELECT count(*) FROM payment_events WHERE error LIKE '%refund%'`)
}

func TestNothingIsOnSaleUntilEnabled(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	offers, err := w.svc.Offers(ctx, "individual")
	w.must(err)
	if len(offers) != 3 {
		t.Fatalf("offers = %+v", offers)
	}
	_, err = w.svc.SaveSettings(ctx, w.user, Settings{GraceDays: 7})
	w.must(err)
	offers, err = w.svc.Offers(ctx, "individual")
	w.must(err)
	if len(offers) != 0 {
		t.Fatalf("offers while off = %+v", offers)
	}
	if _, err := w.svc.Checkout(ctx, Account{Kind: accountUser, ID: w.user}, Actor{UserID: w.user, OrgID: w.org}, Choice{TierID: pro, Interval: "month", Currency: "INR"}); !errors.Is(err, ErrNotOnSale) {
		t.Fatalf("checkout while off: %v", err)
	}
}

func TestReportNeverMixesCurrencies(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	_, err := w.svc.AddPrice(ctx, w.user, PriceInput{TierID: pro, Provider: "stub", Ref: "month_1000_usd"})
	w.must(err)
	add := func(ref, status string, paidDaysAgo, endedDaysAgo int) {
		w.str(`INSERT INTO subscriptions (user_id, price_id, provider, status, paid_since, ended_at, past_due_since, trial_end)
			SELECT $1, id, 'stub', $3, CASE WHEN $3 <> 'trialing' THEN now() - make_interval(days => $4) END,
			       CASE WHEN $3 = 'canceled' THEN now() - make_interval(days => $5) END, CASE WHEN $3 = 'past_due' THEN now() END, CASE WHEN $3 = 'trialing' THEN now() END
			  FROM subscription_prices WHERE provider_price_ref = $2 RETURNING id::text`, w.newUser(ref+status+time.Now().String()), ref, status, paidDaysAgo, endedDaysAgo)
	}
	add(proMonth, "active", 40, 0)
	add(proYear, "active", 5, 0)
	add(plusMonth, "past_due", 60, 0)
	add(plusMonth, "canceled", 60, 3)
	add(plusMonth, "canceled", 60, 45)
	add(proMonth, "trialing", 0, 0)
	add("month_1000_usd", "active", 40, 0)

	ref := w.checkout(w.user, pro)
	w.event(w.paid(ref, "in_1", w.now, w.now))
	matched, err := w.svc.RecordRefund(ctx, "stub", payments.Event{PaymentRef: "pay_in_1", AmountCents: 9900, AmountIsTotal: true})
	if err != nil || !matched {
		t.Fatalf("refund: %v %v", matched, err)
	}

	r, err := w.svc.Report(ctx, time.Now().Add(time.Minute))
	w.must(err)
	if len(r.Metrics) != 2 || len(r.Revenue) != 1 || r.Revenue[0].RevenueCents != 40000 {
		t.Fatalf("report = %+v", r)
	}
	inr, usd := r.Metrics[0], r.Metrics[1]
	if inr.MRRCents != 49900+39900+19900+49900 || inr.Paying != 4 || inr.PastDue != 1 || inr.Trials != 1 || inr.PayingAtStart != 3 || inr.Churned != 1 || *inr.ChurnPercent != 33.3 || *inr.LifetimeCents != 39900*3 {
		t.Fatalf("INR = %+v ltv %d", inr, *inr.LifetimeCents)
	}
	if usd.Currency != "USD" || usd.MRRCents != 1000 || *usd.ChurnPercent != 0 || usd.LifetimeCents != nil {
		t.Fatalf("USD = %+v", usd)
	}
}
