package payments

import (
	"context"
	"errors"
	"time"
)

const (
	SubIncomplete = "incomplete"
	SubTrialing   = "trialing"
	SubActive     = "active"
	SubPastDue    = "past_due"
	SubCanceled   = "canceled"

	IntervalMonth = "month"
	IntervalYear  = "year"
)

var (
	ErrUnsupportedAction = errors.New("payments: the gateway does not support this action")
	ErrPaymentDeclined   = errors.New("payments: the payment was declined")
	ErrInvalidPrice      = errors.New("payments: not a monthly or yearly price")
)

type ChangeTiming int

const (
	ChangeNow ChangeTiming = iota
	ChangeAtRenewal
	ChangeUndo
)

type RecurringPrice struct {
	Interval    string
	Currency    string
	AmountCents int
}

type SubscriptionParams struct {
	SubscriptionID string
	PriceRef       string
	Interval       string
	PlanName       string
	TrialDays      int
	CustomerRef    string
	CustomerEmail  string
	SuccessURL     string
	CancelURL      string
}

type SubscriptionSnapshot struct {
	PriceRef          string
	PeriodStart       *time.Time
	PeriodEnd         *time.Time
	TrialEnd          *time.Time
	CancelAtPeriodEnd *bool
}

type SubscriptionInvoice struct {
	Ref         string
	PaymentRef  string
	AmountCents int
	Currency    string
}

type SubscriptionEvent struct {
	Ref         string
	LocalID     string
	CustomerRef string
	At          time.Time
	Status      string
	Snapshot    *SubscriptionSnapshot
	Invoice     *SubscriptionInvoice
}

func (e SubscriptionEvent) LinksPaymentOnly() bool {
	return e.Ref == "" && e.LocalID == "" && e.Invoice != nil
}

type SubscriptionProvider interface {
	Provider

	SelfService() bool

	Price(ctx context.Context, priceRef string) (RecurringPrice, error)

	StartSubscription(ctx context.Context, p SubscriptionParams) (Checkout, error)

	ChangeSubscription(ctx context.Context, ref, priceRef, interval string, when ChangeTiming) error

	CancelSubscription(ctx context.Context, ref string, atPeriodEnd bool) error

	ResumeSubscription(ctx context.Context, ref string) error

	Subscription(ctx context.Context, ref string) (SubscriptionEvent, error)

	PortalURL(ctx context.Context, customerRef, returnURL string) (string, error)
}

func (r *Registry) Subscriptions(name string) (SubscriptionProvider, error) {
	p, err := r.Get(name)
	if err != nil {
		return nil, err
	}
	sp, ok := p.(SubscriptionProvider)
	if !ok {
		return nil, ErrUnsupportedAction
	}
	return sp, nil
}

func unixPtr(sec int64) *time.Time {
	if sec <= 0 {
		return nil
	}
	t := time.Unix(sec, 0).UTC()
	return &t
}
