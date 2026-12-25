package payments

import (
	"context"
	"errors"
	"net/http"
)

type CheckoutParams struct {
	PurchaseID    string
	OrgID         string
	UserID        string
	CourseID      string
	CourseTitle   string
	AmountCents   int
	Currency      string
	CustomerEmail string
	SuccessURL    string
	CancelURL     string

	RequireBillingCountry bool
}

type Checkout struct {
	ProviderRef  string
	RedirectURL  string
	ClientParams map[string]string
}

type EventStatus int

const (
	StatusIgnored EventStatus = iota
	StatusSucceeded
	StatusFailed

	StatusRefunded
)

type Event struct {
	ID          string
	Type        string
	ProviderRef string
	PaymentRef  string
	Currency    string
	Status      EventStatus
	AmountCents int
	Raw         []byte

	AmountIsTotal bool

	PayerCountry string
}

type Provider interface {
	Name() string

	CreateCheckout(ctx context.Context, p CheckoutParams) (Checkout, error)

	ParseWebhook(rawBody []byte, h http.Header) (Event, error)

	Refund(ctx context.Context, paymentRef string, amountCents int) error
}

var (
	ErrUnknownProvider = errors.New("payments: unknown provider")

	ErrInvalidSignature = errors.New("payments: invalid webhook signature")
)

type Replayer interface {
	ParseStored(rawBody []byte, eventID string) (Event, error)
}
