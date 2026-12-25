package payments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v82"
)

const metaSubscriptionID = "subscription_id"

func (p *StripeProvider) SelfService() bool { return true }

func (p *StripeProvider) Price(ctx context.Context, priceRef string) (RecurringPrice, error) {
	price, err := p.client.V1Prices.Retrieve(ctx, priceRef, nil)
	if err != nil {
		if stripeCode(err) == stripe.ErrorCodeResourceMissing {
			return RecurringPrice{}, ErrInvalidPrice
		}
		return RecurringPrice{}, fmt.Errorf("payments: stripe price: %w", err)
	}
	if price.Recurring == nil || price.Recurring.IntervalCount != 1 || price.UnitAmount <= 0 || !price.Active {
		return RecurringPrice{}, ErrInvalidPrice
	}
	return recurringPrice(string(price.Recurring.Interval), string(price.Currency), int(price.UnitAmount))
}

func recurringPrice(interval, currency string, amountCents int) (RecurringPrice, error) {
	if interval != IntervalMonth && interval != IntervalYear {
		return RecurringPrice{}, ErrInvalidPrice
	}
	return RecurringPrice{Interval: interval, Currency: strings.ToUpper(currency), AmountCents: amountCents}, nil
}

func (p *StripeProvider) StartSubscription(ctx context.Context, sp SubscriptionParams) (Checkout, error) {
	meta := map[string]string{metaSubscriptionID: sp.SubscriptionID}
	params := &stripe.CheckoutSessionCreateParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		ClientReferenceID: stripe.String(sp.SubscriptionID),
		SuccessURL:        stripe.String(sp.SuccessURL),
		CancelURL:         stripe.String(sp.CancelURL),
		Metadata:          meta,
		LineItems:         []*stripe.CheckoutSessionCreateLineItemParams{{Price: stripe.String(sp.PriceRef), Quantity: stripe.Int64(1)}},
		SubscriptionData:  &stripe.CheckoutSessionCreateSubscriptionDataParams{Metadata: meta},
	}
	if sp.TrialDays > 0 {
		params.SubscriptionData.TrialPeriodDays = stripe.Int64(int64(sp.TrialDays))
	}
	if sp.CustomerRef != "" {
		params.Customer = stripe.String(sp.CustomerRef)
	} else if sp.CustomerEmail != "" {
		params.CustomerEmail = stripe.String(sp.CustomerEmail)
	}
	params.SetIdempotencyKey("subscription_" + sp.SubscriptionID)
	session, err := p.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return Checkout{}, fmt.Errorf("payments: stripe start subscription: %w", err)
	}
	return Checkout{RedirectURL: session.URL}, nil
}

func (p *StripeProvider) ChangeSubscription(ctx context.Context, ref, priceRef, _ string, when ChangeTiming) error {
	sub, err := p.client.V1Subscriptions.Retrieve(ctx, ref, nil)
	if err != nil {
		return fmt.Errorf("payments: stripe subscription: %w", err)
	}
	if sub.Items == nil || len(sub.Items.Data) == 0 {
		return fmt.Errorf("payments: stripe subscription %s has no items", ref)
	}
	params := &stripe.SubscriptionUpdateParams{
		Items:             []*stripe.SubscriptionUpdateItemParams{{ID: stripe.String(sub.Items.Data[0].ID), Price: stripe.String(priceRef)}},
		ProrationBehavior: stripe.String("none"),
	}
	if when == ChangeNow {
		params.ProrationBehavior = stripe.String("always_invoice")
		params.PaymentBehavior = stripe.String("error_if_incomplete")
	}
	if _, err := p.client.V1Subscriptions.Update(ctx, ref, params); err != nil {
		var se *stripe.Error
		if errors.As(err, &se) && se.Type == stripe.ErrorTypeCard {
			return fmt.Errorf("%w: %s", ErrPaymentDeclined, se.Code)
		}
		return fmt.Errorf("payments: stripe change subscription: %w", err)
	}
	return nil
}

func (p *StripeProvider) CancelSubscription(ctx context.Context, ref string, atPeriodEnd bool) error {
	if atPeriodEnd {
		return p.setCancelAtPeriodEnd(ctx, ref, true)
	}
	if _, err := p.client.V1Subscriptions.Cancel(ctx, ref, nil); err != nil && stripeCode(err) != stripe.ErrorCodeResourceMissing {
		return fmt.Errorf("payments: stripe cancel subscription: %w", err)
	}
	return nil
}

func (p *StripeProvider) ResumeSubscription(ctx context.Context, ref string) error {
	return p.setCancelAtPeriodEnd(ctx, ref, false)
}

func (p *StripeProvider) setCancelAtPeriodEnd(ctx context.Context, ref string, cancel bool) error {
	if _, err := p.client.V1Subscriptions.Update(ctx, ref, &stripe.SubscriptionUpdateParams{CancelAtPeriodEnd: stripe.Bool(cancel)}); err != nil {
		return fmt.Errorf("payments: stripe set cancel at period end: %w", err)
	}
	return nil
}

func (p *StripeProvider) Subscription(ctx context.Context, ref string) (SubscriptionEvent, error) {
	sub, err := p.client.V1Subscriptions.Retrieve(ctx, ref, nil)
	if err != nil {
		return SubscriptionEvent{}, fmt.Errorf("payments: stripe subscription: %w", err)
	}
	return stripeSubscriptionEvent(sub, time.Now().Unix(), 0, 0), nil
}

func (p *StripeProvider) PortalURL(ctx context.Context, customerRef, returnURL string) (string, error) {
	s, err := p.client.V1BillingPortalSessions.Create(ctx, &stripe.BillingPortalSessionCreateParams{
		Customer: stripe.String(customerRef), ReturnURL: stripe.String(returnURL),
	})
	if err != nil {
		return "", fmt.Errorf("payments: stripe portal: %w", err)
	}
	return s.URL, nil
}

func stripeCode(err error) stripe.ErrorCode {
	var se *stripe.Error
	if errors.As(err, &se) {
		return se.Code
	}
	return ""
}

func stripeStatus(s stripe.SubscriptionStatus) string {
	switch s {
	case stripe.SubscriptionStatusTrialing:
		return SubTrialing
	case stripe.SubscriptionStatusActive:
		return SubActive
	case stripe.SubscriptionStatusPastDue, stripe.SubscriptionStatusUnpaid, stripe.SubscriptionStatusPaused:
		return SubPastDue
	case stripe.SubscriptionStatusCanceled, stripe.SubscriptionStatusIncompleteExpired:
		return SubCanceled
	}
	return SubIncomplete
}

func stripeSubscriptionEvent(sub *stripe.Subscription, at, periodStart, periodEnd int64) SubscriptionEvent {
	cancels := sub.CancelAtPeriodEnd || sub.CancelAt > 0
	ev := SubscriptionEvent{
		Ref: sub.ID, LocalID: sub.Metadata[metaSubscriptionID], At: time.Unix(at, 0).UTC(), Status: stripeStatus(sub.Status),
		Snapshot: &SubscriptionSnapshot{TrialEnd: unixPtr(sub.TrialEnd), CancelAtPeriodEnd: &cancels},
	}
	if sub.Customer != nil {
		ev.CustomerRef = sub.Customer.ID
	}
	if sub.Items != nil && len(sub.Items.Data) > 0 {
		item := sub.Items.Data[0]
		if item.Price != nil {
			ev.Snapshot.PriceRef = item.Price.ID
		}
		if item.CurrentPeriodEnd > 0 {
			periodStart, periodEnd = item.CurrentPeriodStart, item.CurrentPeriodEnd
		}
	}
	ev.Snapshot.PeriodStart, ev.Snapshot.PeriodEnd = unixPtr(periodStart), unixPtr(periodEnd)
	return ev
}

func decodeStripeObject(event stripe.Event, dst ...any) error {
	raw, err := json.Marshal(event.Data.Object)
	if err != nil {
		return fmt.Errorf("payments: stripe encode %s: %w", event.Type, err)
	}
	for _, d := range dst {
		if err := json.Unmarshal(raw, d); err != nil {
			return fmt.Errorf("payments: stripe decode %s: %w", event.Type, err)
		}
	}
	return nil
}

func parseStripeSubscription(event stripe.Event, rawBody []byte) (Event, error) {
	var sub stripe.Subscription
	var legacy struct {
		Start int64 `json:"current_period_start"`
		End   int64 `json:"current_period_end"`
	}
	if err := decodeStripeObject(event, &sub, &legacy); err != nil {
		return Event{}, err
	}
	return subscriptionEvent(event.ID, string(event.Type), rawBody, stripeSubscriptionEvent(&sub, event.Created, legacy.Start, legacy.End)), nil
}

func parseStripeInvoice(event stripe.Event, rawBody []byte) (Event, error) {
	var inv stripe.Invoice
	var legacy struct {
		Subscription        *stripe.Subscription  `json:"subscription"`
		PaymentIntent       *stripe.PaymentIntent `json:"payment_intent"`
		SubscriptionDetails struct {
			Metadata map[string]string `json:"metadata"`
		} `json:"subscription_details"`
	}
	if err := decodeStripeObject(event, &inv, &legacy); err != nil {
		return Event{}, err
	}
	sub, meta := legacy.Subscription, legacy.SubscriptionDetails.Metadata
	if inv.Parent != nil && inv.Parent.SubscriptionDetails != nil {
		sub, meta = inv.Parent.SubscriptionDetails.Subscription, inv.Parent.SubscriptionDetails.Metadata
	}
	failedChange := event.Type == stripe.EventTypeInvoicePaymentFailed && inv.BillingReason == stripe.InvoiceBillingReasonSubscriptionUpdate
	if sub == nil || sub.ID == "" || failedChange {
		return Event{ID: event.ID, Type: string(event.Type), Status: StatusIgnored, Raw: rawBody}, nil
	}
	ev := SubscriptionEvent{Ref: sub.ID, LocalID: meta[metaSubscriptionID], At: time.Unix(event.Created, 0).UTC()}
	if inv.Customer != nil {
		ev.CustomerRef = inv.Customer.ID
	}
	switch {
	case event.Type == stripe.EventTypeInvoicePaymentFailed:
		ev.Status = SubPastDue
	case inv.AmountPaid > 0:
		ev.Status = SubActive
		ev.Invoice = &SubscriptionInvoice{Ref: inv.ID, AmountCents: int(inv.AmountPaid), Currency: strings.ToUpper(string(inv.Currency))}
		if legacy.PaymentIntent != nil {
			ev.Invoice.PaymentRef = legacy.PaymentIntent.ID
		}
	}
	return subscriptionEvent(event.ID, string(event.Type), rawBody, ev), nil
}

func parseStripeInvoicePayment(event stripe.Event, rawBody []byte) (Event, error) {
	var ip stripe.InvoicePayment
	if err := decodeStripeObject(event, &ip); err != nil {
		return Event{}, err
	}
	if ip.Invoice == nil || ip.Payment == nil || ip.Payment.PaymentIntent == nil || ip.AmountPaid <= 0 {
		return Event{ID: event.ID, Type: string(event.Type), Status: StatusIgnored, Raw: rawBody}, nil
	}
	return subscriptionEvent(event.ID, string(event.Type), rawBody, SubscriptionEvent{
		At:      time.Unix(event.Created, 0).UTC(),
		Invoice: &SubscriptionInvoice{Ref: ip.Invoice.ID, PaymentRef: ip.Payment.PaymentIntent.ID},
	}), nil
}

func stripeSubscriptionCheckout(event stripe.Event, session *stripe.CheckoutSession, rawBody []byte) Event {
	if session.Subscription == nil || event.Type != stripe.EventTypeCheckoutSessionCompleted {
		return Event{ID: event.ID, Type: string(event.Type), ProviderRef: session.ID, Status: StatusIgnored, Raw: rawBody}
	}
	ev := SubscriptionEvent{Ref: session.Subscription.ID, LocalID: session.ClientReferenceID, At: time.Unix(event.Created, 0).UTC()}
	if session.Customer != nil {
		ev.CustomerRef = session.Customer.ID
	}
	return subscriptionEvent(event.ID, string(event.Type), rawBody, ev)
}
