package subscriptions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/pricing"
)

var (
	ErrNotOnSale         = errors.New("subscriptions: this plan is not on sale")
	ErrAlreadySubscribed = errors.New("subscriptions: the account already has a subscription")
	ErrAlreadyOnPlan     = errors.New("subscriptions: the account is already on this plan or a higher one")
	ErrNoSubscription    = errors.New("subscriptions: no subscription")
	ErrCannotChange      = errors.New("subscriptions: this change is not possible now")
	ErrWrongAccount      = errors.New("subscriptions: personal plans are not sold inside an organization")
	ErrGateway           = errors.New("subscriptions: the payment gateway failed")
)

type Account struct {
	Kind string
	ID   string
}

func (a Account) audience() string {
	if a.Kind == accountOrg {
		return pricing.AudienceOrg
	}
	return pricing.AudienceIndividual
}

type Service struct {
	pool         *pgxpool.Pool
	providers    *payments.Registry
	currency     string
	frontendURL  string
	defaultOrgID string
}

func NewService(pool *pgxpool.Pool, providers *payments.Registry, currency, frontendURL, defaultOrgID string) *Service {
	return &Service{pool: pool, providers: providers, currency: currency, frontendURL: frontendURL, defaultOrgID: defaultOrgID}
}

func (s *Service) pageURL(a Account, checkout string) string {
	path := "/billing"
	if a.Kind == accountOrg {
		path = "/org/settings/usage"
	}
	if checkout != "" {
		path += "?checkout=" + url.QueryEscape(checkout)
	}
	return s.frontendURL + path
}

type Offer struct {
	TierID      string `json:"tier_id"`
	TierName    string `json:"tier_name"`
	Interval    string `json:"interval"`
	Currency    string `json:"currency"`
	AmountCents int    `json:"amount_cents"`
	TrialDays   int    `json:"trial_days"`
}

func (p price) offer() Offer {
	return Offer{TierID: p.TierID, TierName: p.TierName, Interval: p.Interval, Currency: p.Currency, AmountCents: p.AmountCents, TrialDays: p.TrialDays}
}

func (s *Service) Offers(ctx context.Context, audience string) ([]Offer, error) {
	prices, _, err := s.pickOffers(ctx, "", audience)
	out := make([]Offer, 0, len(prices))
	for _, p := range prices {
		out = append(out, p.offer())
	}
	return out, err
}

type ChangeOption struct {
	Offer
	Now bool `json:"now"`
}

type View struct {
	Offer
	Status            string         `json:"status"`
	PeriodEnd         *time.Time     `json:"period_end"`
	TrialEnd          *time.Time     `json:"trial_end"`
	AccessUntil       *time.Time     `json:"access_until"`
	CancelAtPeriodEnd bool           `json:"cancel_at_period_end"`
	Pending           *Offer         `json:"pending"`
	CanResume         bool           `json:"can_resume"`
	CanManage         bool           `json:"can_manage"`
	Changes           []ChangeOption `json:"changes"`
}

type Overview struct {
	Subscription *View   `json:"subscription"`
	Offers       []Offer `json:"offers"`
}

func (s *Service) Overview(ctx context.Context, a Account, userID string, sellable bool) (Overview, error) {
	out := Overview{Offers: []Offer{}}
	sub, found, err := s.live(ctx, s.pool, a)
	if err != nil {
		return out, err
	}
	if found {
		out.Subscription, err = s.view(ctx, sub)
		return out, err
	}
	if !sellable {
		return out, nil
	}
	offers, _, err := s.pickOffers(ctx, userID, a.audience())
	if err != nil {
		return out, err
	}
	position, trialUsed, err := s.accountState(ctx, a)
	if err != nil {
		return out, err
	}
	for _, p := range offers {
		if p.Position <= position {
			continue
		}
		if trialUsed {
			p.TrialDays = 0
		}
		out.Offers = append(out.Offers, p.offer())
	}
	return out, nil
}

func (s *Service) accountState(ctx context.Context, a Account) (position int, trialUsed bool, err error) {
	table := "users"
	if a.Kind == accountOrg {
		table = "organizations"
	}
	if err := s.pool.QueryRow(ctx, `SELECT pt.position::int, EXISTS (SELECT 1 FROM subscriptions s WHERE `+accountSQL+` AND s.trial_end IS NOT NULL) FROM `+table+` t JOIN pricing_tiers pt ON pt.id = t.tier_id WHERE t.id = $1::uuid`,
		a.ID, a.Kind).Scan(&position, &trialUsed); err != nil {
		return 0, false, fmt.Errorf("subscriptions: account state: %w", err)
	}
	return position, trialUsed, nil
}

func (s *Service) view(ctx context.Context, sub subscription) (*View, error) {
	cur, err := priceByID(ctx, s.pool, sub.PriceID)
	if err != nil {
		return nil, err
	}
	cfg, err := s.Settings(ctx)
	if err != nil {
		return nil, err
	}
	v := &View{
		Offer: cur.offer(), Status: sub.Status, PeriodEnd: sub.PeriodEnd, TrialEnd: sub.TrialEnd,
		CancelAtPeriodEnd: sub.CancelAtPeriodEnd, Changes: []ChangeOption{},
	}
	if sub.PastDueSince != nil {
		until := sub.PastDueSince.Add(cfg.grace())
		v.AccessUntil = &until
	}
	gateway, err := s.providers.Subscriptions(sub.Provider)
	if err != nil {
		slog.WarnContext(ctx, "subscriptions: gateway of a live subscription is not configured", "provider", sub.Provider)
		return v, nil
	}
	v.CanResume = sub.CancelAtPeriodEnd && gateway.SelfService()
	v.CanManage = sub.CustomerRef != nil && gateway.SelfService()
	if sub.PendingPriceID != nil {
		next, err := priceByID(ctx, s.pool, *sub.PendingPriceID)
		if err != nil {
			return nil, err
		}
		offer := next.offer()
		v.Pending = &offer
	}
	if !cfg.Enabled || !changeable(sub) {
		return v, nil
	}
	options, err := s.changeTargets(ctx, cur)
	if err != nil {
		return nil, err
	}
	for _, p := range options {
		if when, ok := changeTiming(cur, p); ok {
			v.Changes = append(v.Changes, ChangeOption{Offer: p.offer(), Now: when == payments.ChangeNow})
		}
	}
	return v, nil
}

func (s *Service) changeTargets(ctx context.Context, cur price) ([]price, error) {
	return many[price](ctx, s.pool, priceSQL+`WHERE p.active AND p.provider = $1 AND p.currency = $2 AND t.audience = $3 ORDER BY t.position, p.billing_interval`,
		cur.Provider, cur.Currency, cur.Audience)
}

func changeable(sub subscription) bool {
	return (sub.Status == payments.SubActive || sub.Status == payments.SubTrialing) && !sub.CancelAtPeriodEnd && sub.PendingPriceID == nil
}

type Choice struct {
	TierID   string `json:"tier_id"`
	Interval string `json:"interval"`
	Currency string `json:"currency"`
}

type CheckoutResult struct {
	Provider     string            `json:"provider"`
	RedirectURL  string            `json:"redirect_url,omitempty"`
	ClientParams map[string]string `json:"client_params,omitempty"`
}

func (s *Service) Checkout(ctx context.Context, a Account, actor Actor, in Choice) (CheckoutResult, error) {
	_, byKey, err := s.pickOffers(ctx, actor.UserID, a.audience())
	if err != nil {
		return CheckoutResult{}, err
	}
	prices := byKey[in.TierID+"/"+in.Interval]
	if len(prices) == 0 || prices[0].Currency != in.Currency {
		return CheckoutResult{}, ErrNotOnSale
	}
	if _, found, err := s.live(ctx, s.pool, a); err != nil {
		return CheckoutResult{}, err
	} else if found {
		return CheckoutResult{}, ErrAlreadySubscribed
	}
	position, trialUsed, err := s.accountState(ctx, a)
	if err != nil {
		return CheckoutResult{}, err
	}
	if prices[0].Position <= position {
		return CheckoutResult{}, ErrAlreadyOnPlan
	}
	trialDays := prices[0].TrialDays
	if trialUsed {
		trialDays = 0
	}

	var id, email string
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, actor.UserID).Scan(&email); err != nil {
			return fmt.Errorf("subscriptions: buyer: %w", err)
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO subscriptions (user_id, org_id, price_id, provider)
			 VALUES (CASE WHEN $2 = '`+accountUser+`' THEN $1::uuid END, CASE WHEN $2 = '`+accountOrg+`' THEN $1::uuid END, $3, $4) RETURNING id::text`,
			a.ID, a.Kind, prices[0].ID, prices[0].Provider).Scan(&id); err != nil {
			return fmt.Errorf("subscriptions: create: %w", err)
		}
		return audit(ctx, tx, actor, "subscription.checkout_started", id, in)
	})
	if err != nil {
		return CheckoutResult{}, err
	}

	gateways := make([]payments.SubscriptionProvider, 0, len(prices))
	priceOf := map[string]price{}
	for _, p := range prices {
		gateway, err := s.providers.Subscriptions(p.Provider)
		if err != nil {
			return CheckoutResult{}, err
		}
		gateways, priceOf[p.Provider] = append(gateways, gateway), p
	}
	gateway, checkout, err := payments.TryCheckout(ctx, gateways, func(g payments.SubscriptionProvider) (payments.Checkout, error) {
		p := priceOf[g.Name()]
		customer, err := s.useGateway(ctx, id, a, p)
		if err != nil {
			return payments.Checkout{}, err
		}
		return g.StartSubscription(ctx, payments.SubscriptionParams{
			SubscriptionID: id, PriceRef: p.Ref, Interval: p.Interval, PlanName: p.TierName, TrialDays: trialDays,
			CustomerRef: customer, CustomerEmail: email, SuccessURL: s.pageURL(a, "done"), CancelURL: s.pageURL(a, ""),
		})
	})
	if err != nil {
		if _, dbErr := s.pool.Exec(ctx, `UPDATE subscriptions SET status = '`+statusExpired+`', ended_at = now(), updated_at = now() WHERE id = $1 AND status = 'incomplete'`, id); dbErr != nil {
			slog.ErrorContext(ctx, "subscriptions: could not close a failed checkout", "subscription_id", id, "err", dbErr)
		}
		return CheckoutResult{}, fmt.Errorf("%w: %w", ErrGateway, err)
	}
	if checkout.ProviderRef != "" {
		if _, err := s.pool.Exec(ctx, `UPDATE subscriptions SET provider_ref = $2, updated_at = now() WHERE id = $1 AND provider_ref IS NULL`, id, checkout.ProviderRef); err != nil {
			return CheckoutResult{}, fmt.Errorf("subscriptions: save gateway ref: %w", err)
		}
	}
	return CheckoutResult{Provider: gateway.Name(), RedirectURL: checkout.RedirectURL, ClientParams: checkout.ClientParams}, nil
}

func (s *Service) useGateway(ctx context.Context, id string, a Account, p price) (customerRef string, err error) {
	if err := s.pool.QueryRow(ctx,
		`WITH moved AS (UPDATE subscriptions SET provider = $4, price_id = $5, updated_at = now() WHERE id = $3)
		 SELECT COALESCE((SELECT s.customer_ref FROM subscriptions s WHERE `+accountSQL+` AND s.provider = $4 AND s.customer_ref IS NOT NULL
		                  ORDER BY s.created_at DESC LIMIT 1), '')`,
		a.ID, a.Kind, id, p.Provider, p.ID).Scan(&customerRef); err != nil {
		return "", fmt.Errorf("subscriptions: choose gateway: %w", err)
	}
	return customerRef, nil
}

func (s *Service) current(ctx context.Context, a Account) (subscription, payments.SubscriptionProvider, error) {
	sub, found, err := s.live(ctx, s.pool, a)
	if err != nil {
		return sub, nil, err
	}
	if !found || sub.ProviderRef == nil {
		return sub, nil, ErrNoSubscription
	}
	gateway, err := s.providers.Subscriptions(sub.Provider)
	return sub, gateway, err
}

func gatewayErr(err error) error {
	if err == nil || errors.Is(err, payments.ErrPaymentDeclined) || errors.Is(err, payments.ErrUnsupportedAction) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrGateway, err)
}

func (s *Service) finish(ctx context.Context, actor Actor, sub subscription, action string, detail any) error {
	if err := s.refresh(ctx, sub); err != nil {
		slog.WarnContext(ctx, "subscriptions: refresh after a change failed, the webhook will apply it", "subscription_id", sub.ID, "err", err)
	}
	return audit(ctx, s.pool, actor, action, sub.ID, detail)
}

func (s *Service) Change(ctx context.Context, a Account, actor Actor, in Choice) error {
	sub, gateway, err := s.current(ctx, a)
	if err != nil {
		return err
	}
	cfg, err := s.Settings(ctx)
	if err != nil {
		return err
	}
	if !cfg.Enabled || !changeable(sub) {
		return ErrCannotChange
	}
	cur, err := priceByID(ctx, s.pool, sub.PriceID)
	if err != nil {
		return err
	}
	options, err := s.changeTargets(ctx, cur)
	if err != nil {
		return err
	}
	for _, to := range options {
		if to.TierID != in.TierID || to.Interval != in.Interval {
			continue
		}
		when, ok := changeTiming(cur, to)
		if !ok {
			return ErrCannotChange
		}
		if when == payments.ChangeAtRenewal {
			if err := s.setPending(ctx, sub.ID, &to.ID); err != nil {
				return err
			}
		}
		if err := gateway.ChangeSubscription(ctx, *sub.ProviderRef, to.Ref, to.Interval, when); err != nil {
			if when == payments.ChangeAtRenewal {
				err = errors.Join(err, s.setPending(ctx, sub.ID, nil))
			}
			return gatewayErr(err)
		}
		return s.finish(ctx, actor, sub, "subscription.plan_changed", in)
	}
	return ErrNotOnSale
}

func (s *Service) setPending(ctx context.Context, id string, priceID *string) error {
	return s.edit(ctx, id, func(_ pgx.Tx, sub *subscription) error {
		if priceID != nil && !changeable(*sub) {
			return ErrCannotChange
		}
		sub.PendingPriceID = priceID
		return nil
	})
}

func (s *Service) UndoChange(ctx context.Context, a Account, actor Actor) error {
	sub, gateway, err := s.current(ctx, a)
	if err != nil {
		return err
	}
	if sub.PendingPriceID == nil {
		return ErrCannotChange
	}
	cur, err := priceByID(ctx, s.pool, sub.PriceID)
	if err != nil {
		return err
	}
	if err := gateway.ChangeSubscription(ctx, *sub.ProviderRef, cur.Ref, cur.Interval, payments.ChangeUndo); err != nil {
		return gatewayErr(err)
	}
	if err := s.setPending(ctx, sub.ID, nil); err != nil {
		return err
	}
	return s.finish(ctx, actor, sub, "subscription.change_undone", nil)
}

func (s *Service) Cancel(ctx context.Context, a Account, actor Actor, now bool) error {
	sub, gateway, err := s.current(ctx, a)
	if err != nil {
		return err
	}
	now = now || sub.Status == payments.SubPastDue
	if !now && sub.CancelAtPeriodEnd {
		return nil
	}
	if err := gateway.CancelSubscription(ctx, *sub.ProviderRef, !now); err != nil {
		return gatewayErr(err)
	}
	if err := s.edit(ctx, sub.ID, func(_ pgx.Tx, cur *subscription) error {
		switch {
		case isEnded(cur.Status):
		case now:
			cur.setStatus(payments.SubCanceled, time.Now())
		default:
			cur.CancelAtPeriodEnd = true
		}
		return nil
	}); err != nil {
		return err
	}
	return s.finish(ctx, actor, sub, "subscription.cancelled", map[string]bool{"now": now})
}

func (s *Service) Resume(ctx context.Context, a Account, actor Actor) error {
	sub, gateway, err := s.current(ctx, a)
	if err != nil {
		return err
	}
	if !sub.CancelAtPeriodEnd {
		return ErrCannotChange
	}
	if err := gateway.ResumeSubscription(ctx, *sub.ProviderRef); err != nil {
		return gatewayErr(err)
	}
	if err := s.edit(ctx, sub.ID, func(_ pgx.Tx, cur *subscription) error {
		cur.CancelAtPeriodEnd = false
		return nil
	}); err != nil {
		return err
	}
	return s.finish(ctx, actor, sub, "subscription.resumed", nil)
}

func (s *Service) Portal(ctx context.Context, a Account) (string, error) {
	sub, gateway, err := s.current(ctx, a)
	if err != nil {
		return "", err
	}
	if sub.CustomerRef == nil {
		return "", payments.ErrUnsupportedAction
	}
	link, err := gateway.PortalURL(ctx, *sub.CustomerRef, s.pageURL(a, ""))
	return link, gatewayErr(err)
}
