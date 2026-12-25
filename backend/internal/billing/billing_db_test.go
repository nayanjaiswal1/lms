package billing

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/secrets"
)

type world struct {
	t                                    *testing.T
	pool                                 *pgxpool.Pool
	svc                                  *Service
	org, teacher, partner, buyer, course string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	vault, err := secrets.New("0123456789abcdef0123456789abcdef", "")
	if err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, pool: testdb.New(t)}
	w.svc = NewService(w.pool, vault, "INR", "https://x.test")
	w.scan(&w.org, `INSERT INTO organizations (slug, name) VALUES ('billing', 'Billing School') RETURNING id::text`)
	for _, u := range []struct {
		dst  *string
		name string
	}{{&w.teacher, "teacher"}, {&w.partner, "partner"}, {&w.buyer, "buyer"}} {
		w.scan(u.dst, `INSERT INTO users (email, name) VALUES ($1 || '@`+testdomain.Domain+`', $1) RETURNING id::text`, u.name)
		w.exec(`INSERT INTO org_members (org_id, user_id) VALUES ($1, $2)`, w.org, *u.dst)
	}
	w.scan(&w.course, `INSERT INTO courses (org_id, creator_id, title, slug, status) VALUES ($1, $2, 'Go', 'go', 'published') RETURNING id::text`, w.org, w.teacher)
	return w
}

func (w *world) scan(dst any, sql string, args ...any) {
	w.t.Helper()
	if err := w.pool.QueryRow(context.Background(), sql, args...).Scan(dst); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) must(err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) tx(fn func(pgx.Tx) error) {
	w.t.Helper()
	w.must(pgx.BeginFunc(context.Background(), w.pool, fn))
}

func (w *world) buy(ref string, subtotal int) string {
	w.t.Helper()
	ctx := context.Background()
	q, err := w.svc.CheckoutQuote(ctx, w.buyer, subtotal)
	w.must(err)
	var id string
	w.scan(&id, `INSERT INTO purchases (org_id, user_id, course_id, amount_cents, currency, provider_ref) VALUES ($1, $2, $3, $4, 'INR', $5) RETURNING id::text`,
		w.org, w.buyer, w.course, q.TotalCents, ref)
	w.must(w.svc.AttachQuote(ctx, id, q))
	w.tx(func(tx pgx.Tx) error { return w.svc.CompletedTx(ctx, tx, id) })
	return id
}

func (w *world) refund(id string, cents int) bool {
	w.t.Helper()
	var full bool
	w.tx(func(tx pgx.Tx) (err error) {
		full, err = w.svc.RefundedTx(context.Background(), tx, id, func(int) int { return cents })
		return err
	})
	return full
}

func (w *world) balance(user, source string) Balance {
	w.t.Helper()
	all, err := w.svc.Balances(context.Background(), w.org, user)
	w.must(err)
	for _, b := range all {
		if b.Source == source {
			return b
		}
	}
	return Balance{}
}

func TestTaxIsFixedAtPurchaseAndReversedInProportion(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	rate, err := w.svc.AddTaxRate(ctx, w.org, w.teacher, TaxRateInput{Country: "in", Name: "GST", RateBP: 1800})
	w.must(err)
	if _, err := w.svc.CheckoutQuote(ctx, w.buyer, 1000); !errors.Is(err, ErrAddressNeeded) {
		t.Fatalf("tax was skipped without an address: %v", err)
	}
	_, err = w.svc.SaveProfile(ctx, w.buyer, Profile{Name: "B", Address: "1 Road", Country: "IN"})
	w.must(err)
	first := w.buy("p1", 1999)
	w.must(w.svc.SetTaxRateActive(ctx, w.org, w.teacher, rate.ID, false))
	_, err = w.svc.AddTaxRate(ctx, w.org, w.teacher, TaxRateInput{Country: "IN", Name: "GST", RateBP: 500})
	w.must(err)
	second := w.buy("p2", 1000)

	var tax, total int
	w.scan(&tax, `SELECT tax_cents FROM invoices WHERE purchase_id = $1`, first)
	w.scan(&total, `SELECT total_cents FROM invoices WHERE purchase_id = $1`, first)
	if tax != 360 || total != 2359 {
		t.Fatalf("first invoice = %d tax of %d, want 360 of 2359", tax, total)
	}
	w.scan(&tax, `SELECT tax_cents FROM invoices WHERE purchase_id = $1`, second)
	if tax != 50 {
		t.Fatalf("second tax = %d, want 50", tax)
	}
	var gapless bool
	w.scan(&gapless, `SELECT array_agg(right(number, 6) ORDER BY number) = ARRAY['000001', '000002'] FROM invoices`)
	if !gapless {
		t.Fatal("invoice numbers are not sequential")
	}

	if w.refund(first, 1000) {
		t.Fatal("a partial refund counted as full")
	}
	if !w.refund(first, 5000) {
		t.Fatal("refunding the rest did not close the invoice")
	}
	w.refund(first, 100)
	w.scan(&tax, `SELECT sum(tax_cents)::int FROM invoices WHERE purchase_id = $1 AND kind = 'credit_note'`, first)
	w.scan(&total, `SELECT sum(total_cents)::int FROM invoices WHERE purchase_id = $1 AND kind = 'credit_note'`, first)
	if tax != 360 || total != 2359 {
		t.Fatalf("credited %d tax of %d", tax, total)
	}
}

func TestLedgerSplitsRefundsAndPaysOnce(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	cfg := defaults()
	cfg.ShareEnabled, cfg.HoldDays, cfg.MinPayoutCents = true, 0, 100
	_, err := w.svc.SaveSettings(ctx, w.org, w.teacher, cfg)
	w.must(err)
	if err := w.svc.SetCourseShares(ctx, w.org, w.teacher, w.course, []Share{{UserID: w.teacher, ShareBP: 9000}, {UserID: w.partner, ShareBP: 2000}}); !errors.Is(err, ErrSharesTooLarge) {
		t.Fatalf("shares above 100%% were saved: %v", err)
	}
	w.must(w.svc.SetCourseShares(ctx, w.org, w.teacher, w.course, []Share{{UserID: w.teacher, ShareBP: 5000}, {UserID: w.partner, ShareBP: 2500}}))
	first := w.buy("l1", 999)
	w.tx(func(tx pgx.Tx) error {
		if err := addSale(ctx, tx, purchase{ID: first, OrgID: w.org, CourseID: &w.course, Currency: "INR"}, SourceInstructor, w.teacher, 999, 5000, 499, 0); err != nil {
			return err
		}
		return nil
	})
	if a, b := w.balance(w.teacher, SourceInstructor).AvailableCents, w.balance(w.partner, SourceInstructor).AvailableCents; a != 499 || b != 249 {
		t.Fatalf("split = %d and %d, want 499 and 249", a, b)
	}

	var wg sync.WaitGroup
	results := make(chan error, 4)
	for range 4 {
		wg.Go(func() {
			_, err := w.svc.CreatePayout(ctx, w.org, w.teacher, "", SourceInstructor, "INR")
			results <- err
		})
	}
	wg.Wait()
	close(results)
	paid := 0
	for err := range results {
		if err == nil {
			paid++
		} else if !errors.Is(err, ErrBelowMinimum) {
			t.Fatal(err)
		}
	}
	if paid != 1 {
		t.Fatalf("%d payouts were created for one balance", paid)
	}

	w.refund(first, 1_000_000)
	if b := w.balance(w.teacher, SourceInstructor); b.AvailableCents != -499 || b.EarnedCents != 0 {
		t.Fatalf("a refund after the payout left %+v", b)
	}
	var payout string
	w.scan(&payout, `SELECT id::text FROM payouts`)
	w.must(w.svc.SettlePayout(ctx, w.org, w.teacher, payout, false, "bank refused"))
	if b := w.balance(w.teacher, SourceInstructor); b.AvailableCents != 0 {
		t.Fatalf("a failed payout did not give the money back: %+v", b)
	}
	if err := w.svc.SettlePayout(ctx, w.org, w.teacher, payout, true, ""); !errors.Is(err, ErrSettled) {
		t.Fatalf("settled twice: %v", err)
	}
}

func TestReferralPaysOncePerPurchaseAndNotForYourself(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	cfg := defaults()
	cfg.ReferralsEnabled = true
	_, err := w.svc.SaveSettings(ctx, w.org, w.teacher, cfg)
	w.must(err)
	a, err := w.svc.JoinReferrals(ctx, w.org, w.partner)
	w.must(err)
	other, err := w.svc.JoinReferrals(ctx, w.org, w.teacher)
	w.must(err)
	w.must(w.svc.ClaimReferral(ctx, w.org, w.partner, a.Code))
	w.must(w.svc.ClaimReferral(ctx, w.org, w.buyer, a.Code))
	w.must(w.svc.ClaimReferral(ctx, w.org, w.buyer, other.Code))

	id := w.buy("r1", 1000)
	if b := w.balance(w.partner, SourceAffiliate); b.HeldCents != 100 {
		t.Fatalf("commission = %+v, want 100 on hold", b)
	}
	if b := w.balance(w.teacher, SourceAffiliate); b.EarnedCents != 0 {
		t.Fatalf("a later code took the referral: %+v", b)
	}
	stats, err := w.svc.Affiliate(ctx, w.org, w.partner)
	w.must(err)
	if stats.Signups != 1 || stats.Conversions != 1 {
		t.Fatalf("stats = %+v", stats)
	}
	w.refund(id, 1000)
	if b := w.balance(w.partner, SourceAffiliate); b.EarnedCents != 0 {
		t.Fatalf("the refund did not claw back the commission: %+v", b)
	}
}

func TestGiftIsRedeemedOnceAndVoidedByRefund(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	gift := func(ref string) (purchaseID, code string) {
		w.scan(&purchaseID, `INSERT INTO purchases (org_id, user_id, course_id, amount_cents, currency, provider_ref, product_type) VALUES ($1, $2, $3, 1000, 'INR', $4, 'gift') RETURNING id::text`,
			w.org, w.buyer, w.course, ref)
		w.tx(func(tx pgx.Tx) error {
			return w.svc.AddGiftTx(ctx, tx, purchaseID, w.org, w.course, GiftInput{RecipientEmail: "friend@x.test"})
		})
		w.scan(&code, `SELECT code FROM gifts WHERE purchase_id = $1`, purchaseID)
		return purchaseID, code
	}
	enrolled := map[string]bool{}
	var mu sync.Mutex
	enroll := func(_ context.Context, _ pgx.Tx, userID, _ string) (bool, error) {
		mu.Lock()
		defer mu.Unlock()
		if enrolled[userID] {
			return false, nil
		}
		enrolled[userID] = true
		return true, nil
	}

	id, code := gift("g1")
	if _, err := w.svc.RedeemGift(ctx, w.org, w.partner, code, enroll); !errors.Is(err, ErrGiftInvalid) {
		t.Fatalf("an unpaid gift was redeemed: %v", err)
	}
	w.tx(func(tx pgx.Tx) error { return w.svc.CompletedTx(ctx, tx, id) })
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, user := range []string{w.partner, w.teacher} {
		wg.Go(func() {
			_, err := w.svc.RedeemGift(ctx, w.org, user, code, enroll)
			results <- err
		})
	}
	wg.Wait()
	close(results)
	won := 0
	for err := range results {
		if err == nil {
			won++
		}
	}
	if won != 1 || len(enrolled) != 1 {
		t.Fatalf("%d people redeemed one gift", won)
	}

	id, code = gift("g2")
	w.tx(func(tx pgx.Tx) error { return w.svc.CompletedTx(ctx, tx, id) })
	for user := range enrolled {
		if _, err := w.svc.RedeemGift(ctx, w.org, user, code, enroll); !errors.Is(err, ErrAlreadyOwned) {
			t.Fatalf("an owner used up a gift: %v", err)
		}
	}
	w.tx(func(tx pgx.Tx) error {
		_, err := w.svc.VoidGiftTx(ctx, tx, id)
		return err
	})
	if _, err := w.svc.RedeemGift(ctx, w.org, w.buyer, code, enroll); !errors.Is(err, ErrGiftInvalid) {
		t.Fatalf("a refunded gift was redeemed: %v", err)
	}
}
