package payments

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (p *StubProvider) SelfService() bool { return true }

func (p *StubProvider) Price(_ context.Context, priceRef string) (RecurringPrice, error) {
	parts := strings.Split(priceRef, "_")
	if len(parts) < 3 {
		return RecurringPrice{}, ErrInvalidPrice
	}
	amount, err := strconv.Atoi(parts[1])
	if err != nil || amount <= 0 || !currencyCode.MatchString(strings.ToUpper(parts[2])) {
		return RecurringPrice{}, ErrInvalidPrice
	}
	return recurringPrice(parts[0], parts[2], amount)
}

func (p *StubProvider) StartSubscription(_ context.Context, sp SubscriptionParams) (Checkout, error) {
	return Checkout{ProviderRef: "stubsub_" + uuid.NewString(), RedirectURL: sp.SuccessURL}, nil
}

func (p *StubProvider) ChangeSubscription(context.Context, string, string, string, ChangeTiming) error {
	return nil
}

func (p *StubProvider) CancelSubscription(context.Context, string, bool) error { return nil }

func (p *StubProvider) ResumeSubscription(context.Context, string) error { return nil }

func (p *StubProvider) Subscription(_ context.Context, ref string) (SubscriptionEvent, error) {
	return SubscriptionEvent{Ref: ref, At: time.Now().UTC()}, nil
}

func (p *StubProvider) PortalURL(_ context.Context, _, returnURL string) (string, error) {
	return returnURL, nil
}
