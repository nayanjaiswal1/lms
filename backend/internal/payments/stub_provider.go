package payments

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type StubProvider struct{}

func NewStubProvider() *StubProvider {
	return &StubProvider{}
}

func (p *StubProvider) Name() string { return "stub" }

func (p *StubProvider) CreateCheckout(ctx context.Context, cp CheckoutParams) (Checkout, error) {
	return Checkout{ProviderRef: "stub_" + uuid.NewString(), RedirectURL: cp.SuccessURL}, nil
}

type stubWebhookBody struct {
	EventID     string `json:"event_id"`
	ProviderRef string `json:"provider_ref"`
	Status      string `json:"status"`
	AmountCents int    `json:"amount_cents"`
	Currency    string `json:"currency"`
	Country     string `json:"payer_country"`

	Subscription *SubscriptionEvent `json:"subscription"`
}

func (p *StubProvider) Refund(ctx context.Context, paymentRef string, amountCents int) error {
	return nil
}

func (p *StubProvider) ParseWebhook(rawBody []byte, h http.Header) (Event, error) {
	return p.ParseStored(rawBody, "")
}

func (p *StubProvider) ParseStored(rawBody []byte, _ string) (Event, error) {
	var body stubWebhookBody
	if err := json.Unmarshal(rawBody, &body); err != nil {
		return Event{}, fmt.Errorf("payments: stub decode webhook body: %w", err)
	}
	if body.EventID != "" && body.Subscription != nil {
		return subscriptionEvent(body.EventID, "stub.subscription", rawBody, *body.Subscription), nil
	}
	if body.EventID == "" || body.ProviderRef == "" {
		return Event{}, ErrInvalidSignature
	}

	status := StatusIgnored
	switch body.Status {
	case "succeeded":
		status = StatusSucceeded
	case "failed":
		status = StatusFailed
	}

	return Event{
		ID:          body.EventID,
		Type:        "stub." + body.Status,
		ProviderRef: body.ProviderRef,
		PaymentRef:  body.ProviderRef,
		Currency:    body.Currency,
		Status:      status,
		AmountCents: body.AmountCents,
		Raw:         rawBody,

		PayerCountry: strings.ToUpper(body.Country),
	}, nil
}
