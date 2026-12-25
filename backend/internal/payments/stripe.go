package payments

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

type StripeProvider struct {
	client        *stripe.Client
	webhookSecret string
}

func NewStripeProvider(secretKey, webhookSecret string) *StripeProvider {
	return &StripeProvider{client: stripe.NewClient(secretKey), webhookSecret: webhookSecret}
}

func (p *StripeProvider) Name() string { return "stripe" }

func (p *StripeProvider) CreateCheckout(ctx context.Context, cp CheckoutParams) (Checkout, error) {
	params := &stripe.CheckoutSessionCreateParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModePayment)),
		ClientReferenceID: stripe.String(cp.PurchaseID),
		SuccessURL:        stripe.String(cp.SuccessURL),
		CancelURL:         stripe.String(cp.CancelURL),
		Metadata: map[string]string{
			"purchase_id": cp.PurchaseID,
			"org_id":      cp.OrgID,
			"user_id":     cp.UserID,
			"course_id":   cp.CourseID,
		},
		PaymentIntentData: &stripe.CheckoutSessionCreatePaymentIntentDataParams{
			Metadata: map[string]string{
				"purchase_id": cp.PurchaseID,
				"org_id":      cp.OrgID,
				"user_id":     cp.UserID,
				"course_id":   cp.CourseID,
			},
		},
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{
				Quantity: stripe.Int64(1),
				PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
					Currency:   stripe.String(cp.Currency),
					UnitAmount: stripe.Int64(int64(cp.AmountCents)),
					ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{
						Name: stripe.String(cp.CourseTitle),
					},
				},
			},
		},
	}

	if cp.CustomerEmail != "" {
		params.CustomerEmail = stripe.String(cp.CustomerEmail)
	}
	if cp.RequireBillingCountry {
		params.BillingAddressCollection = stripe.String(string(stripe.CheckoutSessionBillingAddressCollectionRequired))
	}

	params.SetIdempotencyKey("checkout_" + cp.PurchaseID)

	session, err := p.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return Checkout{}, fmt.Errorf("payments: stripe create checkout session: %w", err)
	}
	return Checkout{ProviderRef: session.ID, RedirectURL: session.URL}, nil
}

func (p *StripeProvider) ParseWebhook(rawBody []byte, h http.Header) (Event, error) {
	event, err := webhook.ConstructEventWithOptions(rawBody, h.Get("Stripe-Signature"), p.webhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		return Event{}, ErrInvalidSignature
	}
	return normalizeStripe(event, rawBody)
}

func (p *StripeProvider) ParseStored(rawBody []byte, _ string) (Event, error) {
	var event stripe.Event
	if err := json.Unmarshal(rawBody, &event); err != nil {
		return Event{}, fmt.Errorf("payments: stripe decode stored payload: %w", err)
	}
	return normalizeStripe(event, rawBody)
}

func normalizeStripe(event stripe.Event, rawBody []byte) (Event, error) {
	switch event.Type {
	case stripe.EventTypeCheckoutSessionCompleted, stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded:
		session, err := decodeCheckoutSession(event.Data.Object)
		if err != nil {
			return Event{}, fmt.Errorf("payments: stripe decode checkout session: %w", err)
		}
		if session.Mode == stripe.CheckoutSessionModeSubscription {
			return stripeSubscriptionCheckout(event, session, rawBody), nil
		}

		if session.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
			return Event{ID: event.ID, Type: string(event.Type), ProviderRef: session.ID, Status: StatusIgnored, Raw: rawBody}, nil
		}
		var paymentRef, payerCountry string
		if session.PaymentIntent != nil {
			paymentRef = session.PaymentIntent.ID
		}
		if session.CustomerDetails != nil && session.CustomerDetails.Address != nil {
			payerCountry = strings.ToUpper(session.CustomerDetails.Address.Country)
		}
		return Event{
			PayerCountry: payerCountry,
			ID:           event.ID,
			Type:         string(event.Type),
			ProviderRef:  session.ID,
			PaymentRef:   paymentRef,
			Currency:     string(session.Currency),
			Status:       StatusSucceeded,
			AmountCents:  int(session.AmountTotal),
			Raw:          rawBody,
		}, nil

	case stripe.EventTypeCheckoutSessionExpired, stripe.EventTypeCheckoutSessionAsyncPaymentFailed:
		session, err := decodeCheckoutSession(event.Data.Object)
		if err != nil {
			return Event{}, fmt.Errorf("payments: stripe decode checkout session: %w", err)
		}
		if session.Mode == stripe.CheckoutSessionModeSubscription {
			return stripeSubscriptionCheckout(event, session, rawBody), nil
		}
		return Event{ID: event.ID, Type: string(event.Type), ProviderRef: session.ID, Status: StatusFailed, Raw: rawBody}, nil

	case stripe.EventTypeChargeRefunded, stripe.EventTypeChargeDisputeCreated:
		return parseStripeReversal(event, rawBody)

	case stripe.EventTypeCustomerSubscriptionCreated, stripe.EventTypeCustomerSubscriptionUpdated,
		stripe.EventTypeCustomerSubscriptionDeleted, stripe.EventTypeCustomerSubscriptionTrialWillEnd,
		stripe.EventTypeCustomerSubscriptionPaused, stripe.EventTypeCustomerSubscriptionResumed:
		return parseStripeSubscription(event, rawBody)

	case stripe.EventTypeInvoicePaid, stripe.EventTypeInvoicePaymentFailed:
		return parseStripeInvoice(event, rawBody)

	case stripe.EventTypeInvoicePaymentPaid:
		return parseStripeInvoicePayment(event, rawBody)

	default:
		return Event{ID: event.ID, Type: string(event.Type), Status: StatusIgnored, Raw: rawBody}, nil
	}
}

func parseStripeReversal(event stripe.Event, rawBody []byte) (Event, error) {
	raw, err := json.Marshal(event.Data.Object)
	if err != nil {
		return Event{}, fmt.Errorf("payments: stripe encode reversal object: %w", err)
	}
	ev := Event{ID: event.ID, Type: string(event.Type), Status: StatusRefunded, Raw: rawBody}
	if event.Type == stripe.EventTypeChargeRefunded {
		var ch stripe.Charge
		if err := json.Unmarshal(raw, &ch); err != nil {
			return Event{}, fmt.Errorf("payments: stripe decode charge: %w", err)
		}
		if ch.PaymentIntent != nil {
			ev.PaymentRef = ch.PaymentIntent.ID
		}
		ev.AmountCents, ev.AmountIsTotal = int(ch.AmountRefunded), true
		ev.Currency = string(ch.Currency)
		return ev, nil
	}
	var d stripe.Dispute
	if err := json.Unmarshal(raw, &d); err != nil {
		return Event{}, fmt.Errorf("payments: stripe decode dispute: %w", err)
	}
	if d.PaymentIntent != nil {
		ev.PaymentRef = d.PaymentIntent.ID
	}
	return ev, nil
}

func (p *StripeProvider) Refund(ctx context.Context, paymentRef string, _ int) error {
	params := &stripe.RefundCreateParams{PaymentIntent: stripe.String(paymentRef)}
	params.SetIdempotencyKey("refund-" + paymentRef)
	if _, err := p.client.V1Refunds.Create(ctx, params); err != nil {
		return fmt.Errorf("payments: stripe refund: %w", err)
	}
	return nil
}

func decodeCheckoutSession(obj map[string]interface{}) (*stripe.CheckoutSession, error) {
	raw, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	var session stripe.CheckoutSession
	if err := json.Unmarshal(raw, &session); err != nil {
		return nil, err
	}
	return &session, nil
}
