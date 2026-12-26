package subscriptions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/platformaudit"
	"github.com/mindforge/backend/internal/platformsettings"
)

const (
	defaultGraceDays = 7
	maxGraceDays     = 60
	maxTrialDays     = 90
	maxPriceRef      = 200
)

type FieldError map[string]string

func (f FieldError) Error() string {
	return fmt.Sprintf("subscriptions: invalid input: %v", map[string]string(f))
}

type Settings struct {
	Enabled   bool `json:"enabled"`
	GraceDays int  `json:"grace_days"`
}

func (s Settings) grace() time.Duration { return time.Duration(s.GraceDays) * 24 * time.Hour }

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func loadSettings(ctx context.Context, q rowQuerier) (Settings, error) {
	cfg := Settings{GraceDays: defaultGraceDays}
	_, err := platformsettings.ReadJSON(ctx, q, platformsettings.KeySubscriptions, &cfg)
	return cfg, err
}

func (s *Service) Settings(ctx context.Context) (Settings, error) { return loadSettings(ctx, s.pool) }

func (s *Service) SaveSettings(ctx context.Context, actorID string, in Settings) (Settings, error) {
	if in.GraceDays < 0 || in.GraceDays > maxGraceDays {
		return in, FieldError{"grace_days": fmt.Sprintf("Use a number from 0 to %d.", maxGraceDays)}
	}
	return in, platformsettings.SaveJSON(ctx, s.pool, platformsettings.KeySubscriptions, "subscriptions.settings", actorID, in)
}

type AdminPrice struct {
	ID          string `json:"id" db:"id"`
	TierID      string `json:"tier_id" db:"tier_id"`
	TierName    string `json:"tier_name" db:"tier_name"`
	Interval    string `json:"interval" db:"billing_interval"`
	Currency    string `json:"currency" db:"currency"`
	AmountCents int    `json:"amount_cents" db:"amount_cents"`
	Provider    string `json:"provider" db:"provider"`
	Ref         string `json:"provider_price_ref" db:"provider_price_ref"`
	Live        int    `json:"live_subscriptions" db:"live"`
}

type Plan struct {
	TierID    string `json:"tier_id" db:"id"`
	Name      string `json:"name" db:"name"`
	Audience  string `json:"audience" db:"audience"`
	TrialDays int    `json:"trial_days" db:"trial_days"`
}

type AdminOverview struct {
	Settings Settings         `json:"settings"`
	Gateways []string         `json:"gateways"`
	Plans    []Plan           `json:"plans"`
	Prices   []AdminPrice     `json:"prices"`
	Routing  payments.Routing `json:"routing"`
}

func (s *Service) AdminOverview(ctx context.Context) (AdminOverview, error) {
	out := AdminOverview{Gateways: append([]string{}, s.providers.Names()...)}
	var err error
	if out.Settings, err = s.Settings(ctx); err != nil {
		return out, err
	}
	if out.Routing, err = payments.LoadRouting(ctx, s.pool); err != nil {
		return out, err
	}
	if out.Plans, err = many[Plan](ctx, s.pool, `SELECT id, name, audience, trial_days::int FROM pricing_tiers ORDER BY audience, position`); err != nil {
		return out, err
	}
	out.Prices, err = many[AdminPrice](ctx, s.pool, `SELECT p.id::text, p.tier_id, t.name AS tier_name, p.billing_interval, p.currency, p.amount_cents, p.provider, p.provider_price_ref,
		       (SELECT count(*) FROM subscriptions s WHERE s.price_id = p.id AND `+liveSQL+`)::int AS live
		  FROM subscription_prices p JOIN pricing_tiers t ON t.id = p.tier_id
		 WHERE p.active ORDER BY t.audience, t.position, p.currency, p.billing_interval, p.provider`)
	return out, err
}

type PriceInput struct {
	TierID   string `json:"tier_id"`
	Provider string `json:"provider"`
	Ref      string `json:"provider_price_ref"`
}

func (s *Service) AddPrice(ctx context.Context, actorID string, in PriceInput) (Offer, error) {
	in.Ref = strings.TrimSpace(in.Ref)
	if in.Ref == "" || len(in.Ref) > maxPriceRef {
		return Offer{}, FieldError{"provider_price_ref": "Enter the price id from the gateway."}
	}
	gateway, err := s.providers.Subscriptions(in.Provider)
	if in.Provider == "" || err != nil {
		return Offer{}, FieldError{"provider": "This gateway is not configured on the server."}
	}
	at, err := gateway.Price(ctx, in.Ref)
	if errors.Is(err, payments.ErrInvalidPrice) {
		return Offer{}, FieldError{"provider_price_ref": "The gateway has no active monthly or yearly price with this id."}
	}
	if err != nil {
		return Offer{}, fmt.Errorf("%w: %w", ErrGateway, err)
	}
	offer := Offer{TierID: in.TierID, Interval: at.Interval, Currency: at.Currency, AmountCents: at.AmountCents}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name, trial_days FROM pricing_tiers WHERE id = $1 FOR UPDATE`, in.TierID).Scan(&offer.TierName, &offer.TrialDays); errors.Is(err, pgx.ErrNoRows) {
			return FieldError{"tier_id": "Choose a plan."}
		} else if err != nil {
			return fmt.Errorf("subscriptions: plan: %w", err)
		}
		var other bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM subscription_prices WHERE active AND tier_id = $1 AND billing_interval = $2 AND currency = $3 AND provider <> $4 AND amount_cents <> $5)`,
			in.TierID, at.Interval, at.Currency, in.Provider, at.AmountCents).Scan(&other); err != nil {
			return fmt.Errorf("subscriptions: compare prices: %w", err)
		}
		if other {
			return FieldError{"provider_price_ref": "Another gateway sells this plan, interval and currency at a different amount. Both must match."}
		}
		var id string
		err := tx.QueryRow(ctx,
			`INSERT INTO subscription_prices (tier_id, billing_interval, currency, amount_cents, provider, provider_price_ref, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (provider, provider_price_ref) DO UPDATE SET active = true WHERE subscription_prices.tier_id = EXCLUDED.tier_id AND NOT subscription_prices.active
			 RETURNING id::text`, in.TierID, at.Interval, at.Currency, at.AmountCents, in.Provider, in.Ref, actorID).Scan(&id)
		var pgErr *pgconn.PgError
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return FieldError{"provider_price_ref": "This price id is already used."}
		case errors.As(err, &pgErr) && pgErr.Code == "23505":
			return FieldError{"provider_price_ref": "This plan already has a price for this interval, currency and gateway. Remove it first."}
		case err != nil:
			return fmt.Errorf("subscriptions: add price: %w", err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{ActorID: actorID, Action: "subscription_price.added", TargetType: platformaudit.TargetPricingTier, TargetID: in.TierID, After: offer})
	})
	return offer, err
}

func (s *Service) RemovePrice(ctx context.Context, actorID, id string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var tierID, ref string
		err := tx.QueryRow(ctx, `UPDATE subscription_prices SET active = false WHERE id = $1 AND active RETURNING tier_id, provider_price_ref`, id).Scan(&tierID, &ref)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("subscriptions: remove price: %w", err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{ActorID: actorID, Action: "subscription_price.removed", TargetType: platformaudit.TargetPricingTier, TargetID: tierID, Before: map[string]string{"provider_price_ref": ref}})
	})
}

func (s *Service) SetTrialDays(ctx context.Context, actorID, tierID string, days int) error {
	if days < 0 || days > maxTrialDays {
		return FieldError{"trial_days": fmt.Sprintf("Use a number from 0 to %d.", maxTrialDays)}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE pricing_tiers SET trial_days = $2 WHERE id = $1`, tierID, days)
		if err != nil {
			return fmt.Errorf("subscriptions: set trial days: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{ActorID: actorID, Action: "subscription_trial.set", TargetType: platformaudit.TargetPricingTier, TargetID: tierID, After: map[string]int{"trial_days": days}})
	})
}

type Metrics struct {
	Currency       string   `json:"currency" db:"currency"`
	MRRCents       int64    `json:"mrr_cents" db:"mrr_cents"`
	Paying         int      `json:"paying" db:"paying"`
	PastDue        int      `json:"past_due" db:"past_due"`
	Trials         int      `json:"active_trials" db:"active_trials"`
	PayingAtStart  int      `json:"paying_at_start" db:"paying_at_start"`
	Churned        int      `json:"churned" db:"churned"`
	ChurnPercent   *float64 `json:"churn_percent" db:"churn_percent"`
	LifetimeCents  *int64   `json:"ltv_cents" db:"ltv_cents"`
	RevenuePerUser *int64   `json:"arpu_cents" db:"arpu_cents"`
}

type PlanRevenue struct {
	TierID       string `json:"tier_id" db:"tier_id"`
	TierName     string `json:"tier_name" db:"tier_name"`
	Interval     string `json:"interval" db:"billing_interval"`
	Currency     string `json:"currency" db:"currency"`
	Payments     int    `json:"payments" db:"payments"`
	RevenueCents int64  `json:"revenue_cents" db:"revenue_cents"`
}

type Report struct {
	Days     int           `json:"days"`
	Metrics  []Metrics     `json:"metrics"`
	Revenue  []PlanRevenue `json:"revenue_by_plan"`
	Computed time.Time     `json:"computed_at"`
}

const metricsSQL = `WITH rows AS (
	SELECT p.currency,
	       CASE p.billing_interval WHEN 'year' THEN p.amount_cents / 12.0 ELSE p.amount_cents END AS monthly,
	       s.status = 'trialing' AS trial,
	       s.status = 'past_due' AND s.paid_since IS NOT NULL AS past_due,
	       s.paid_since IS NOT NULL AND s.status IN ('active', 'past_due') AS paying,
	       s.paid_since <= $1::timestamptz - make_interval(days => $2) AND (s.ended_at IS NULL OR s.ended_at > $1::timestamptz - make_interval(days => $2)) AS at_start,
	       s.ended_at IS NOT NULL AS ended
	  FROM subscriptions s JOIN subscription_prices p ON p.id = s.price_id
), totals AS (
	SELECT currency,
	       round(COALESCE(sum(monthly) FILTER (WHERE paying), 0))::bigint AS mrr_cents,
	       count(*) FILTER (WHERE paying)::int AS paying,
	       count(*) FILTER (WHERE past_due)::int AS past_due,
	       count(*) FILTER (WHERE trial)::int AS active_trials,
	       count(*) FILTER (WHERE at_start)::int AS paying_at_start,
	       count(*) FILTER (WHERE at_start AND ended)::int AS churned
	  FROM rows GROUP BY currency
)
SELECT currency, mrr_cents, paying, past_due, active_trials, paying_at_start, churned,
       round(100.0 * churned / NULLIF(paying_at_start, 0), 1)::float8 AS churn_percent,
       round(mrr_cents::numeric / NULLIF(paying, 0))::bigint AS arpu_cents,
       round(mrr_cents::numeric / NULLIF(paying, 0) * paying_at_start / NULLIF(churned, 0))::bigint AS ltv_cents
  FROM totals WHERE paying + active_trials + paying_at_start > 0 ORDER BY currency`

const metricsDays = 30

func (s *Service) Report(ctx context.Context, now time.Time) (Report, error) {
	out := Report{Days: metricsDays, Computed: now.UTC()}
	var err error
	if out.Metrics, err = many[Metrics](ctx, s.pool, metricsSQL, now, metricsDays); err != nil {
		return out, err
	}
	out.Revenue, err = many[PlanRevenue](ctx, s.pool,
		`SELECT p.tier_id, t.name AS tier_name, p.billing_interval, sp.currency, count(*)::int AS payments, sum(sp.amount_cents - sp.refunded_cents)::bigint AS revenue_cents
		   FROM subscription_payments sp JOIN subscription_prices p ON p.id = sp.price_id JOIN pricing_tiers t ON t.id = p.tier_id
		  WHERE sp.paid_at > $1::timestamptz - make_interval(days => $2)
		  GROUP BY p.tier_id, t.name, t.audience, t.position, p.billing_interval, sp.currency ORDER BY sp.currency, t.audience, t.position, p.billing_interval`, now, metricsDays)
	return out, err
}
