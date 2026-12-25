package payments

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const (
	razorpayMonthlyCycles = 120
	razorpayYearlyCycles  = 10

	razorpayCheckoutLife = 24 * time.Hour
	razorpayTrialSlack   = time.Minute
)

type razorpaySubscription struct {
	ID           string          `json:"id"`
	PlanID       string          `json:"plan_id"`
	CustomerID   string          `json:"customer_id"`
	Status       string          `json:"status"`
	CurrentStart int64           `json:"current_start"`
	CurrentEnd   int64           `json:"current_end"`
	StartAt      int64           `json:"start_at"`
	Notes        json.RawMessage `json:"notes"`
}

func razorpayCycles(interval string) int {
	if interval == IntervalYear {
		return razorpayYearlyCycles
	}
	return razorpayMonthlyCycles
}

func (p *RazorpayProvider) SelfService() bool { return false }

func (p *RazorpayProvider) Price(_ context.Context, priceRef string) (RecurringPrice, error) {
	resp, err := p.client.Plan.Fetch(priceRef, nil, nil)
	if err != nil {
		return RecurringPrice{}, fmt.Errorf("payments: razorpay plan: %w", err)
	}
	var plan struct {
		Period   string `json:"period"`
		Interval int    `json:"interval"`
		Item     struct {
			Amount   int    `json:"amount"`
			Currency string `json:"currency"`
		} `json:"item"`
	}
	if err := remarshal(resp, &plan); err != nil {
		return RecurringPrice{}, err
	}
	if plan.Interval != 1 || plan.Item.Amount <= 0 {
		return RecurringPrice{}, ErrInvalidPrice
	}
	return recurringPrice(strings.TrimSuffix(plan.Period, "ly"), plan.Item.Currency, plan.Item.Amount)
}

func (p *RazorpayProvider) StartSubscription(_ context.Context, sp SubscriptionParams) (Checkout, error) {
	now := time.Now()
	data := map[string]interface{}{
		"plan_id":         sp.PriceRef,
		"total_count":     razorpayCycles(sp.Interval),
		"quantity":        1,
		"customer_notify": 1,
		"expire_by":       now.Add(razorpayCheckoutLife).Unix(),
		"notes":           map[string]interface{}{metaSubscriptionID: sp.SubscriptionID},
	}
	if sp.TrialDays > 0 {
		data["start_at"] = now.AddDate(0, 0, sp.TrialDays).Unix()
	}
	resp, err := p.client.Subscription.Create(data, nil)
	if err != nil {
		return Checkout{}, fmt.Errorf("payments: razorpay start subscription: %w", err)
	}
	id, _ := resp["id"].(string)
	if id == "" {
		return Checkout{}, fmt.Errorf("payments: razorpay start subscription: response missing id")
	}
	return Checkout{ProviderRef: id, ClientParams: map[string]string{
		"key_id": p.keyID, "subscription_id": id, "name": sp.PlanName, "prefill_email": sp.CustomerEmail,
	}}, nil
}

func (p *RazorpayProvider) ChangeSubscription(_ context.Context, ref, priceRef, interval string, when ChangeTiming) error {
	if when == ChangeUndo {
		if _, err := p.client.Subscription.CancelScheduledChanges(ref, nil, nil); err != nil {
			return fmt.Errorf("payments: razorpay undo change: %w", err)
		}
		return nil
	}
	data := map[string]interface{}{"plan_id": priceRef, "schedule_change_at": "cycle_end", "customer_notify": 1}
	if when == ChangeNow {
		data["schedule_change_at"] = "now"
		data["remaining_count"] = razorpayCycles(interval)
	}
	if _, err := p.client.Subscription.Update(ref, data, nil); err != nil {
		return fmt.Errorf("payments: razorpay change subscription: %w", err)
	}
	return nil
}

func (p *RazorpayProvider) CancelSubscription(ctx context.Context, ref string, atPeriodEnd bool) error {
	if atPeriodEnd {
		ev, err := p.Subscription(ctx, ref)
		if err != nil {
			return err
		}
		atPeriodEnd = ev.Status != SubTrialing
	}
	when := 0
	if atPeriodEnd {
		when = 1
	}
	if _, err := p.client.Subscription.Cancel(ref, map[string]interface{}{"cancel_at_cycle_end": when}, nil); err != nil {
		return fmt.Errorf("payments: razorpay cancel subscription: %w", err)
	}
	return nil
}

func (p *RazorpayProvider) ResumeSubscription(context.Context, string) error {
	return ErrUnsupportedAction
}

func (p *RazorpayProvider) PortalURL(context.Context, string, string) (string, error) {
	return "", ErrUnsupportedAction
}

func (p *RazorpayProvider) Subscription(_ context.Context, ref string) (SubscriptionEvent, error) {
	resp, err := p.client.Subscription.Fetch(ref, nil, nil)
	if err != nil {
		return SubscriptionEvent{}, fmt.Errorf("payments: razorpay subscription: %w", err)
	}
	var sub razorpaySubscription
	if err := remarshal(resp, &sub); err != nil {
		return SubscriptionEvent{}, err
	}
	return sub.event(time.Now()), nil
}

func remarshal(in map[string]interface{}, out any) error {
	raw, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("payments: razorpay encode response: %w", err)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("payments: razorpay decode response: %w", err)
	}
	return nil
}

func (s razorpaySubscription) event(at time.Time) SubscriptionEvent {
	ev := SubscriptionEvent{Ref: s.ID, LocalID: s.localID(), CustomerRef: s.CustomerID, At: at.UTC(), Snapshot: &SubscriptionSnapshot{PriceRef: s.PlanID}}
	ev.Snapshot.PeriodStart, ev.Snapshot.PeriodEnd = unixPtr(s.CurrentStart), unixPtr(s.CurrentEnd)
	switch s.Status {
	case "authenticated":
		if start := unixPtr(s.StartAt); start != nil && start.After(at.Add(razorpayTrialSlack)) {
			ev.Status = SubTrialing
			ev.Snapshot.TrialEnd, ev.Snapshot.PeriodEnd = start, start
		}
	case "active":
		ev.Status = SubActive
	case "pending", "halted", "paused":
		ev.Status = SubPastDue
	case "cancelled", "completed", "expired":
		ev.Status = SubCanceled
	}
	return ev
}

func (s razorpaySubscription) localID() string {
	var notes map[string]any
	if json.Unmarshal(s.Notes, &notes) != nil {
		return ""
	}
	id, _ := notes[metaSubscriptionID].(string)
	return id
}

func normalizeRazorpaySubscription(payload razorpayWebhookPayload, eventID string, rawBody []byte) Event {
	ev := payload.Payload.Subscription.Entity.event(time.Unix(payload.CreatedAt, 0))
	if pay := payload.Payload.Payment.Entity; payload.Event == "subscription.charged" && pay.ID != "" && pay.Amount > 0 {
		ref := pay.InvoiceID
		if ref == "" {
			ref = pay.ID
		}
		ev.Invoice = &SubscriptionInvoice{Ref: ref, PaymentRef: pay.ID, AmountCents: pay.Amount, Currency: strings.ToUpper(pay.Currency)}
	}
	return subscriptionEvent(eventID, payload.Event, rawBody, ev)
}
