package payments

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stripe/stripe-go/v82"
)

func stripeSub(t *testing.T, eventType, object string) Event {
	t.Helper()
	var event stripe.Event
	if err := json.Unmarshal([]byte(`{"id":"evt_1","type":"`+eventType+`","created":1700000000,"data":{"object":`+object+`}}`), &event); err != nil {
		t.Fatal(err)
	}
	ev, err := normalizeStripe(event, []byte("raw"))
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestStripeSubscriptionEvents(t *testing.T) {
	const items = `"items":{"data":[{"id":"si_1","price":{"id":"price_1"},"current_period_start":1700000000,"current_period_end":1702592000}]}`
	ev := stripeSub(t, "customer.subscription.updated", `{"id":"sub_1","object":"subscription","status":"unpaid","customer":"cus_1","cancel_at":1702592000,"metadata":{"subscription_id":"local"},`+items+`}`)
	sub := ev.Subscription
	if ev.Status != StatusSubscription || sub.Ref != "sub_1" || sub.LocalID != "local" || sub.CustomerRef != "cus_1" || sub.Status != SubPastDue ||
		sub.Snapshot.PriceRef != "price_1" || sub.Snapshot.PeriodEnd.Unix() != 1702592000 || !*sub.Snapshot.CancelAtPeriodEnd || sub.At.Unix() != 1700000000 {
		t.Fatalf("subscription = %+v %+v", sub, sub.Snapshot)
	}
	old := stripeSub(t, "customer.subscription.updated", `{"id":"sub_1","status":"active","current_period_start":1700000000,"current_period_end":1702592000,"items":{"data":[{"id":"si_1","price":{"id":"price_1"}}]}}`)
	if old.Subscription.Snapshot.PeriodEnd == nil || old.Subscription.Snapshot.PeriodEnd.Unix() != 1702592000 {
		t.Fatalf("old API version period = %+v", old.Subscription.Snapshot)
	}

	const parent = `"parent":{"type":"subscription_details","subscription_details":{"subscription":"sub_1","metadata":{"subscription_id":"local"}}}`
	paid := stripeSub(t, "invoice.paid", `{"id":"in_1","amount_paid":49900,"currency":"inr",`+parent+`}`).Subscription
	if paid.Status != SubActive || paid.Invoice.AmountCents != 49900 || paid.Invoice.Currency != "INR" || paid.LocalID != "local" {
		t.Fatalf("invoice.paid = %+v", paid)
	}
	if trial := stripeSub(t, "invoice.paid", `{"id":"in_0","amount_paid":0,"currency":"inr",`+parent+`}`).Subscription; trial.Status != "" || trial.Invoice != nil {
		t.Fatalf("a zero trial invoice must not activate: %+v", trial)
	}
	if failed := stripeSub(t, "invoice.payment_failed", `{"id":"in_2","billing_reason":"subscription_cycle",`+parent+`}`).Subscription; failed.Status != SubPastDue {
		t.Fatalf("invoice.payment_failed = %+v", failed)
	}
	if ev := stripeSub(t, "invoice.payment_failed", `{"id":"in_3","billing_reason":"subscription_update",`+parent+`}`); ev.Status != StatusIgnored {
		t.Fatalf("a declined upgrade must not make the plan past due: %+v", ev)
	}
	if ev := stripeSub(t, "invoice.paid", `{"id":"in_4","amount_paid":100,"currency":"inr"}`); ev.Status != StatusIgnored {
		t.Fatalf("an invoice without a subscription: %+v", ev)
	}
	link := stripeSub(t, "invoice_payment.paid", `{"id":"inpay_1","object":"invoice_payment","amount_paid":100,"invoice":"in_1","payment":{"type":"payment_intent","payment_intent":"pi_1"}}`).Subscription
	if !link.LinksPaymentOnly() || link.Invoice.Ref != "in_1" || link.Invoice.PaymentRef != "pi_1" {
		t.Fatalf("invoice_payment.paid = %+v", link)
	}
	done := stripeSub(t, "checkout.session.completed", `{"id":"cs_1","object":"checkout.session","mode":"subscription","client_reference_id":"local","subscription":"sub_1","customer":"cus_1","payment_status":"paid"}`).Subscription
	if done == nil || done.Ref != "sub_1" || done.LocalID != "local" || done.Status != "" {
		t.Fatalf("checkout.session.completed = %+v", done)
	}
}

func razorpaySub(t *testing.T, body string) Event {
	t.Helper()
	var payload razorpayWebhookPayload
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatal(err)
	}
	return normalizeRazorpay(payload, "evt_1", []byte(body))
}

func TestRazorpaySubscriptionEvents(t *testing.T) {
	charged := razorpaySub(t, `{"event":"subscription.charged","created_at":1700000000,"payload":{
		"subscription":{"entity":{"id":"sub_1","plan_id":"plan_1","status":"active","current_start":1700000000,"current_end":1702592000,"notes":{"subscription_id":"local"}}},
		"payment":{"entity":{"id":"pay_1","invoice_id":"inv_1","amount":49900,"currency":"INR"}}}}`).Subscription
	if charged.Status != SubActive || charged.LocalID != "local" || charged.Invoice.Ref != "inv_1" || charged.Invoice.PaymentRef != "pay_1" || charged.Snapshot.PeriodEnd.Unix() != 1702592000 {
		t.Fatalf("charged = %+v", charged)
	}
	trial := razorpaySub(t, `{"event":"subscription.authenticated","created_at":1700000000,"payload":{"subscription":{"entity":{"id":"sub_1","status":"authenticated","start_at":1701000000,"notes":[]}}}}`).Subscription
	if trial.Status != SubTrialing || trial.Snapshot.TrialEnd.Unix() != 1701000000 || trial.LocalID != "" {
		t.Fatalf("authenticated with a later start = %+v", trial)
	}
	if now := razorpaySub(t, `{"event":"subscription.authenticated","created_at":1700000000,"payload":{"subscription":{"entity":{"id":"sub_1","status":"authenticated","start_at":1700000000}}}}`).Subscription; now.Status != "" {
		t.Fatalf("authenticated without a trial must wait for the charge: %+v", now)
	}
	for status, want := range map[string]string{"halted": SubPastDue, "pending": SubPastDue, "cancelled": SubCanceled, "completed": SubCanceled} {
		if got := razorpaySub(t, `{"event":"subscription.updated","payload":{"subscription":{"entity":{"id":"sub_1","status":"`+status+`"}}}}`).Subscription.Status; got != want {
			t.Errorf("%s = %q, want %q", status, got, want)
		}
	}
	if ev := razorpaySub(t, `{"event":"payment.captured","payload":{"payment":{"entity":{"id":"pay_1","invoice_id":"inv_1","amount":1}}}}`); ev.Status != StatusIgnored {
		t.Fatalf("the payment event of a subscription must be left to subscription.charged: %+v", ev)
	}
}

func recording(t *testing.T, reply string) (*httptest.Server, *[]string) {
	t.Helper()
	calls := &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*calls = append(*calls, r.Method+" "+r.URL.Path+" "+string(body))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv, calls
}

func sent(t *testing.T, calls []string, want ...string) {
	t.Helper()
	last := calls[len(calls)-1]
	for _, w := range want {
		if !strings.Contains(last, w) {
			t.Errorf("request %q lacks %q", last, w)
		}
	}
}

func TestSubscriptionRequests(t *testing.T) {
	ctx := context.Background()
	params := SubscriptionParams{SubscriptionID: "local", PriceRef: "ref_1", Interval: IntervalYear, TrialDays: 7}

	srv, calls := recording(t, `{"id":"sub_1","url":"https://pay.test","items":{"data":[{"id":"si_1"}]},"recurring":{"interval":"month","interval_count":1},"unit_amount":49900,"currency":"inr","active":true}`)
	st := newStripe(srv.URL)
	if co, err := st.StartSubscription(ctx, params); err != nil || co.RedirectURL == "" || co.ProviderRef != "" {
		t.Fatalf("stripe start = %+v, %v", co, err)
	}
	sent(t, *calls, "mode=subscription", "trial_period_days]=7", "metadata][subscription_id]=local")
	if err := st.ChangeSubscription(ctx, "sub_1", "ref_2", IntervalMonth, ChangeNow); err != nil {
		t.Fatal(err)
	}
	sent(t, *calls, "always_invoice", "error_if_incomplete", "si_1", "ref_2")
	if err := st.ChangeSubscription(ctx, "sub_1", "ref_2", IntervalMonth, ChangeAtRenewal); err != nil {
		t.Fatal(err)
	}
	sent(t, *calls, "proration_behavior=none")
	if p, err := st.Price(ctx, "ref_1"); err != nil || p != (RecurringPrice{IntervalMonth, "INR", 49900}) {
		t.Fatalf("stripe price = %+v, %v", p, err)
	}

	srv, calls = recording(t, `{"id":"sub_1","status":"active","period":"yearly","interval":1,"item":{"amount":478800,"currency":"INR"}}`)
	rz := newRazorpay(srv.URL)
	if co, err := rz.StartSubscription(ctx, params); err != nil || co.ProviderRef != "sub_1" || co.ClientParams["subscription_id"] != "sub_1" {
		t.Fatalf("razorpay start = %+v, %v", co, err)
	}
	sent(t, *calls, `"plan_id":"ref_1"`, `"total_count":10`, `"start_at"`, `"subscription_id":"local"`)
	if err := rz.CancelSubscription(ctx, "sub_1", true); err != nil {
		t.Fatal(err)
	}
	sent(t, *calls, "/cancel", `"cancel_at_cycle_end":1`)
	if p, err := rz.Price(ctx, "ref_1"); err != nil || p != (RecurringPrice{IntervalYear, "INR", 478800}) {
		t.Fatalf("razorpay price = %+v, %v", p, err)
	}
}
